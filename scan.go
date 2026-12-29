package main

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type input struct{ path, source string }
type scan struct {
	files  []input
	seen   map[string]bool
	issues *ledger
}

func (s *scan) add(path, source string) {
	if len(s.files) >= 50000 {
		s.issues.warn("目录扫描达到上限")
		return
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil || s.seen[path] {
		return
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	s.seen[path] = true
	s.files = append(s.files, input{path, source})
}
func (s *scan) match(pattern, source string) {
	paths, _ := filepath.Glob(pattern)
	for _, p := range paths {
		s.add(p, source)
	}
}
func (s *scan) walk(root, source string) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		if !os.IsNotExist(err) {
			s.issues.warn("日志目录不可访问")
		}
		return
	}
	visited := 0
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		visited++
		if visited > 100000 || len(s.files) >= 50000 {
			s.issues.warn("目录扫描达到上限")
			return filepath.SkipAll
		}
		if err != nil {
			s.issues.warn("部分路径不可访问")
			return nil
		}
		n := d.Name()
		if d.IsDir() {
			if n == "node_modules" || n == ".git" || n == "secrets" || n == "attachments" || n == "cache" || n == "logs" || strings.Count(filepath.ToSlash(strings.TrimPrefix(path, root)), "/") > 9 {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		src := source
		if src == "" {
			normalized := filepath.ToSlash(path)
			switch {
			case strings.Contains(normalized, "/agent-host/sessions/"), strings.Contains(normalized, "/agent-host/projects/"):
				src = "grok_host"
			case strings.Contains(normalized, "/.grok/sessions/"), n == "prompt_history.jsonl" && strings.Contains(normalized, "/sessions/"):
				src = "grok"
			case n == "db.sqlite" && strings.Contains(normalized, "/cli/db/"):
				src = "zcode"
			case strings.Contains(normalized, "/codex-accounts/") || strings.Contains(normalized, "/codex-runtime-home/"):
				if !strings.HasPrefix(n, "rollout-") {
					return nil
				}
				src = "orca_codex"
			case strings.Contains(normalized, "/claude-profiles/") && strings.Contains(normalized, "/projects/"):
				src = "orca_claude"
			case strings.Contains(normalized, "/.qoder/projects/") || strings.Contains(normalized, "/.qoder-cn/projects/"):
				src = "qoder"
			case strings.Contains(normalized, "/.codebuddy/projects/"):
				src = "codebuddy"
			case strings.Contains(normalized, "/.factory/sessions/") || strings.Contains(normalized, "/.factory/projects/"):
				src = "droid"
			case strings.Contains(normalized, "/.openclaw/agents/") && strings.Contains(normalized, "/sessions/"):
				src = "openclaw"
			case n == "statev2.sqlite":
				src = "desktop"
			case strings.HasPrefix(n, "opencode") && strings.HasSuffix(n, ".db"):
				src = "opencode"
			case n == "state.vscdb":
				src = "cursor"
			case n == "conversations.json" || strings.Contains(normalized, "/chat_sessions/") || strings.Contains(normalized, "/.dsh/"):
				src = "deepseek"
			case n == "transcript_full.jsonl" && strings.Contains(normalized, "/.system_generated/logs/"):
				src = "agy"
			case strings.HasPrefix(n, "rollout-"):
				src = "codex"
			case strings.Contains(normalized, "/chatSessions/"):
				src = "vscode"
			case strings.Contains(normalized, "/.claude/") || strings.Contains(normalized, "/projects/"):
				src = "claude"
			case strings.Contains(normalized, "/conversations/") && strings.HasSuffix(n, ".db"):
				src = "agy"
			case n == "events.jsonl":
				src = "copilot"
			case n == "ui_messages.json":
				src = "cline"
			case strings.Contains(normalized, "/chats/"):
				src = "gemini"
			case strings.Contains(n, "session.v"):
				src = "deepseek"
			default:
				return nil
			}
		}
		switch src {
		case "grok_host":
			parent := filepath.Dir(path)
			switch filepath.Base(filepath.Dir(parent)) {
			case "sessions":
				if n == "usage.json" {
					s.add(path, "grok_usage")
				}
			case "agent-transcripts":
				if n == filepath.Base(parent)+".jsonl" {
					s.add(path, "grok_prompts")
				}
			}
		case "droid", "codebuddy", "qoder", "openclaw", "orca_claude":
			if strings.HasSuffix(n, ".jsonl") {
				s.add(path, src)
			}
		case "orca_codex":
			if strings.HasSuffix(n, ".jsonl") || strings.HasSuffix(n, ".jsonl.zst") || strings.HasSuffix(n, ".jsonl.zstd") {
				s.add(path, src)
			}
		case "desktop", "t3", "cursor", "zcode":
			s.add(path, src)
		case "agy":
			if n == "transcript_full.jsonl" {
				dir := filepath.Dir(filepath.Dir(filepath.Dir(path)))
				if _, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(dir)), "conversations", filepath.Base(dir)+".db")); os.IsNotExist(err) {
					s.add(path, src)
				}
			} else if strings.HasSuffix(n, ".db") {
				s.add(path, src)
			} else if strings.HasSuffix(n, ".pb") {
				if _, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(path)), "brain", stem(path), ".system_generated", "logs", "transcript_full.jsonl")); err != nil {
					s.issues.warn("旧版 Antigravity 文件仅有二进制记录")
				}
			}
		case "copilot":
			if n == "events.jsonl" {
				s.add(path, src)
			}
		case "vscode":
			if strings.HasSuffix(n, ".jsonl") || strings.HasSuffix(n, ".json") {
				s.add(path, src)
			}
		case "cline", "roo", "kilo":
			if n == "ui_messages.json" {
				s.add(path, src)
			}
		default:
			if strings.HasSuffix(n, ".jsonl") || strings.HasSuffix(n, ".jsonl.zst") || strings.HasSuffix(n, ".jsonl.zstd") || strings.HasSuffix(n, ".json") && src != "claude" && src != "codex" {
				s.add(path, src)
			}
		}
		return nil
	})
}
func discover(home string) *scan {
	s := &scan{seen: map[string]bool{}, issues: newLedger()}
	dir := func(path string) string { return filepath.Join(home, path) }
	for _, app := range []input{{dir(".pp-code"), "desktop"}, {dir(".t3"), "t3"}, {os.Getenv("T3CODE_HOME"), "t3"}, {os.Getenv("PP_CODE_HOME"), "desktop"}} {
		if app.path == "" {
			continue
		}
		base := filepath.Join(app.path, "userdata")
		s.add(filepath.Join(base, "statev2.sqlite"), app.source)
		for _, spec := range []input{{"*/projects", "claude"}, {"*/*/projects", "claude"}, {"antigravity/*/antigravity-acp/conversations", "agy"}, {"antigravity/*/usage-home/.gemini/antigravity-cli/conversations", "agy"}, {"codex/*/sessions", "codex"}} {
			matches, _ := filepath.Glob(filepath.Join(base, "providers", spec.path))
			for _, p := range matches {
				s.walk(p, spec.source)
			}
		}
	}
	for _, spec := range []input{
		{".qoder/projects", "qoder"}, {".qoder-cn/projects", "qoder"}, {".codebuddy/projects", "codebuddy"},
		{".factory/sessions", "droid"}, {".factory/projects", "droid"},
		{".local/share/muse/sessions", "muse"},
		{".codex/sessions", "codex"}, {".codex/archived_sessions", "codex"}, {".claude/projects", "claude"},
		{".copilot/session-state", "copilot"}, {".pi/agent/sessions", "pi"}, {".muse/sessions", "muse"},
		{".gemini/antigravity/conversations", "agy"}, {".gemini/antigravity-cli/conversations", "agy"}, {".gemini/antigravity-ide/conversations", "agy"}, {".gemini/antigravity-backup/conversations", "agy"}, {".config/antigravity/conversations", "agy"},
		{".dsh/sessions", "deepseek"}, {".deepseek/sessions", "deepseek"}, {".deepseek/history", "deepseek"}, {".deepseek/chat_sessions", "deepseek"},
		{".local/share/opencode/storage/message", "opencode"}, {".continue/sessions", "continue"}, {".kiro/sessions", "kiro"}, {".fx/sessions", "fx"}, {".kimi/sessions", "kimi"}, {".qwen/sessions", "qwen"},
	} {
		s.walk(dir(spec.path), spec.source)
	}
	for _, v := range []struct{ env, sub, source string }{{"QODER_CONFIG_DIR", "projects", "qoder"}, {"QODERCN_CONFIG_DIR", "projects", "qoder"}, {"CODEBUDDY_CONFIG_DIR", "projects", "codebuddy"}, {"CODEX_HOME", "archived_sessions", "codex"}, {"CODEX_HOME", "sessions", "codex"}, {"CODEX_HOME", "archived_sessions", "codex"}, {"CLAUDE_CONFIG_DIR", "projects", "claude"}, {"DSH_HOME", "sessions", "deepseek"}, {"COPILOT_HOME", "session-state", "copilot"}, {"PI_CODING_AGENT_DIR", "sessions", "pi"}, {"MUSE_HOME", "sessions", "muse"}, {"ANTIGRAVITY_DATA_DIR", "conversations", "agy"}} {
		for _, p := range strings.Split(os.Getenv(v.env), ",") {
			if filepath.IsAbs(p) {
				s.walk(filepath.Join(p, v.sub), v.source)
			}
		}
	}
	for _, root := range append([]string{dir(".grok")}, strings.Split(os.Getenv("GROK_HOME"), ",")...) {
		if filepath.IsAbs(root) {
			s.walk(filepath.Join(root, "sessions"), "grok")
			s.walk(filepath.Join(root, "agent-host", "sessions"), "grok_host")
			s.walk(filepath.Join(root, "agent-host", "projects"), "grok_host")
		}
	}
	s.add(dir(".zcode/cli/db/db.sqlite"), "zcode")
	for _, key := range []string{"ZCODE_SESSION_DB_PATH", "ZCODE_SESSION_DB"} {
		if path := os.Getenv(key); filepath.IsAbs(path) {
			s.add(path, "zcode")
		}
	}
	if base := os.Getenv("ZCODE_STORAGE_DIR"); filepath.IsAbs(base) {
		s.add(filepath.Join(base, "cli", "db", "db.sqlite"), "zcode")
	}
	s.match(dir(".openclaw/agents/*/sessions/*.jsonl"), "openclaw")
	if base := os.Getenv("OPENCLAW_STATE_DIR"); filepath.IsAbs(base) {
		s.match(filepath.Join(base, "agents/*/sessions/*.jsonl"), "openclaw")
	}
	s.add(dir(".codex/history.jsonl"), "codex")
	s.add(dir(".claude/history.jsonl"), "claude")
	for _, name := range []string{"antigravity", "antigravity-cli", "antigravity-ide", "antigravity-backup"} {
		base := dir(".gemini/" + name)
		files, _ := filepath.Glob(base + "/brain/*/.system_generated/logs/transcript_full.jsonl")
		for _, p := range files {
			sid := filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(p))))
			if _, err := os.Stat(filepath.Join(base, "conversations", sid+".db")); os.IsNotExist(err) {
				s.add(p, "agy")
			}
		}
	}
	s.match(dir(".local/share/opencode/opencode*.db"), "opencode")
	s.match(dir(".gemini/tmp/*/chats/session-*.json*"), "gemini")
	s.match(dir(".qwen/projects/*/chats/*.json*"), "qwen")
	s.match(dir(".deepseek/conversations.json"), "deepseek")
	s.match(dir(".cursor/projects/*/agent-transcripts/*/*.jsonl"), "cursor")
	s.match(dir(".cursor/projects/*/agent-transcripts/*.jsonl"), "cursor")
	// Use both standard layouts for migrated profiles and respect redirected AppData.
	configs := []string{dir("Library/Application Support"), dir("AppData/Roaming")}
	if current, err := os.UserHomeDir(); err == nil && home == current {
		if cfg, err := os.UserConfigDir(); err == nil {
			configs = append(configs, cfg)
		}
	}
	for _, config := range configs {
		if info, err := os.Stat(config); err == nil && info.IsDir() {
			s.orca(filepath.Join(config, "orca"))
			s.editors(config)
		}
	}
	s.orca(dir(".local/share/orca"))
	s.orca(dir(".config/orca"))
	if base := os.Getenv("ORCA_USER_DATA_PATH"); filepath.IsAbs(base) {
		s.orca(base)
	}
	return s
}

