package cli

// T-002 / NFR-007 / NFR-008: CLI render layer per DESIGN.md §9.

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Level is the severity label on an event line.
type Level string

// Event levels (DESIGN.md §9).
const (
	LevelInfo Level = "INFO"
	LevelWarn Level = "WARN"
	LevelErr  Level = "ERR"
)

// EventField is one key=value pair on an event line.
type EventField struct {
	Key   string
	Value string
}

var levelTokens = map[Level]Token{
	LevelInfo: TokenInfo,
	LevelWarn: TokenWarning,
	LevelErr:  TokenDestructive,
}

// WriteEvent writes one event line in DESIGN.md §9 format. Fields are sorted
// by key; only the level label is colored when color is enabled.
func WriteEvent(w io.Writer, style Style, at time.Time, level Level, event string, fields ...EventField) error {
	sorted := append([]EventField(nil), fields...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })

	var b strings.Builder
	b.WriteString("time=")
	b.WriteString(at.UTC().Format(time.RFC3339))
	b.WriteString(" level=")
	levelText := string(level)
	if token, ok := levelTokens[level]; ok {
		levelText = style.Paint(token, levelText)
	}
	b.WriteString(levelText)
	b.WriteString(" event=")
	b.WriteString(event)
	for _, field := range sorted {
		b.WriteByte(' ')
		b.WriteString(field.Key)
		b.WriteByte('=')
		b.WriteString(formatEventValue(field.Value))
	}
	b.WriteByte('\n')
	_, err := io.WriteString(w, b.String())
	return err
}

func formatEventValue(value string) string {
	if value == "" {
		return `""`
	}
	for _, r := range value {
		if r <= ' ' || r == '"' || r == '\\' {
			return strconv.Quote(value)
		}
	}
	return value
}

