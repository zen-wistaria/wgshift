//go:build integration && windows

package cli

import (
	"io"
	"os"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Exercise conhost on a private, inactive screen buffer only.
func privateConsole(t *testing.T) *os.File {
	t.Helper()
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	raw, _, err := kernel.NewProc("CreateConsoleScreenBuffer").Call(windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, 0, 1, 0)
	h := windows.Handle(raw)
	if h == windows.InvalidHandle {
		if err == windows.ERROR_INVALID_HANDLE {
			t.Skip("requires a Windows console")
		}
		t.Fatal(err)
	}
	out := os.NewFile(uintptr(h), "CONOUT$")
	t.Cleanup(func() { out.Close() })
	return out
}

// FR-014: scrolling should stop at the last line of output.
func TestIntegrationPromptScroll_FR014(t *testing.T) {
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	h := windows.Handle(privateConsole(t).Fd())
	info := func() windows.ConsoleScreenBufferInfo {
		var b windows.ConsoleScreenBufferInfo
		if err := windows.GetConsoleScreenBufferInfo(h, &b); err != nil {
			t.Fatal(err)
		}
		return b
	}
	initial := info()
	height := initial.Window.Bottom - initial.Window.Top + 1
	rows := height + 900
	if !resizeConsole(h, initial.Size.X, rows) {
		t.Fatal("cannot reserve history")
	}
	for _, y := range []int16{0, height + 70, height + 700} {
		if err := windows.SetConsoleCursorPosition(h, windows.Coord{X: 9, Y: y}); err != nil {
			t.Fatal(err)
		}
		restore := fitConsolePrompt(h)
		if restore == nil {
			t.Fatal("buffer was not trimmed")
		}
		b := info()
		if b.Size.Y != max(height, y+1) || b.CursorPosition.Y != y || b.Window.Bottom+1 != b.Size.Y {
			t.Fatalf("unexpected prompt geometry: %+v", b)
		}
		if y > height {
			top := b.Window
			top.Top, top.Bottom = 0, height-1
			move := kernel.NewProc("SetConsoleWindowInfo")
			for _, target := range []windows.SmallRect{top, b.Window} {
				if ok, _, err := move.Call(uintptr(h), 1, uintptr(unsafe.Pointer(&target))); ok == 0 || info().Window != target {
					t.Fatalf("scroll failed: %v", err)
				}
			}
		}
		restore()
		if got := info(); got.Size.Y != rows || got.CursorPosition.Y != y {
			t.Fatalf("restore changed cursor: %+v", got)
		}
	}
}

// FR-038: verify the actual visible cells, not just the escape sequences.
func TestIntegrationClear_FR038(t *testing.T) {
	read := windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleOutputCharacterW")
	for _, keys := range []string{"cls\r", "clear\r", "\x0c"} {
		out := privateConsole(t)
		h := windows.Handle(out.Fd())
		if !enableVirtualTerminal(out) {
			t.Fatal("cannot enable virtual terminal processing")
		}
		info := func() windows.ConsoleScreenBufferInfo {
			var b windows.ConsoleScreenBufferInfo
			if err := windows.GetConsoleScreenBufferInfo(h, &b); err != nil {
				t.Fatal(err)
			}
			return b
		}
		b := info()
		height := b.Window.Bottom - b.Window.Top + 1
		if !resizeConsole(h, b.Size.X, height+900) {
			t.Fatal("cannot reserve scrollback")
		}
		if err := windows.SetConsoleCursorPosition(h, windows.Coord{Y: height + 70}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(out, "old output\r\n"+interactivePrompt); err != nil {
			t.Fatal(err)
		}
		restore := fitConsolePrompt(h)
		if restore == nil {
			t.Fatal("buffer was not trimmed")
		}
		_, err := editLine(strings.NewReader(keys+"\x04"), out, Style{tty: true, color: true}, "", nil)
		if err != io.EOF {
			t.Fatalf("%q: editor returned before the next input: %v", keys, err)
		}
		b = info()
		if b.CursorPosition.Y != b.Window.Top || int(b.CursorPosition.X) != len(interactivePrompt) {
			t.Fatalf("%q: unexpected cursor after clear: %+v", keys, b)
		}
		cells := make([]uint16, int(height)*int(b.Size.X))
		var n uint32
		if ok, _, err := read.Call(uintptr(h), uintptr(unsafe.Pointer(&cells[0])), uintptr(len(cells)), uintptr(b.Window.Top)<<16, uintptr(unsafe.Pointer(&n))); ok == 0 || int(n) != len(cells) {
			t.Fatalf("read screen: %d cells, %v", n, err)
		}
		if got := strings.TrimRight(windows.UTF16ToString(cells), " "); got != strings.TrimRight(interactivePrompt, " ") {
			t.Fatalf("%q: old text visible: %.100q", keys, got)
		}
		restore()
	}
}
