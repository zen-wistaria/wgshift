package daemon

import (
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Level is the severity label on an event line (DESIGN.md §9).
type Level string

// Event levels (DESIGN.md §9).
const (
	LevelInfo Level = "INFO"
	LevelWarn Level = "WARN"
	LevelErr  Level = "ERR"
)

// Field is one key=value pair on an event line.
type Field struct {
	Key   string
	Value string
}

// EmitFunc writes one structured event. The CLI wires this to cli.WriteEvent
// so event lines share the CLI style/color rules without daemon importing cli
// (internal/cli imports daemon to dispatch `run`, so the reverse import would
// be a cycle).
type EmitFunc func(at time.Time, level Level, event string, fields ...Field) error

// Event names from PRD §15.
const (
	EventSessionStarted          = "session_started"
	EventReconciliationCompleted = "reconciliation_completed"
	EventSessionReady            = "session_ready"
	EventRotationSucceeded       = "rotation_succeeded"
	EventRotationFailed          = "rotation_failed"
	EventTokenStatsFailed        = "token_stats_failed"
	EventCleanupCompleted        = "cleanup_completed"
	EventCleanupFailed           = "cleanup_failed"
)

// writeEvent formats one event line like DESIGN.md §9: UTC RFC 3339 time,
// plain key=value fields sorted by key, no ANSI styling.
func writeEvent(w io.Writer, at time.Time, level Level, event string, fields ...Field) error {
	sorted := append([]Field(nil), fields...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Key < sorted[j].Key })
	var b strings.Builder
	b.WriteString("time=")
	b.WriteString(at.UTC().Format(time.RFC3339))
	b.WriteString(" level=")
	b.WriteString(string(level))
	b.WriteString(" event=")
	b.WriteString(event)
	for _, f := range sorted {
		b.WriteByte(' ')
		b.WriteString(f.Key)
		b.WriteByte('=')
		b.WriteString(formatEventValue(f.Value))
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

// event emits one event and ignores output errors: a closed log pipe must not
// abort cleanup of OS resources.
func (d *Daemon) event(level Level, name string, fields ...Field) {
	if d.emit == nil {
		return
	}
	_ = d.emit(d.now().UTC(), level, name, fields...)
}
