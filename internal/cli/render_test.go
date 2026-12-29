package cli

// T-002 / NFR-007 / NFR-008: render layer golden tests (DESIGN.md §9).

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func testColorStyle() Style {
	return StyleFor(true, func(string) (string, bool) { return "", false })
}

func testEnvStyle(isTTY bool, env map[string]string) Style {
	return StyleFor(isTTY, func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	})
}

func TestEventLine_T002_NFR007(t *testing.T) {
	at := time.Date(2026, 12, 29, 10, 15, 30, 0, time.UTC)
	fields := []EventField{
		{Key: "reason", Value: "auto"},
		{Key: "old", Value: "2001:db8:abcd:1200::1/64"},
		{Key: "new", Value: "2001:db8:abcd:1201::1/64"},
		{Key: "next_index", Value: "2"},
		{Key: "duration_ms", Value: "412"},
		{Key: "note", Value: "two words"},
		{Key: "empty", Value: ""},
	}
	const wantTail = ` duration_ms=412 empty="" new=2001:db8:abcd:1201::1/64 next_index=2 note="two words" old=2001:db8:abcd:1200::1/64 reason=auto` + "\n"

	t.Run("plain mode sorted", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteEvent(&buf, Style{}, at, LevelInfo, "rotation_succeeded", fields...); err != nil {
			t.Fatalf("WriteEvent error: %v", err)
		}
		want := "time=2026-12-29T10:15:30Z level=INFO event=rotation_succeeded" + wantTail
		if got := buf.String(); got != want {
			t.Errorf("event line = %q, want %q", got, want)
		}
		if strings.ContainsRune(buf.String(), '\x1b') {
			t.Errorf("plain event line contains ESC: %q", buf.String())
		}
		if fields[0].Key != "reason" {
			t.Errorf("WriteEvent mutated caller fields: first key = %q", fields[0].Key)
		}
	})

	t.Run("utc conversion", func(t *testing.T) {
		wib := time.FixedZone("WIB", 7*60*60)
		local := time.Date(2026, 12, 29, 17, 15, 30, 0, wib)
		var buf bytes.Buffer
		if err := WriteEvent(&buf, Style{}, local, LevelWarn, "pool_exhausted"); err != nil {
			t.Fatalf("WriteEvent error: %v", err)
		}
		want := "time=2026-12-29T10:15:30Z level=WARN event=pool_exhausted\n"
		if got := buf.String(); got != want {
			t.Errorf("event line = %q, want %q", got, want)
		}
	})

	levels := []struct {
		level Level
		token string
	}{
		{LevelInfo, "34"},
		{LevelWarn, "33"},
		{LevelErr, "31"},
	}
	for _, tt := range levels {
		t.Run("color "+string(tt.level), func(t *testing.T) {
			var buf bytes.Buffer
			if err := WriteEvent(&buf, testColorStyle(), at, tt.level, "cleanup_failed", EventField{Key: "error_code", Value: "cleanup_failed"}); err != nil {
				t.Fatalf("WriteEvent error: %v", err)
			}
			want := "time=2026-12-29T10:15:30Z level=\x1b[" + tt.token + "m" + string(tt.level) + "\x1b[0m event=cleanup_failed error_code=cleanup_failed\n"
			if got := buf.String(); got != want {
				t.Errorf("event line = %q, want %q", got, want)
			}
			if got := strings.Count(buf.String(), "\x1b"); got != 2 {
				t.Errorf("ESC count = %d, want 2 (level only)", got)
			}
		})
	}
}

