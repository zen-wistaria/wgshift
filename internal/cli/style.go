package cli

// T-002 / NFR-008: semantic color tokens and plain-mode rules (DESIGN.md §3, §9).

import (
	"io"
	"os"
)

// Token names a semantic color from DESIGN.md §3. Display code refers to
// tokens, never to raw color values.
type Token string

// Semantic color tokens (DESIGN.md §3).
const (
	TokenForeground  Token = "foreground"
	TokenMuted       Token = "muted-foreground"
	TokenPrimary     Token = "primary"
	TokenHighlight   Token = "highlight"
	TokenSuccess     Token = "success"
	TokenWarning     Token = "warning"
	TokenDestructive Token = "destructive"
	TokenInfo        Token = "info"
	TokenBorder      Token = "border"
	TokenInverse     Token = "primary-foreground"
)

// tokenANSI maps DESIGN.md §3 tokens to ANSI SGR codes. The foreground token
// uses the terminal default and therefore emits no escape sequence.
var tokenANSI = map[Token]string{
	TokenForeground:  "",
	TokenMuted:       "90", // ANSI 8 (bright black)
	TokenPrimary:     "32", // ANSI 2 (green)
	TokenHighlight:   "33", // ANSI 3 (yellow)
	TokenSuccess:     "32", // ANSI 2 (green)
	TokenWarning:     "33", // ANSI 3 (yellow)
	TokenDestructive: "31", // ANSI 1 (red)
	TokenInfo:        "34", // ANSI 4 (blue)
	TokenBorder:      "90", // ANSI 8
	TokenInverse:     "7",  // ANSI inverse
}

// Style carries terminal interactivity and color state for renderers.
type Style struct {
	tty   bool
	color bool
}

// DetectStyle resolves the style for w from its TTY status and the process
// environment (NO_COLOR, TERM). On Windows it enables virtual-terminal
// processing first and drops color when that is unavailable.
func DetectStyle(w io.Writer) Style {
	tty := false
	if f, ok := w.(*os.File); ok && isTTYFile(f) {
		tty = true
		if !enableVirtualTerminal(f) {
			return Style{tty: true}
		}
	}
	return StyleFor(tty, os.LookupEnv)
}

// StyleFor resolves the style from explicit TTY and environment inputs so
// tests and callers can inject them. NO_COLOR disables color by presence;
// TERM=dumb also disables color. TTY state is kept for TTY-only lines.
func StyleFor(isTTY bool, lookupEnv func(string) (string, bool)) Style {
	if lookupEnv == nil {
		lookupEnv = os.LookupEnv
	}
	s := Style{tty: isTTY, color: isTTY}
	if !isTTY {
		return s
	}
	if _, ok := lookupEnv("NO_COLOR"); ok {
		s.color = false
	}
	if term, _ := lookupEnv("TERM"); term == "dumb" {
		s.color = false
	}
	return s
}

// Enabled reports whether ANSI color is active.
func (s Style) Enabled() bool { return s.color }

// IsTTY reports whether the output writer is an interactive terminal.
func (s Style) IsTTY() bool { return s.tty }

// Paint wraps text in the ANSI style for token when color is enabled; in plain
// mode it returns text unchanged with no escape bytes.
func (s Style) Paint(token Token, text string) string {
	if !s.color || text == "" {
		return text
	}
	code, ok := tokenANSI[token]
	if !ok || code == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}
