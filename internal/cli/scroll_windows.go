package cli

import (
	"io"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	consoleProcessList = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleProcessList")
	setBufferSize      = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleScreenBufferSize")
)

// FR-014 AC6: conhost permits scrolling to the end of its entire buffer,
// even when the prompt is the only line. Keep the visible window and all
// rows through the cursor, including history above the viewport.
func promptHeight(info windows.ConsoleScreenBufferInfo) int16 {
	return max(info.Window.Bottom-info.Window.Top+1, info.CursorPosition.Y+1)
}

func resizeConsole(h windows.Handle, width, height int16) bool {
	// COORD is passed by value, with X in the low word.
	size := uint32(uint16(width)) | uint32(uint16(height))<<16
	ok, _, _ := setBufferSize.Call(uintptr(h), uintptr(size))
	return ok != 0
}

func fitConsolePrompt(h windows.Handle) func() {
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(h, &info) != nil {
		return nil
	}
	rows := promptHeight(info)
	if rows >= info.Size.Y || !resizeConsole(h, info.Size.X, rows) {
		return nil
	}
	return func() {
		// Restore space for long command output without undoing a manual resize.
		var current windows.ConsoleScreenBufferInfo
		if windows.GetConsoleScreenBufferInfo(h, &current) == nil && current.Size.Y < info.Size.Y {
			resizeConsole(h, current.Size.X, info.Size.Y)
		}
	}
}

func readPromptLine(in io.Reader, stdout io.Writer) (string, error) {
	if restore := limitPrompt(stdout); restore != nil {
		defer restore()
	}
	return readLine(in)
}

func limitPrompt(stdout io.Writer) func() {
	// Never resize a parent shell's buffer or change persistent settings.
	if f, ok := stdout.(*os.File); ok {
		var pid uint32
		if count, _, _ := consoleProcessList.Call(uintptr(unsafe.Pointer(&pid)), 1); count == 1 {
			return fitConsolePrompt(windows.Handle(f.Fd()))
		}
	}
	return nil
}