// WriteError writes the error block (DESIGN.md §9): error[code]: message and
// an optional hint line whose colon aligns with the error colon, followed by a
// blank line. Destructive color applies only to the "error" prefix.
func WriteError(w io.Writer, style Style, code, message, hint string) error {
	if code == "unknown_command" {
		var b strings.Builder
		b.WriteString(style.Paint(TokenDestructive, "error"))
		b.WriteString(" : ")
		b.WriteString(message)
		b.WriteByte('\n')
		if hint != "" {
			b.WriteString("hint  : ")
			b.WriteString(hint)
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
		_, err := io.WriteString(w, b.String())
		return err
	}
	var b strings.Builder
	prefix := "error[" + code + "]:"
	b.WriteString(style.Paint(TokenDestructive, "error"))
	b.WriteString(prefix[len("error"):])
	b.WriteByte(' ')
	b.WriteString(message)
	b.WriteByte('\n')
	if hint != "" {
		const hintLabel = "hint"
		b.WriteString(hintLabel)
		pad := len(prefix) - 1 - len(hintLabel)
		if pad < 0 {
			pad = 0
		}
		b.WriteString(strings.Repeat(" ", pad))
		b.WriteString(": ")
		b.WriteString(hint)
		b.WriteByte('\n')
	}
	b.WriteByte('\n')
	_, err := io.WriteString(w, b.String())
	return err
}

// SummaryRow is one label/value pair in a summary block.
type SummaryRow struct {
	Label string
	Value string
}

// WriteSummary writes two-space indented, aligned label/value rows. Empty
// values render as "-"; values (including IPv6 addresses) are never truncated.
func WriteSummary(w io.Writer, rows []SummaryRow) error {
	maxLabel := 0
	for _, row := range rows {
		if n := utf8.RuneCountInString(row.Label); n > maxLabel {
			maxLabel = n
		}
	}
	// DESIGN.md examples align summary values at column 20; longer labels push
	// the value column right by keeping a two-space gap.
	valueCol := 2 + maxLabel + 2
	if valueCol < 20 {
		valueCol = 20
	}

	var b strings.Builder
	for _, row := range rows {
		value := row.Value
		if strings.TrimSpace(value) == "" {
			value = "-"
		}
		pad := valueCol - 2 - utf8.RuneCountInString(row.Label)
		if pad < 2 {
			pad = 2
		}
		b.WriteString("  ")
		b.WriteString(row.Label)
		b.WriteString(strings.Repeat(" ", pad))
		b.WriteString(value)
		b.WriteByte('\n')
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// TableColumn is one column of a borderless ASCII table. Right aligns numeric
// data cells; headers stay left-aligned.
type TableColumn struct {
	Header string
	Right  bool
}

const defaultTableWidth = 80

// WriteTable writes a borderless header and aligned ASCII columns. Values are
// padded and wrapped to fit maxWidth (80 when maxWidth <= 0) without truncation.
func WriteTable(w io.Writer, columns []TableColumn, rows [][]string, maxWidth int) error {
	if maxWidth <= 0 {
		maxWidth = defaultTableWidth
	}

	n := len(columns)
	for _, row := range rows {
		if len(row) > n {
			n = len(row)
		}
	}
	if n == 0 {
		return nil
	}
	cols := make([]TableColumn, n)
	copy(cols, columns)

	natural := make([]int, n)
	for i, col := range cols {
		natural[i] = utf8.RuneCountInString(col.Header)
	}
	data := make([][]string, len(rows))
	for r, row := range rows {
		cells := make([]string, n)
		for c := 0; c < n; c++ {
			value := ""
			if c < len(row) {
				value = row[c]
			}
			if strings.TrimSpace(value) == "" {
				value = "-"
			}
			cells[c] = value
			if width := utf8.RuneCountInString(value); width > natural[c] {
				natural[c] = width
			}
		}
		data[r] = cells
	}
	for i := range natural {
		if natural[i] < 1 {
			natural[i] = 1
		}
	}

	available := maxWidth - 2*(n-1)
	if available < n {
		available = n
	}
	widths := append([]int(nil), natural...)
	sum := 0
	for _, width := range widths {
		sum += width
	}
	if sum > available {
		mins := make([]int, n)
		minSum := 0
		for i, col := range cols {
			mins[i] = utf8.RuneCountInString(col.Header)
			if mins[i] < 1 {
				mins[i] = 1
			}
			minSum += mins[i]
		}
		if minSum > available {
			for i := range mins {
				mins[i] = 1
			}
		}
		for sum > available {
			widest := -1
			for i, width := range widths {
				if width <= mins[i] {
					continue
				}
				if widest == -1 || width > widths[widest] {
					widest = i
				}
			}
			if widest == -1 {
				break
			}
			widths[widest]--
			sum--
		}
	}

	var out strings.Builder
	writeRow := func(cells []string, header bool) {
		wrapped := make([][]string, n)
		lines := 1
		for i, cell := range cells {
			pieces := []string{""}
			if cell != "" {
				pieces = wrapText(cell, widths[i])
			}
			wrapped[i] = pieces
			if len(pieces) > lines {
				lines = len(pieces)
			}
		}
		for line := 0; line < lines; line++ {
			var row strings.Builder
			for i := 0; i < n; i++ {
				piece := ""
				if line < len(wrapped[i]) {
					piece = wrapped[i][line]
				}
				pad := widths[i] - utf8.RuneCountInString(piece)
				if pad < 0 {
					pad = 0
				}
				if !header && cols[i].Right {
					row.WriteString(strings.Repeat(" ", pad))
					row.WriteString(piece)
				} else {
					row.WriteString(piece)
					row.WriteString(strings.Repeat(" ", pad))
				}
				if i < n-1 {
					row.WriteString("  ")
				}
			}
			out.WriteString(strings.TrimRight(row.String(), " "))
			out.WriteByte('\n')
		}
	}

	headers := make([]string, n)
	for i, col := range cols {
		headers[i] = col.Header
	}
	writeRow(headers, true)
	for _, row := range data {
		writeRow(row, false)
	}
	_, err := io.WriteString(w, out.String())
	return err
}

// wrapText wraps text to width runes, preferring word boundaries. Tokens
// longer than width are split into chunks; no characters are dropped.
func wrapText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{"-"}
	}
	var lines []string
	current := make([]rune, 0, width)
	flush := func() {
		if len(current) > 0 {
			lines = append(lines, string(current))
			current = current[:0]
		}
	}
	for _, word := range words {
		runes := []rune(word)
		if len(current) > 0 && len(current)+1+len(runes) <= width {
			current = append(current, ' ')
			current = append(current, runes...)
			continue
		}
		if len(current) > 0 {
			flush()
		}
		if len(runes) <= width {
			current = append(current, runes...)
			continue
		}
		for len(runes) > width {
			lines = append(lines, string(runes[:width]))
			runes = runes[width:]
		}
		current = append(current, runes...)
	}
	flush()
	if len(lines) == 0 {
		return []string{"-"}
	}
	return lines
}

// ParseResetAnswer reports whether answer confirms the reset. Only "y" and
// "yes" (case-insensitive, surrounding space ignored) confirm.
func ParseResetAnswer(answer string) bool {
	switch strings.ToLower(strings.TrimSpace(answer)) {
	case "y", "yes":
		return true
	default:
		return false
	}
}

// WriteResetPrompt writes the reset confirmation question without a newline.
func WriteResetPrompt(w io.Writer, used, total int) error {
	_, err := fmt.Fprintf(w, "Reset pool %d/%d used? All usage marks will be cleared. [y/N] ", used, total)
	return err
}

// WriteRotateWait writes the static waiting line only on a TTY; pipes get no
// wait line (DESIGN.md §9). INFO is colored when color is enabled.
func WriteRotateWait(w io.Writer, style Style) error {
	if !style.IsTTY() {
		return nil
	}
	label := style.Paint(TokenInfo, string(LevelInfo))
	_, err := fmt.Fprintf(w, "%s waiting for rotate response (max 10s)\n", label)
	return err
}

// WriteRotateResult writes the rotate success line (DESIGN.md §10 S-03).
func WriteRotateResult(w io.Writer, address string, used, total int, nextIndex uint64) error {
	_, err := fmt.Fprintf(w, "Rotation complete: %s (used %d/%d, next_index=%d)\n", address, used, total, nextIndex)
	return err
}
