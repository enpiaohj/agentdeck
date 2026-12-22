package sessions

import (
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
	ToolCalls []agyToolCall `json:"tool_calls"`
}

// parseAgy parses a conversation's transcript_full.jsonl. agy may rewrite a
// step line with the same step_index as it finishes, so steps are deduplicated
// by step_index before counting tokens, prompts, replies and tool calls.
func parseAgy(f file) *state {
	s := &state{Size: f.size, Mod: f.mod.UnixNano(), DBRevision: f.rev}
	if f.agy != nil {
		s.Named = f.agy.title
		s.Cwd = f.agy.cwd
	}
	var order []agyTranscriptStep
	atIndex := map[int]int{}
	scan(f.path, 0, func(b []byte) {
		var step agyTranscriptStep
		if json.Unmarshal(b, &step) != nil {
			return
		}
		if step.Step != nil {
			if idx, seen := atIndex[*step.Step]; seen {
				order[idx] = step
				return
			}
			atIndex[*step.Step] = len(order)
		}
		order = append(order, step)
	})
	for _, step := range order {
		at, _ := time.Parse(time.RFC3339Nano, step.CreatedAt)
		if !at.IsZero() {
			s.saw(at, true)
		}
		switch step.Type {
		case "USER_INPUT":
			if step.Source != "USER_EXPLICIT" {
				continue
			}
			if !at.IsZero() {
				s.day(dateOf(at)).Prompts++
			}
			if s.Title == "" {
				if text := agyUserText(step.Content); text != "" {
					s.Title = title(text)
				}
			}
		case "PLANNER_RESPONSE":
			if step.Source != "MODEL" {
				continue
			}
			if !at.IsZero() {
				if step.Content != "" || len(step.ToolCalls) > 0 {
					s.day(dateOf(at)).Replies++
				}
				for _, tc := range step.ToolCalls {
					if tc.Name != "" {
						s.tool(at, tc.Name, "")
					}
				}
				if step.Input != nil && step.Output != nil {
					t := Tokens{Input: *step.Input, Output: *step.Output}
					if step.CacheRead != nil {
						t.CacheRead = *step.CacheRead
					}
					if !t.zero() {
						model := cmp.Or(strings.TrimSpace(step.Model), "agy")
						s.use(dateOf(at), model, t)
					}
				}
			}
		}
	}
	return s
}

// agyUserText extracts the prompt typed by the user, stripping agy's
// <USER_REQUEST> wrapper and trailing metadata/settings XML blocks.
func agyUserText(raw string) string {
	if start := strings.Index(raw, "<USER_REQUEST>"); start >= 0 {
		rest := raw[start+len("<USER_REQUEST>"):]
		if end := strings.Index(rest, "</USER_REQUEST>"); end >= 0 {
			return strings.TrimSpace(rest[:end])
		}
		return strings.TrimSpace(rest)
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
