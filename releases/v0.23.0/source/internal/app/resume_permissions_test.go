package app

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/enpiaohj/agentdeck/internal/appconfig"
	"github.com/enpiaohj/agentdeck/internal/sessions"
)

// TestResumeSkipPermissions 开启「继续会话时跳过权限提示」后，只有本机 Claude
// 与 Antigravity CLI（agy）会话的恢复命令带 --dangerously-skip-permissions；
// 默认关闭，关掉即恢复原样。
func TestResumeSkipPermissions(t *testing.T) {
	a, _, clip, ran := newTestApp(t)
	a.probeShell = fakeVersion("7.6.7")
	dir := t.TempDir()
	claude := claudeFixture(t, dir, "perm1", "hi")
	claude.Cwd = dir
	agy := sessions.Session{Agent: "agy", ID: "agy1", Cwd: dir,
		Resume: sessions.ResumeCommand("agy", "agy1", dir), Path: filepath.Join(dir, "transcript_full.jsonl")}
	codex := sessions.Session{Agent: "codex", ID: "cx1", Cwd: dir,
		Resume: "codex resume cx1", Path: filepath.Join(dir, "cx1.jsonl")}
	wslCommand := `wsl.exe -d 'Ubuntu' -e sh -lc 'claude --resume wsl1'`
	wsl := sessions.Session{Agent: "claude", ID: "wsl1", WSL: "Ubuntu-22.04", Resume: wslCommand}
	a.setList([]sessions.Session{claude, agy, codex, wsl})
	r := &ResumeService{a: a}
	svc := a.NewSettingsService()
	plain := sessions.ResumeCommandAt(claude, dir)
	plainAgy := sessions.ResumeCommandAt(agy, dir)

	// 默认关闭。
	if svc.TerminalShell().ResumeSkipPermissions {
		t.Fatal("默认应关闭")
	}
	if cmd, err := r.Command("claude:perm1"); err != nil || cmd != plain {
		t.Fatalf("默认命令 = %q, %v", cmd, err)
	}
	if cmd, err := r.Command("agy:agy1"); err != nil || cmd != plainAgy {
		t.Fatalf("agy 默认命令 = %q, %v", cmd, err)
	}

	view, err := svc.SetResumeSkipPermissions(true)
	if err != nil || !view.ResumeSkipPermissions {
		t.Fatalf("开启后 = %+v, %v", view, err)
	}
	if cfg, err := appconfig.Load(); err != nil || !cfg.ResumeSkipPermissions {
		t.Fatalf("配置文件 = %+v, %v", cfg, err)
	}
	want := plain + " --dangerously-skip-permissions"
	if cmd, err := r.Command("claude:perm1"); err != nil || cmd != want {
		t.Fatalf("开启后的命令 = %q, %v", cmd, err)
	}
	// 复制命令与打开终端必须是同一条命令。
	if err := r.CopyToClipboard("claude:perm1"); err != nil {
		t.Fatal(err)
	}
	if len(*clip) != 1 || (*clip)[0] != want {
		t.Fatalf("剪贴板 = %v", *clip)
	}
	if err := r.OpenInTerminal("claude:perm1"); err != nil {
		t.Fatal(err)
	}
	if got := decodedScript(t, (*ran)[len(*ran)-1]); got != want {
		t.Fatalf("交给终端的脚本 = %q", got)
	}
	// 与会话名同时存在时两个参数都在。
	if err := (&MarkService{a: a}).SetTitle("claude:perm1", "权限测试"); err != nil {
		t.Fatal(err)
	}
	if cmd, err := r.Command("claude:perm1"); err != nil || cmd != plain+" --name '权限测试' --dangerously-skip-permissions" {
		t.Fatalf("带会话名的命令 = %q, %v", cmd, err)
	}
	// 本机 agy 同步生效，且新建会话不受影响。
	if cmd, err := r.Command("agy:agy1"); err != nil || cmd != plainAgy+" --dangerously-skip-permissions" {
		t.Fatalf("agy 开启后的命令 = %q, %v", cmd, err)
	}
	if script, err := r.PreviewCommandAt(dir, dir, "agy"); err != nil || strings.Contains(script, "dangerously") {
		t.Fatalf("agy 新建会话命令 = %q, %v", script, err)
	}
	// 其他智能体与 WSL 会话不加。
	if cmd, err := r.Command("codex:cx1"); err != nil || cmd != sessions.ResumeCommandAt(codex, dir) {
		t.Fatalf("codex 命令 = %q, %v", cmd, err)
	}
	if cmd, err := r.Command("claude:wsl1"); err != nil || cmd != wslCommand {
		t.Fatalf("WSL 命令 = %q, %v", cmd, err)
	}
	// 新建会话不受影响。
	script, err := r.PreviewCommandAt(dir, dir, "claude")
	if err != nil || strings.Contains(script, "dangerously") {
		t.Fatalf("新建会话命令 = %q, %v", script, err)
	}

	if view, err = svc.SetResumeSkipPermissions(false); err != nil || view.ResumeSkipPermissions {
		t.Fatalf("关闭后 = %+v, %v", view, err)
	}
	if cmd, err := r.Command("claude:perm1"); err != nil || strings.Contains(cmd, "dangerously") {
		t.Fatalf("关闭后的命令 = %q, %v", cmd, err)
	}
	if cmd, err := r.Command("agy:agy1"); err != nil || strings.Contains(cmd, "dangerously") {
		t.Fatalf("agy 关闭后的命令 = %q, %v", cmd, err)
	}
}

// decodedScript 从启动命令行里取出 -EncodedCommand 的脚本原文。
func decodedScript(t *testing.T, line string) string {
	t.Helper()
	_, encoded, ok := strings.Cut(line, "-EncodedCommand ")
	if !ok {
		t.Fatalf("没有 -EncodedCommand: %q", line)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		t.Fatal(err)
	}
	units := make([]uint16, len(raw)/2)
	for i := range units {
		units[i] = uint16(raw[2*i]) | uint16(raw[2*i+1])<<8
	}
	return string(utf16.Decode(units))
}