// Orca also launches agents against their normal homes. Scan only its private
// transcript directories here. Native event IDs collapse copies and symlinks.
func (s *scan) orca(root string) {
	for _, spec := range []input{{"codex-accounts/*/home", "orca_codex"}, {"codex-runtime-home/home", "orca_codex"}, {"codex-runtime-home/active/host/home", "orca_codex"}, {"claude-profiles/*/home", "orca_claude"}} {
		homes, _ := filepath.Glob(filepath.Join(root, spec.path))
		for _, home := range homes {
			if spec.source == "orca_claude" {
				s.walk(filepath.Join(home, "projects"), spec.source)
				s.walk(filepath.Join(home, "transcripts"), spec.source)
			} else {
				s.walk(filepath.Join(home, "sessions"), spec.source)
				s.walk(filepath.Join(home, "archived_sessions"), spec.source)
			}
		}
	}
}
func (s *scan) editors(config string) {
	for _, app := range []string{"Code", "Code - Insiders", "Cursor", "Cursor - Nightly", "VSCodium", "Windsurf", "Kiro", "Antigravity", "Trae", "Trae CN", "Windsurf - Next", "Void", "Positron", "Qoder", "Qoder CN", "CodeBuddy", "CodeBuddy CN", "Lingma", "VSCodium - Insiders", "Code - OSS"} {
		u := filepath.Join(config, app, "User")
		bases := []string{u}
		profiles, _ := filepath.Glob(u + "/profiles/*")
		bases = append(bases, profiles...)
		for _, base := range bases {
			g := base + "/globalStorage/"
			if strings.HasPrefix(app, "Cursor") {
				s.add(g+"state.vscdb", "cursor")
			}
			s.match(base+"/workspaceStorage/*/chatSessions/*.json*", "vscode")
			s.walk(g+"emptyWindowChatSessions", "vscode")
			s.walk(g+"saoudrizwan.claude-dev/tasks", "cline")
			s.walk(g+"rooveterinaryinc.roo-cline/tasks", "roo")
			s.walk(g+"kilocode.kilo-code/tasks", "kilo")
			s.walk(g+"openai.chatgpt/sessions", "codex")
			s.walk(g+"anthropic.claude-code/projects", "claude")
			s.walk(g+"github.copilot-chat/session-state", "copilot")
		}
	}
}

