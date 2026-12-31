//go:build integration && windows

package cli

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// FR-014: exercise conhost on a private, inactive screen buffer only.
func TestIntegrationPromptScroll_FR014(t *testing.T) {
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	raw, _, err := kernel.NewProc("CreateConsoleScreenBuffer").Call(windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, 0, 1, 0)
	h := windows.Handle(raw)
	if h == windows.InvalidHandle {
		if err == windows.ERROR_INVALID_HANDLE {
			t.Skip("requires a Windows console")
		}
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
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
