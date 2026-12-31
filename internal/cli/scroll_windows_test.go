package cli

import (
	"golang.org/x/sys/windows"
	"testing"
)

func TestPromptBuffer_FR014(t *testing.T) {
	for _, tc := range []struct{ top, bottom, cursor, rows, want int16 }{
		{0, 29, 0, 9001, 30}, {0, 29, 29, 9001, 30}, {100, 129, 129, 9001, 130},
		{10, 39, 210, 9001, 211}, {0, 59, 41, 60, 60}, {500, 529, 91, 9001, 92},
	} {
		info := windows.ConsoleScreenBufferInfo{Window: windows.SmallRect{Top: tc.top, Bottom: tc.bottom}, Size: windows.Coord{X: 120, Y: tc.rows}, CursorPosition: windows.Coord{Y: tc.cursor}}
		if got := promptHeight(info); got != tc.want {
			t.Errorf("prompt height = %d, want %d", got, tc.want)
		}
	}
}
