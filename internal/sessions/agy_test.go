package sessions

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func agyMakeDB(t *testing.T, path string, rows [][3]string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE conversation_summaries (
		conversation_id text PRIMARY KEY,
		title text NOT NULL DEFAULT '',
		workspace_uris text NOT NULL DEFAULT ''
	)`); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if _, err := db.Exec(`INSERT INTO conversation_summaries (conversation_id, title, workspace_uris) VALUES (?, ?, ?)`, r[0], r[1], r[2]); err != nil {
			t.Fatal(err)
		}
	}
}

func writeAgyTranscript(t *testing.T, dir, id string, lines ...string) string {
	t.Helper()
	p := filepath.Join(dir, "brain", id, ".system_generated", "logs", "transcript_full.jsonl")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	writeLines(t, p, lines...)
	return p
}

func TestAgySessions(t *testing.T) {
	inZone(t, 0)
	claude, _ := setup(t)
	agyDir := filepath.Join(filepath.Dir(claude), "home", ".gemini", "antigravity-cli")

	const (
		idDB   = "11111111-1111-4111-8111-111111111111"
		idAnn  = "22222222-2222-4222-8222-222222222222"
		idHist = "33333333-3333-4333-8333-333333333333"
	)

	wsURI := `["file:///work/agy-app"]`
	wantCwd := filepath.FromSlash("/work/agy-app")
	if runtime.GOOS == "windows" {
		wsURI = `["file:///D:/AIProjects/AgyApp"]`
		wantCwd = `D:\AIProjects\AgyApp`
	}
	agyMakeDB(t, filepath.Join(agyDir, "conversation_summaries.db"), [][3]string{
		{idDB, "DB Title", wsURI},
		{idAnn, "", ""},
	})

	annPath := filepath.Join(agyDir, "annotations", idAnn+".pbtxt")
	if err := os.MkdirAll(filepath.Dir(annPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(annPath, []byte(`title:"Annotated \"Chat\"" last_user_view_time:{seconds:1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	histPath := filepath.Join(agyDir, "history.jsonl")
	writeLines(t, histPath,
		`{"display":"old","timestamp":1,"workspace":"/old/ws","conversationId":"`+idHist+`"}`,
		`{"display":"new","timestamp":2,"workspace":"/work/from-history","conversationId":"`+idHist+`"}`,
	)

	// Rewritten step_index=1 should only be counted once with the final token counts.
	writeAgyTranscript(t, agyDir, idDB,
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","created_at":"2026-10-15T01:00:00Z","content":"<USER_REQUEST>\nFix parser\n</USER_REQUEST>\n<ADDITIONAL_METADATA>\ntime\n</ADDITIONAL_METADATA>"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","created_at":"2026-10-15T01:00:05Z","model":"gemini-helium-high","input_tokens":10,"cache_read_tokens":2,"output_tokens":3,"content":"Draft"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","created_at":"2026-10-15T01:00:06Z","model":"gemini-helium-high","input_tokens":100,"cache_read_tokens":20,"output_tokens":30,"thinking":"Check file first","content":"Reading file","tool_calls":[{"name":"read_file","args":{"Path":"a.go"}}]}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","created_at":"2026-10-15T01:00:07Z","content":"package main"}`,
		`{"step_index":3,"source":"SYSTEM","type":"SYSTEM_MESSAGE","created_at":"2026-10-15T01:00:08Z","content":"server restarted"}`,
		`{"step_index":4,"source":"SYSTEM","type":"ERROR_MESSAGE","created_at":"2026-10-15T01:00:09Z","error":"transient"}`,
		`{"step_index":5,"source":"SYSTEM","type":"CHECKPOINT","created_at":"2026-10-15T01:00:10Z","input_tokens":999,"output_tokens":99,"content":"Summary checkpoint"}`,
	)
	// No model field: falls back to "agy", title from annotations pbtxt.
	writeAgyTranscript(t, agyDir, idAnn,
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","created_at":"2026-10-15T02:00:00Z","content":"<USER_REQUEST>\nHello\n</USER_REQUEST>"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","created_at":"2026-10-15T02:00:03Z","input_tokens":40,"output_tokens":5,"content":"Hi"}`,
	)
	// No DB row, no annotation: title from unwrapped first prompt, cwd from history.jsonl.
	writeAgyTranscript(t, agyDir, idHist,
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","created_at":"2026-10-15T03:00:00Z","content":"<USER_REQUEST>\nCheck logs\n</USER_REQUEST>\n<USER_SETTINGS_CHANGE>\nfoo\n</USER_SETTINGS_CHANGE>"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","created_at":"2026-10-15T03:00:04Z","model":"gemini-4-neon-high","input_tokens":50,"output_tokens":7,"content":"Done"}`,
	)

	if !slices.Contains(Dirs(), agyDir) {
		t.Fatalf("Dirs() %v does not include agy dir %q", Dirs(), agyDir)
	}

	ss := List(All)
	if got := count(ss, "agy"); got != 3 {
		t.Fatalf("want 3 agy sessions, got %d", got)
	}

	sDB := find(t, ss, "agy", idDB)
	if sDB.Title != "DB Title" || sDB.Cwd != wantCwd || !sDB.Transcript {
		t.Fatalf("idDB: %+v", sDB)
	}
	if m := model(sDB, "gemini-helium-high"); m.Tokens != (Tokens{Input: 100, Output: 30, CacheRead: 20}) {
		t.Fatalf("gemini-helium-high tokens: %+v", m.Tokens)
	}
	if !strings.Contains(sDB.Resume, "agy --resume "+idDB) {
		t.Fatalf("unexpected resume command: %q", sDB.Resume)
	}

	sAnn := find(t, ss, "agy", idAnn)
	if sAnn.Title != `Annotated "Chat"` {
		t.Fatalf("idAnn title: %q", sAnn.Title)
	}
	if m := model(sAnn, "agy"); m.Tokens != (Tokens{Input: 40, Output: 5}) {
		t.Fatalf("fallback model tokens: %+v", m.Tokens)
	}

	sHist := find(t, ss, "agy", idHist)
	if sHist.Title != "Check logs" || sHist.Cwd != "/work/from-history" {
		t.Fatalf("idHist: %+v", sHist)
	}

	tr, err := TranscriptOf(sDB)
	if err != nil {
		t.Fatal(err)
	}
	wantParts := []string{
		"user/text: Fix parser",
		"assistant/thinking: Check file first",
		"assistant/text: Reading file",
		`assistant/tool_use/read_file: { "Path": "a.go" }`,
		"tool/tool_result: package main",
		"user/context: Summary checkpoint",
	}
	if got := kinds(tr.Parts); !reflect.DeepEqual(got, wantParts) {
		t.Fatalf("transcript parts:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(wantParts, "\n"))
	}

	hit, found, err := SearchSession(t.Context(), sDB, "package main")
	if err != nil || !found || !strings.Contains(hit.Match, "package main") {
		t.Fatalf("SearchSession: hit=%+v found=%v err=%v", hit, found, err)
	}

	// Updating title in conversation_summaries.db refreshes cached metadata without touching the transcript.
	db, err := sql.Open("sqlite", filepath.Join(agyDir, "conversation_summaries.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE conversation_summaries SET title = 'Renamed Title' WHERE conversation_id = ?`, idDB); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()

	sDB2, ok := Get("agy:" + idDB)
	if !ok || sDB2.Title != "Renamed Title" {
		t.Fatalf("renamed session: ok=%v title=%q", ok, sDB2.Title)
	}
}