func TestErrorBlock_T002_NFR008(t *testing.T) {
	t.Run("plain with hint", func(t *testing.T) {
		var buf bytes.Buffer
		err := WriteError(&buf, Style{}, "pool_exhausted", "all 16 pool subnets are already used", `stop run then run "wgshift reset"`)
		if err != nil {
			t.Fatalf("WriteError error: %v", err)
		}
		want := "error[pool_exhausted]: all 16 pool subnets are already used\n" +
			"hint                 : stop run then run \"wgshift reset\"\n\n"
		if got := buf.String(); got != want {
			t.Errorf("error block = %q, want %q", got, want)
		}
		if strings.ContainsRune(buf.String(), '\x1b') {
			t.Errorf("plain error block contains ESC")
		}
	})

	t.Run("plain without hint", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteError(&buf, Style{}, "not_running", "no active run session", ""); err != nil {
			t.Fatalf("WriteError error: %v", err)
		}
		want := "error[not_running]: no active run session\n\n"
		if got := buf.String(); got != want {
			t.Errorf("error block = %q, want %q", got, want)
		}
	})

	t.Run("unknown command with code", func(t *testing.T) {
		var buf bytes.Buffer
		err := WriteError(&buf, Style{}, "unknown_command", `unknown config subcommand "st"`, `run "wgshift help" for the command list`)
		if err != nil {
			t.Fatalf("WriteError error: %v", err)
		}
		want := "error[unknown_command]: unknown config subcommand \"st\"\n" +
			"hint                  : run \"wgshift help\" for the command list\n\n"
		if got := buf.String(); got != want {
			t.Errorf("error block = %q, want %q", got, want)
		}
	})

	t.Run("color destructive only on error prefix", func(t *testing.T) {
		var buf bytes.Buffer
		err := WriteError(&buf, testColorStyle(), "run_active", "run session is still active (pid 4821)", "stop it with Ctrl+C then retry this command")
		if err != nil {
			t.Fatalf("WriteError error: %v", err)
		}
		want := "\x1b[31merror\x1b[0m[run_active]: run session is still active (pid 4821)\n" +
			"hint             : stop it with Ctrl+C then retry this command\n\n"
		if got := buf.String(); got != want {
			t.Errorf("error block = %q, want %q", got, want)
		}
		if got := strings.Count(buf.String(), "\x1b"); got != 2 {
			t.Errorf("ESC count = %d, want 2 (error prefix only)", got)
		}
	})

	t.Run("prd error codes format", func(t *testing.T) {
		codes := []string{
			"invalid_config", "invalid_route", "route_exists", "route_not_found",
			"route_limit", "config_missing", "permission_denied", "run_active",
			"not_running", "shutting_down", "rotate_in_progress", "pool_exhausted",
			"state_mismatch", "confirmation_required", "route_add_failed",
			"addr_add_failed", "cleanup_failed", "timeout",
		}
		for _, code := range codes {
			var buf bytes.Buffer
			if err := WriteError(&buf, Style{}, code, "message", "fix hint"); err != nil {
				t.Fatalf("WriteError(%s) error: %v", code, err)
			}
			want := "error[" + code + "]: message\nhint" + strings.Repeat(" ", len("error["+code+"]")-len("hint")) + ": fix hint\n\n"
			if got := buf.String(); got != want {
				t.Errorf("code %s block = %q, want %q", code, got, want)
			}
			if strings.ContainsRune(buf.String(), '\x1b') {
				t.Errorf("code %s emitted ESC in plain mode", code)
			}
		}
	})
}

func TestSummaryRows_T002_NFR008(t *testing.T) {
	rows := []SummaryRow{
		{Label: "prefix", Value: "2001:db8:abcd:1200::/60"},
		{Label: "loopback prefix", Value: "/64"},
		{Label: "pool size", Value: "16 subnets"},
		{Label: "interface", Value: "wg0"},
		{Label: "interval", Value: "10m0s"},
		{Label: "active", Value: ""},
	}
	want := "" +
		"  prefix            2001:db8:abcd:1200::/60\n" +
		"  loopback prefix   /64\n" +
		"  pool size         16 subnets\n" +
		"  interface         wg0\n" +
		"  interval          10m0s\n" +
		"  active            -\n"
	var buf bytes.Buffer
	if err := WriteSummary(&buf, rows); err != nil {
		t.Fatalf("WriteSummary error: %v", err)
	}
	if got := buf.String(); got != want {
		t.Errorf("summary = %q, want %q", got, want)
	}
	if strings.ContainsRune(buf.String(), '\x1b') {
		t.Errorf("summary emitted ESC in plain mode")
	}
	if !strings.Contains(buf.String(), "2001:db8:abcd:1200::/60") {
		t.Errorf("summary truncated IPv6 value")
	}

	t.Run("long label pushes value column", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteSummary(&buf, []SummaryRow{{Label: "abcdefghijklmnopqrst", Value: "v"}}); err != nil {
			t.Fatalf("WriteSummary error: %v", err)
		}
		want := "  abcdefghijklmnopqrst  v\n"
		if got := buf.String(); got != want {
			t.Errorf("summary = %q, want %q", got, want)
		}
	})

	t.Run("long ipv6 not truncated", func(t *testing.T) {
		addr := "2001:db8:abcd:1201:ffff:ffff:ffff:ffff/128"
		var buf bytes.Buffer
		if err := WriteSummary(&buf, []SummaryRow{{Label: "active", Value: addr}}); err != nil {
			t.Fatalf("WriteSummary error: %v", err)
		}
		if !strings.Contains(buf.String(), addr) {
			t.Errorf("summary = %q, missing full IPv6 %q", buf.String(), addr)
		}
	})
}

