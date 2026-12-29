package main

import (
	"bytes"
	"context"
	"database/sql"
	"strings"
	"testing"
)

func isolateSources(t *testing.T) {
	t.Helper()
	for _, name := range []string{"CODEX_HOME", "T3CODE_HOME", "PP_CODE_HOME", "MUSE_HOME", "ANTIGRAVITY_DATA_DIR", "DSH_HOME", "CLAUDE_CONFIG_DIR", "GROK_HOME", "PI_CODING_AGENT_DIR", "COPILOT_HOME", "QODER_CONFIG_DIR", "QODERCN_CONFIG_DIR", "CODEBUDDY_CONFIG_DIR", "ORCA_USER_DATA_PATH", "OPENCLAW_STATE_DIR", "ZCODE_STORAGE_DIR", "ZCODE_SESSION_DB", "ZCODE_SESSION_DB_PATH"} {
		t.Setenv(name, "")
	}
}

func TestOrcaAccountsAndSharedHistory(t *testing.T) {
	isolateSources(t)
	home := t.TempDir()
	rollout := `{"type":"session_meta","timestamp":"2025-01-02T11:01:00Z","payload":{"id":"session1"}}
{"type":"event_msg","timestamp":"2025-01-02T11:01:01Z","payload":{"type":"user_message"}}
{"type":"token_usage_record","timestamp":"2025-01-02T11:01:02Z","payload":{"response_id":"resp_test","model":"gpt-5.5","usage":{"input_tokens":10,"output_tokens":2}}}`
	write(t, home, "AppData/Roaming/orca/codex-accounts/one/home/sessions/2025/01/rollout-test.jsonl", rollout)
	write(t, home, "Library/Application Support/orca/codex-runtime-home/active/host/home/archived_sessions/rollout-test.jsonl.zst", rollout)
	write(t, home, "Library/Application Support/orca/claude-profiles/profile/home/projects/bucket/one.jsonl", `{"type":"user","sessionId":"cc","uuid":"user","timestamp":"2025-01-01T10:00:00Z","message":{"content":"private"}}
{"type":"assistant","sessionId":"cc","timestamp":"2025-01-01T10:00:02Z","message":{"id":"result","model":"claude-opus-4","usage":{"input_tokens":3,"output_tokens":4}}}`)
	write(t, home, "AppData/Roaming/orca/codex-accounts/one/home/auth.json", "unrelated")
	scan := func() *ledger { return discover(home).run(context.Background(), func(int, int) {}) }
	l := scan()
	if p, n := totalsOf(l); p != 2 || n != 19 || l.files != 3 {
		t.Fatal(p, n, l.files, l.issues)
	}
	src := summarize(l, newLedger(), "").Years[2025].Sources
	if !src["orca_claude"] || !src["orca_codex"] {
		t.Fatal(src)
	}
	write(t, home, ".codex/sessions/rollout-test.jsonl", rollout)
	merged := scan()
	merged.merge(l)
	if p, n := totalsOf(merged); p != 2 || n != 19 {
		t.Fatal("mirrored history counted twice", p, n)
	}
}
func TestNewEditors(t *testing.T) {
	isolateSources(t)
	home := t.TempDir()
	write(t, home, ".qoder-cn/projects/x/test.jsonl", `{"type":"runtime-config","model":"qoder-1"}
{"type":"user","timestamp":1735700000000,"message":{"content":[{"type":"image"},{"type":"text","text":"private"}]}}
{"type":"assistant","timestamp":1735700001000,"message":{"usage":{"input_tokens":3,"output_tokens":3,"cache_read_input_tokens":4}}}`)
	write(t, home, ".codebuddy/projects/x/cb.jsonl", `{"type":"message","role":"user","content":"hidden","providerData":{"skipRun":true},"timestamp":1735700030000}
{"type":"message","role":"user","content":[{"type":"input_text","text":"private"}],"timestamp":1735700000000}
{"type":"message","role":"assistant","timestamp":1735700001000,"providerData":{"model":"deepseek-v4","usage":{"inputTokens":6,"outputTokens":5}}}`)
	write(t, home, ".factory/sessions/x/test.jsonl", `{"type":"session_start","id":"example"}
{"type":"message","message":{"role":"user","visibility":"llm_only","content":"hidden"},"timestamp":1735700020000}
{"type":"message","message":{"role":"user","content":"private"},"timestamp":1735700000000}`)
	write(t, home, ".factory/sessions/x/test.settings.json", `{"model":"gpt-5","tokenUsage":{"inputTokens":4,"outputTokens":3,"cacheReadTokens":5,"thinkingTokens":2},"inclusiveTokenUsage":{"inputTokens":99}}`)
	write(t, home, ".openclaw/agents/home/sessions/abc.jsonl", `{"type":"session","id":"abc"}
{"type":"message","timestamp":1735700000000,"message":{"role":"user","content":"private"}}
{"type":"message","timestamp":1735700001000,"message":{"role":"assistant","model":"gemini-4","usage":{"input":5,"output":4,"cacheRead":4}}}`)
	write(t, home, "AppData/Roaming/Positron/User/profiles/1/workspaceStorage/test/chatSessions/chat.json", `{"requests":[{"timestamp":1735700000000,"modelId":"gemini-4","usage":{"inputTokens":10,"outputTokens":4}}]}`)
	dbPath := write(t, home, ".zcode/cli/db/db.sqlite", "")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE message(id,session_id,time_created,data);
 INSERT INTO message VALUES ('1','z',1735700000000,'{"role":"user","model":{"modelID":"glm-5"}}'),
 ('2','z',1735700010000,'{"role":"user","semantics":{"transcriptVisibility":"hidden"}}'),
 ('3','z',1735700005000,'{"role":"assistant","modelID":"glm-5","tokens":{"input":7,"output":5,"cache":{"read":3}}}');`)
	db.Close()
	if err != nil {
		t.Fatal(err)
	}
	l := discover(home).run(context.Background(), func(int, int) {})
	if len(l.issues) != 0 {
		t.Fatal(l.issues)
	}
	var out bytes.Buffer
	if err = l.writeCSV(&out); err != nil || strings.Contains(out.String(), "private") {
		t.Fatal(err)
	}
	copy := newLedger()
	if err = copy.readCSV(&out); err != nil {
		t.Fatal(err)
	}
	for source, n := range map[string]int64{"qoder": 10, "codebuddy": 11, "droid": 12, "openclaw": 13, "vscode": 14, "zcode": 15} {
		var prompts int
		var tokens int64
		for _, e := range copy.visible() {
			if e.Source == source {
				tokens += e.total()
				if e.Kind == "prompt" {
					prompts++
				}
			}
		}
		if prompts != 1 || tokens != n {
			t.Errorf("%s got %d prompts and %d tokens, issues %v", source, prompts, tokens, copy.issues)
		}
	}
}
