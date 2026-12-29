package sessions

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/enpiaohj/agentdeck/internal/dirent"
	"github.com/tidwall/gjson"
)

// Antigravity CLI (agy) sessions live under ~/.gemini/antigravity-cli (AgyDir):
//
//   - brain/<conversation id>/.system_generated/logs/transcript_full.jsonl
//     contains the conversation steps (USER_INPUT, PLANNER_RESPONSE, GENERIC,
//     SYSTEM_MESSAGE, CHECKPOINT, ERROR_MESSAGE). Newer agy builds include the
//     step's model name alongside input_tokens, cache_read_tokens and
//     output_tokens.
//   - conversation_summaries.db holds per-conversation title and workspace_uris
//     (read-only, opened through openDB).
//   - annotations/<conversation id>.pbtxt holds the conversation title as a
//     fallback when conversation_summaries.db has none.
//   - history.jsonl holds workspace paths keyed by conversationId as a fallback
//     when conversation_summaries.db has no workspace_uris for the session.
//
// Calls for the usage ledger stay in calls_agy.go (ported from magpie); this
// file adds session discovery, summary parsing, metadata and resume support.

type agyMeta struct {
	title string
	cwd   string
}

func agyRevision(m agyMeta) string {
	h := sha256.Sum256([]byte(m.title + "\x00" + m.cwd))
	return hex.EncodeToString(h[:8])
}

// agyFiles lists Antigravity CLI sessions on this computer.
func agyFiles() []file { return agyFilesIn(AgyDir()) }

// agyFilesIn lists Antigravity CLI sessions under dir.
func agyFilesIn(dir string) []file {
	brain := filepath.Join(dir, "brain")
	dirs := readDirectory(brain)
	if len(dirs) == 0 {
		return nil
	}
	var out []file
	needHistory := false
	metas := agySummaryMeta(filepath.Join(dir, "conversation_summaries.db"))
	for _, d := range dirs {
		if !dirent.IsFolder(brain, d) {
			continue
		}
		id := d.Name()
		p := filepath.Join(brain, id, ".system_generated", "logs", "transcript_full.jsonl")
		f := file{agent: "agy", key: "agy:" + id, path: p, main: true}
		if !stat(&f) {
			continue
		}
		m := metas[id]
		if m.title == "" {
			m.title = agyAnnotationTitle(filepath.Join(dir, "annotations", id+".pbtxt"))
		}
		if m.cwd == "" {
			needHistory = true
		}
		meta := m
		f.agy = &meta
		out = append(out, f)
	}
	if needHistory && len(out) > 0 {
		hist := agyHistoryWorkspaces(filepath.Join(dir, "history.jsonl"))
		for i := range out {
			if out[i].agy.cwd == "" {
				id := strings.TrimPrefix(out[i].key, "agy:")
				out[i].agy.cwd = hist[id]
			}
		}
	}
	for i := range out {
		out[i].rev = agyRevision(*out[i].agy)
	}
	return out
}

// agySummaryMeta reads title and workspace_uris from conversation_summaries.db
// without modifying the database.
func agySummaryMeta(dbPath string) map[string]agyMeta {
	out := map[string]agyMeta{}
	if !fileExists(dbPath) {
		return out
	}
	db := openDB(dbPath)
	if db == nil {
		return out
	}
	cols := hermesColumns(db, "conversation_summaries")
	if !cols["conversation_id"] {
		return out
	}
	titleExpr := "''"
	if cols["title"] {
		titleExpr = "COALESCE(title, '')"
	}
	wsExpr := "''"
	if cols["workspace_uris"] {
		wsExpr = "COALESCE(workspace_uris, '')"
	}
	rows, err := db.Query("SELECT conversation_id, " + titleExpr + ", " + wsExpr + " FROM conversation_summaries")
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id, name, ws string
		if rows.Scan(&id, &name, &ws) != nil || id == "" {
			continue
		}
		out[id] = agyMeta{
			title: title(strings.TrimSpace(name)),
			cwd:   agyWorkspaceURI(ws),
		}
	}
	return out
}

// agyWorkspaceURI extracts the first local folder path from agy's
// workspace_uris JSON array (e.g. ["file:///D:/AIProjects/App"]).
func agyWorkspaceURI(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var uris []string
	if json.Unmarshal([]byte(raw), &uris) != nil {
		return ""
	}
	for _, s := range uris {
		if p := agyFileURI(s); p != "" {
			return p
		}
	}
	return ""
}