func TestTable_T002_NFR008(t *testing.T) {
	t.Run("golden aligned table", func(t *testing.T) {
		cols := []TableColumn{
			{Header: "dst"},
			{Header: "dev"},
			{Header: "via"},
			{Header: "metric", Right: true},
			{Header: "owner"},
		}
		rows := [][]string{
			{"::/0", "wg0", "", "100", "config"},
		}
		var buf bytes.Buffer
		if err := WriteTable(&buf, cols, rows, 80); err != nil {
			t.Fatalf("WriteTable error: %v", err)
		}
		want := "" +
			"dst   dev  via  metric  owner\n" +
			"::/0  wg0  -       100  config\n"
		if got := buf.String(); got != want {
			t.Errorf("table = %q, want %q", got, want)
		}
		if strings.ContainsRune(buf.String(), '\x1b') {
			t.Errorf("table emitted ESC in plain mode")
		}
	})

	t.Run("wrap at 80 columns without truncation", func(t *testing.T) {
		owner := "route owned by the active run session on the primary wireguard interface"
		cols := []TableColumn{
			{Header: "dst"},
			{Header: "dev"},
			{Header: "via"},
			{Header: "metric", Right: true},
			{Header: "owner"},
		}
		rows := [][]string{
			{"2001:db8:abcd:1200::/60", "wg0", "fe80::1", "100", owner},
		}
		var buf bytes.Buffer
		if err := WriteTable(&buf, cols, rows, 80); err != nil {
			t.Fatalf("WriteTable error: %v", err)
		}
		out := buf.String()
		lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
		if len(lines) <= 2 {
			t.Errorf("expected wrapped table with more than 2 lines, got %d: %q", len(lines), out)
		}
		for i, line := range lines {
			if len(line) > 80 {
				t.Errorf("line %d length = %d > 80: %q", i, len(line), line)
			}
			if strings.ContainsRune(line, '\x1b') {
				t.Errorf("line %d emitted ESC", i)
			}
			for _, r := range line {
				if r > 127 {
					t.Errorf("line %d has non-ASCII rune %q", i, r)
				}
			}
		}
		for _, want := range []string{"dst", "dev", "via", "metric", "owner", "2001:db8:abcd:1200::/60", "wg0", "fe80::1", "100"} {
			if !strings.Contains(out, want) {
				t.Errorf("wrapped table missing %q in %q", want, out)
			}
		}
		for _, word := range strings.Fields(owner) {
			if !strings.Contains(out, word) {
				t.Errorf("wrapped table dropped owner word %q", word)
			}
		}
	})

	t.Run("long token wrapped not truncated", func(t *testing.T) {
		token := "2001:db8:abcd:1201::1/64"
		var buf bytes.Buffer
		if err := WriteTable(&buf, []TableColumn{{Header: "active"}}, [][]string{{token}}, 10); err != nil {
			t.Fatalf("WriteTable error: %v", err)
		}
		lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
		if len(lines) < 2 {
			t.Fatalf("expected wrapped token lines, got %q", buf.String())
		}
		for i, line := range lines {
			if len(line) > 10 {
				t.Errorf("line %d length = %d > 10: %q", i, len(line), line)
			}
		}
		if got := strings.Join(lines[1:], ""); got != token {
			t.Errorf("wrapped token = %q, want %q", got, token)
		}
	})

	t.Run("wrap text preserves characters", func(t *testing.T) {
		text := "alpha beta gamma 2001:db8:abcd:1201::1/64"
		var gotRunes, wantRunes []rune
		for _, line := range wrapText(text, 12) {
			for _, r := range line {
				if r != ' ' {
					gotRunes = append(gotRunes, r)
				}
			}
		}
		for _, r := range text {
			if r != ' ' {
				wantRunes = append(wantRunes, r)
			}
		}
		if string(gotRunes) != string(wantRunes) {
			t.Errorf("wrapText dropped runes: got %q, want %q", string(gotRunes), string(wantRunes))
		}
	})
}