func TestAgyMultiRequestMediaAndExitCode(t *testing.T) {
	inZone(t, 0)
	claude, _ := setup(t)
	agyDir := filepath.Join(filepath.Dir(claude), "home", ".gemini", "antigravity-cli")

	const id = "44444444-4444-4444-8444-444444444444"
	writeAgyTranscript(t, agyDir, id,
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","created_at":"2026-12-29T10:00:00Z","content":"<USER_REQUEST>\nexit\n</USER_REQUEST>\n<ADDITIONAL_METADATA>\nt1\n</ADDITIONAL_METADATA><USER_REQUEST>\nFix Antigravity history\n</USER_REQUEST>\n<ADDITIONAL_METADATA>\nt2\n</ADDITIONAL_METADATA>","media":[{"mime_type":"image/jpeg","uri":"file:///tmp/a.jpg"}]}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","created_at":"2026-12-29T10:00:02Z","model":"gemini-4-neon-high","input_tokens":10,"output_tokens":5,"tool_calls":[{"name":"run_command","args":{"CommandLine":"false"}}]}`,
		`{"step_index":2,"source":"MODEL","type":"GENERIC","exit_code":1,"created_at":"2026-12-29T10:00:03Z","content":"permission denied"}`,
		`{"step_index":3,"source":"MODEL","type":"GENERIC","exit_code":2,"created_at":"2026-12-29T10:00:04Z","content":"Command exited with code 2."}`,
		`{"step_index":4,"source":"MODEL","type":"GENERIC","exit_code":0,"created_at":"2026-12-29T10:00:05Z","media":[{"mime_type":"image/png","uri":"file:///tmp/shot.png"}]}`,
		`{"step_index":5,"source":"USER_EXPLICIT","type":"USER_INPUT","created_at":"2026-12-29T10:00:06Z","media":[{"mime_type":"application/pdf","uri":"file:///tmp/doc.pdf"}]}`,
	)

	s, ok := Get("agy:" + id)
	if !ok {
		t.Fatal("session not found")
	}
	if !strings.Contains(s.Title, "Fix Antigravity history") {
		t.Fatalf("multi-request title lost second request: %q", s.Title)
	}

	tr, err := TranscriptOf(s)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"user/text: exit Fix Antigravity his",
		"user/image: [image: image/jpeg]",
		`assistant/tool_use/run_command: { "CommandLine": "false"`,
		"tool/tool_result: permission denied [exit ",
		"tool/tool_result: Command exited with code",
		"tool/tool_result: [image: image/png]",
		"user/image: [media: application/pdf]",
	}
	if got := kinds(tr.Parts); !reflect.DeepEqual(got, want) {
		t.Fatalf("parts:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if tr.Parts[0].Text != "exit\n\nFix Antigravity history" {
		t.Fatalf("multi-request text = %q", tr.Parts[0].Text)
	}
	if strings.Contains(tr.Parts[4].Text, "[exit code:") {
		t.Fatalf("duplicate exit code annotation: %q", tr.Parts[4].Text)
	}
	if !strings.Contains(tr.Parts[3].Text, "[exit code: 1]") {
		t.Fatalf("missing exit code annotation: %q", tr.Parts[3].Text)
	}
}