func agyFileURI(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	if runtime.GOOS == "windows" {
		if u.Host != "" {
			return filepath.FromSlash("//" + u.Host + p)
		}
		if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
			return filepath.FromSlash(p[1:])
		}
	}
	return filepath.FromSlash(p)
}

// agyAnnotationTitle reads title:"..." from an annotations/<id>.pbtxt file.
func agyAnnotationTitle(path string) string {
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 64<<10 {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	s := string(b)
	idx := strings.Index(s, `title:"`)
	if idx < 0 {
		return ""
	}
	rest := s[idx+len(`title:`):]
	end := 1
	escaped := false
	for end < len(rest) {
		ch := rest[end]
		if escaped {
			escaped = false
			end++
			continue
		}
		if ch == '\\' {
			escaped = true
			end++
			continue
		}
		if ch == '"' {
			if unq, err := strconv.Unquote(rest[:end+1]); err == nil {
				return title(strings.TrimSpace(unq))
			}
			return ""
		}
		end++
	}
	return ""
}

// agyHistoryWorkspaces reads workspace paths keyed by conversationId from
// history.jsonl. When multiple lines exist for a conversation, the latest
// non-empty workspace wins.
func agyHistoryWorkspaces(path string) map[string]string {
	out := map[string]string{}
	if !fileExists(path) {
		return out
	}
	scan(path, 0, func(b []byte) {
		var row struct {
			ConversationID string `json:"conversationId"`
			Workspace      string `json:"workspace"`
		}
		if json.Unmarshal(b, &row) == nil && row.ConversationID != "" && row.Workspace != "" {
			out[row.ConversationID] = row.Workspace
		}
	})
	return out
}

type agyToolCall struct {
	Name string          `json:"name"`
	Args json.RawMessage `json:"args"`
}

type agyMedia struct {
	MimeType string `json:"mime_type"`
	URI      string `json:"uri"`
}

type agyTranscriptStep struct {
	Step      *int          `json:"step_index"`
	Source    string        `json:"source"`
	Type      string        `json:"type"`
	CreatedAt string        `json:"created_at"`
	Model     string        `json:"model"`
	Input     *int          `json:"input_tokens"`
	CacheRead *int          `json:"cache_read_tokens"`
	Output    *int          `json:"output_tokens"`
	Content   string        `json:"content"`
	Thinking  string        `json:"thinking"`
	Error     string        `json:"error"`
	ExitCode  *int          `json:"exit_code"`
	Media     []agyMedia    `json:"media"`
	ToolCalls []agyToolCall `json:"tool_calls"`
}

// agySummaryEntry holds only the metadata needed for session summaries so large
// transcripts (tens of MB of GENERIC tool output) are never retained in RAM.
type agySummaryEntry struct {
	at         time.Time
	isUser     bool
	userPrompt string
	isReply    bool
	tools      []string
	model      string
	tokens     Tokens
}

type agyPlannerSummary struct {
	Model     string          `json:"model"`
	Input     *int            `json:"input_tokens"`
	CacheRead *int            `json:"cache_read_tokens"`
	Output    *int            `json:"output_tokens"`
	Content   json.RawMessage `json:"content"`
	ToolCalls []struct {
		Name string `json:"name"`
	} `json:"tool_calls"`
}

// agyHasNonEmptyJSONString reports whether raw is a non-empty JSON string literal.
func agyHasNonEmptyJSONString(raw json.RawMessage) bool {
	b := bytes.TrimSpace(raw)
	return len(b) > 2 && b[0] == '"' && b[len(b)-1] == '"'
}

// parseAgy parses a conversation's transcript_full.jsonl using lightweight
// header extraction. agy may rewrite a step line with the same step_index as it
// finishes, so steps are deduplicated by step_index before counting tokens,
// prompts, replies and tool calls.
func parseAgy(f file) *state {
	s := &state{Size: f.size, Mod: f.mod.UnixNano(), DBRevision: f.rev}
	if f.agy != nil {
		s.Named = f.agy.title
		s.Cwd = f.agy.cwd
	}
	var order []agySummaryEntry
	atIndex := map[int]int{}
	scan(f.path, 0, func(b []byte) {
		hdr := gjson.GetManyBytes(b, "step_index", "source", "type", "created_at")
		if !hdr[2].Exists() && !hdr[3].Exists() && !hdr[0].Exists() {
			return
		}
		var entry agySummaryEntry
		if hdr[3].Type == gjson.String {
			entry.at, _ = time.Parse(time.RFC3339Nano, hdr[3].Str)
		}
		stepType := hdr[2].Str
		source := hdr[1].Str
		switch stepType {
		case "USER_INPUT":
			if source == "USER_EXPLICIT" {
				entry.isUser = true
				if c := gjson.GetBytes(b, "content"); c.Type == gjson.String && c.Str != "" {
					if text := agyUserText(c.Str); text != "" {
						entry.userPrompt = title(text)
					}
				}
			}
		case "PLANNER_RESPONSE":
			if source == "MODEL" {
				var p agyPlannerSummary
				if json.Unmarshal(b, &p) == nil {
					entry.isReply = agyHasNonEmptyJSONString(p.Content) || len(p.ToolCalls) > 0
					if len(p.ToolCalls) > 0 {
						entry.tools = make([]string, 0, len(p.ToolCalls))
						for _, tc := range p.ToolCalls {
							if tc.Name != "" {
								entry.tools = append(entry.tools, tc.Name)
							}
						}
					}
					if p.Input != nil && p.Output != nil {
						t := Tokens{Input: *p.Input, Output: *p.Output}
						if p.CacheRead != nil {
							t.CacheRead = *p.CacheRead
						}
						if !t.zero() {
							entry.model = cmp.Or(strings.TrimSpace(p.Model), "agy")
							entry.tokens = t
						}
					}
				}
			}
		}
		if hdr[0].Type == gjson.Number {
			si := int(hdr[0].Int())
			if idx, seen := atIndex[si]; seen {
				order[idx] = entry
				return
			}
			atIndex[si] = len(order)
		}
		order = append(order, entry)
	})
	for _, entry := range order {
		if !entry.at.IsZero() {
			s.saw(entry.at, true)
		}
		if entry.isUser {
			if !entry.at.IsZero() {
				s.day(dateOf(entry.at)).Prompts++
			}
			if s.Title == "" && entry.userPrompt != "" {
				s.Title = entry.userPrompt
			}
			continue
		}
		if !entry.at.IsZero() {
			if entry.isReply {
				s.day(dateOf(entry.at)).Replies++
			}
			for _, name := range entry.tools {
				s.tool(entry.at, name, "")
			}
			if !entry.tokens.zero() {
				s.use(dateOf(entry.at), entry.model, entry.tokens)
			}
		}
	}
	return s
}

// agyUserText extracts all user prompts wrapped in <USER_REQUEST>...</USER_REQUEST>
// (joining multiple queued prompts in order), falling back to stripping agy's
// metadata/settings XML blocks when no <USER_REQUEST> wrapper is present.
func agyUserText(raw string) string {
	const openReq = "<USER_REQUEST>"
	const closeReq = "</USER_REQUEST>"
	if strings.Contains(raw, openReq) {
		var parts []string
		rest := raw
		for {
			start := strings.Index(rest, openReq)
			if start < 0 {
				break
			}
			rest = rest[start+len(openReq):]
			end := strings.Index(rest, closeReq)
			if end < 0 {
				if t := strings.TrimSpace(rest); t != "" {
					parts = append(parts, t)
				}
				break
			}
			if t := strings.TrimSpace(rest[:end]); t != "" {
				parts = append(parts, t)
			}
			rest = rest[end+len(closeReq):]
		}
		return strings.Join(parts, "\n\n")
	}
	s := raw
	for _, tag := range []string{"ADDITIONAL_METADATA", "USER_SETTINGS_CHANGE"} {
		openTag := "<" + tag + ">"
		closeTag := "</" + tag + ">"
		for {
			i := strings.Index(s, openTag)
			if i < 0 {
				break
			}
			j := strings.Index(s[i:], closeTag)
			if j < 0 {
				s = s[:i]
				break
			}
			s = s[:i] + s[i+j+len(closeTag):]
		}
	}
	return strings.TrimSpace(s)
}