func (l *ledger) read(in input) {
	defer func() {
		if recover() != nil {
			l.warn("部分会话未能解析")
		}
	}()
	l.files++
	p, src := in.path, in.source
	if src == "grok" && filepath.Base(p) == "prompt_history.jsonl" {
		l.grokHistory(p)
		return
	}
	if filepath.Base(p) == "history.jsonl" && (src == "claude" || src == "codex") {
		l.history(p, src)
		return
	}
	switch src {
	case "grok_usage":
		l.grokUsage(p)
	case "grok_prompts":
		l.grokTranscript(p)
	case "desktop", "t3":
		l.appDB(p, src)
	case "agy":
		if strings.HasSuffix(p, ".jsonl") {
			l.agyTranscript(p)
		} else {
			l.agy(p)
		}
	case "vscode", "cline", "roo", "kilo":
		l.editor(p, src)
	case "orca_codex", "orca_claude":
		native := newLedger()
		native.transcript(p, strings.TrimPrefix(src, "orca_"))
		for key, row := range native.rows {
			row.Source = src
			native.rows[key] = row
		}
		l.merge(native)
	case "droid":
		l.droid(p)
	case "opencode", "zcode":
		if src == "zcode" || strings.HasSuffix(p, ".db") {
			l.openCode(p, src)
		} else {
			l.conversation(p, src)
		}
	case "cursor":
		if strings.HasSuffix(p, ".vscdb") {
			l.cursor(p)
		} else {
			l.transcript(p, src)
		}
	default:
		if strings.HasSuffix(p, ".json") {
			l.conversation(p, src)
		} else {
			l.transcript(p, src)
		}
	}
}
func (s *scan) run(ctx context.Context, progress func(int, int)) *ledger {
	l := s.issues
	sort.SliceStable(s.files, func(i, j int) bool { return s.files[i].source < s.files[j].source })
	work := make(chan input)
	results := make(chan *ledger, 3)
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for f := range work {
				part := newLedger()
				part.read(f)
				results <- part
			}
		})
	}
	go func() {
		defer func() { close(work); wg.Wait(); close(results) }()
		for _, f := range s.files {
			select {
			case work <- f:
			case <-ctx.Done():
				return
			}
		}
	}()
	last := time.Time{}
	for part := range results {
		l.merge(part)
		if time.Since(last) > 120*time.Millisecond {
			progress(l.files, len(s.files))
			last = time.Now()
		}
	}
	if ctx.Err() != nil {
		l.warn("扫描已提前结束")
	}
	return l
}
