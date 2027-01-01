package cli

import (
	"io"
	"os"

	"golang.org/x/sys/windows"
)

func editMode(in *os.File, out io.Writer) (func(), error) {
	h := windows.Handle(in.Fd())
	var original uint32
	if err := windows.GetConsoleMode(h, &original); err != nil {
		return nil, err
	}
	mode := original &^ (windows.ENABLE_LINE_INPUT | windows.ENABLE_ECHO_INPUT | windows.ENABLE_PROCESSED_INPUT)
	if err := windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_INPUT); err != nil {
		return nil, err
	}
	resize := limitPrompt(out)
	return func() {
		_ = windows.SetConsoleMode(h, original)
		if resize != nil {
			resize()
		}
	}, nil
}

func screenRows(f *os.File) int {
	var info windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(windows.Handle(f.Fd()), &info) != nil {
		return 0
	}
	return int(info.Window.Bottom-info.Window.Top) + 1
}
