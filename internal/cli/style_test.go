package cli

// T-002 / NFR-008: style token and plain-mode tests.

import (
	"bytes"
	"strings"
	"testing"
)

func TestStyleFor_NFR008(t *testing.T) {
	tests := []struct {
		name      string
		tty       bool
		env       map[string]string
		wantColor bool
	}{
		{name: "non-tty", tty: false, env: map[string]string{"TERM": "xterm"}, wantColor: false},
		{name: "tty default", tty: true, env: map[string]string{}, wantColor: true},
		{name: "tty xterm", tty: true, env: map[string]string{"TERM": "xterm-256color"}, wantColor: true},
		{name: "tty term dumb", tty: true, env: map[string]string{"TERM": "dumb"}, wantColor: false},
		{name: "tty no_color 1", tty: true, env: map[string]string{"NO_COLOR": "1", "TERM": "xterm"}, wantColor: false},
		{name: "tty no_color empty presence", tty: true, env: map[string]string{"NO_COLOR": "", "TERM": "xterm"}, wantColor: false},
		{name: "tty no_color 0", tty: true, env: map[string]string{"NO_COLOR": "0", "TERM": "xterm"}, wantColor: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := StyleFor(tt.tty, func(key string) (string, bool) {
				value, ok := tt.env[key]
				return value, ok
			})
			if style.IsTTY() != tt.tty {
				t.Errorf("IsTTY() = %v, want %v", style.IsTTY(), tt.tty)
			}
			if style.Enabled() != tt.wantColor {
				t.Errorf("Enabled() = %v, want %v", style.Enabled(), tt.wantColor)
			}
			if !tt.wantColor {
				if got := style.Paint(TokenDestructive, "error"); got != "error" {
					t.Errorf("plain Paint() = %q, want plain text", got)
				}
			}
		})
	}
}

func TestStylePaintTokens_NFR008(t *testing.T) {
	plain := StyleFor(false, func(string) (string, bool) { return "", false })
	color := StyleFor(true, func(string) (string, bool) { return "", false })

	codes := map[Token]string{
		TokenForeground:  "",
		TokenMuted:       "90",
		TokenPrimary:     "32",
		TokenHighlight:   "33",
		TokenSuccess:     "32",
		TokenWarning:     "33",
		TokenDestructive: "31",
		TokenInfo:        "34",
		TokenBorder:      "90",
		TokenInverse:     "7",
	}
	for token, code := range codes {
		if got := plain.Paint(token, "x"); got != "x" {
			t.Errorf("plain Paint(%s) = %q, want %q", token, got, "x")
		}
		if strings.ContainsRune(plain.Paint(token, "x"), '\x1b') {
			t.Errorf("plain Paint(%s) emitted ESC", token)
		}
		got := color.Paint(token, "x")
		if code == "" {
			if got != "x" {
				t.Errorf("color Paint(%s) = %q, want plain %q", token, got, "x")
			}
			continue
		}
		want := "\x1b[" + code + "m" + "x" + "\x1b[0m"
		if got != want {
			t.Errorf("color Paint(%s) = %q, want %q", token, got, want)
		}
	}
	if got := color.Paint(Token("unknown"), "x"); got != "x" {
		t.Errorf("unknown token Paint = %q, want plain %q", got, "x")
	}
	if got := color.Paint(TokenPrimary, ""); got != "" {
		t.Errorf("empty Paint = %q, want empty", got)
	}
}

func TestDetectStyleNonTTY_NFR008(t *testing.T) {
	var buf bytes.Buffer
	style := DetectStyle(&buf)
	if style.Enabled() {
		t.Errorf("DetectStyle(bytes.Buffer).Enabled() = true, want false")
	}
	if style.IsTTY() {
		t.Errorf("DetectStyle(bytes.Buffer).IsTTY() = true, want false")
	}
	if got := style.Paint(TokenDestructive, "error"); got != "error" {
		t.Errorf("DetectStyle buffer Paint = %q, want plain text", got)
	}
}