func TestResetPrompt_T002_FR010(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteResetPrompt(&buf, 3, 16); err != nil {
		t.Fatalf("WriteResetPrompt error: %v", err)
	}
	want := "Reset pool 3/16 used? All usage marks will be cleared. [y/N] "
	if got := buf.String(); got != want {
		t.Errorf("prompt = %q, want %q", got, want)
	}
	if strings.ContainsRune(buf.String(), '\x1b') {
		t.Errorf("prompt emitted ESC")
	}

	tests := []struct {
		answer string
		want   bool
	}{
		{"y", true},
		{"Y", true},
		{"yes", true},
		{"y\n", true},
		{"n", false},
		{"N", false},
		{"", false},
		{"   ", false},
		{"ya", false},
		{"no", false},
		{"1", false},
		{"y n", false},
	}
	for _, tt := range tests {
		if got := ParseResetAnswer(tt.answer); got != tt.want {
			t.Errorf("ParseResetAnswer(%q) = %v, want %v", tt.answer, got, tt.want)
		}
	}
}

func TestRotateOutput_T002_FR008(t *testing.T) {
	t.Run("pipe has no wait line and result only", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteRotateWait(&buf, testEnvStyle(false, map[string]string{"TERM": "xterm"})); err != nil {
			t.Fatalf("WriteRotateWait error: %v", err)
		}
		if buf.Len() != 0 {
			t.Errorf("non-TTY wait line = %q, want empty", buf.String())
		}
		if err := WriteRotateResult(&buf, "2001:db8:abcd:1201::1/64", 2, 16, 2); err != nil {
			t.Fatalf("WriteRotateResult error: %v", err)
		}
		want := "Rotation complete: 2001:db8:abcd:1201::1/64 (used 2/16, next_index=2)\n"
		if got := buf.String(); got != want {
			t.Errorf("rotate result = %q, want %q", got, want)
		}
		if strings.ContainsRune(buf.String(), '\x1b') {
			t.Errorf("pipe rotate output contains ESC")
		}
	})

	t.Run("tty color wait line", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteRotateWait(&buf, testColorStyle()); err != nil {
			t.Fatalf("WriteRotateWait error: %v", err)
		}
		want := "\x1b[34mINFO\x1b[0m waiting for rotate response (max 10s)\n"
		if got := buf.String(); got != want {
			t.Errorf("wait line = %q, want %q", got, want)
		}
	})

	t.Run("tty no_color wait line plain", func(t *testing.T) {
		var buf bytes.Buffer
		style := testEnvStyle(true, map[string]string{"NO_COLOR": "1", "TERM": "xterm"})
		if err := WriteRotateWait(&buf, style); err != nil {
			t.Fatalf("WriteRotateWait error: %v", err)
		}
		want := "INFO waiting for rotate response (max 10s)\n"
		if got := buf.String(); got != want {
			t.Errorf("wait line = %q, want %q", got, want)
		}
		if strings.ContainsRune(buf.String(), '\x1b') {
			t.Errorf("NO_COLOR wait line contains ESC")
		}
	})

	t.Run("rotate error support", func(t *testing.T) {
		var buf bytes.Buffer
		err := WriteError(&buf, testColorStyle(), "timeout", "no rotate response within 10 seconds", "check the run session then try again")
		if err != nil {
			t.Fatalf("WriteError error: %v", err)
		}
		want := "\x1b[31merror\x1b[0m[timeout]: no rotate response within 10 seconds\n" +
			"hint          : check the run session then try again\n\n"
		if got := buf.String(); got != want {
			t.Errorf("rotate error = %q, want %q", got, want)
		}
	})
}
