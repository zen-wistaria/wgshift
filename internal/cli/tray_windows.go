package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"wgshift/internal/config"
	"wgshift/internal/state"
)

// FR-024. Only Windows amd64 is distributed. Use a hidden Win32 window and
// the system notification area to avoid a second executable or a GUI runtime.
var user32 = windows.NewLazySystemDLL("user32.dll")
var notifyIcon = windows.NewLazySystemDLL("shell32.dll").NewProc("Shell_NotifyIconW")

type trayPoint struct{ X, Y int32 }
type trayMessage struct {
	Hwnd    uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Pt      trayPoint
	Private uint32
}
type trayClass struct {
	Size, Style                      uint32
	Proc                             uintptr
	ClassExtra, WindowExtra          int32
	Module, Icon, Cursor, Background uintptr
	Menu, Name                       *uint16
	SmallIcon                        uintptr
}
type trayIcon struct {
	Size               uint32
	Hwnd               uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Version            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               windows.GUID
	Balloon            uintptr
}

//go:uintptrescapes
func trayCall(name string, args ...uintptr) uintptr {
	result, _, _ := user32.NewProc(name).Call(args...)
	return result
}
func trayText(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func trayCommand(c commandContext) int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// Hide only a dedicated console, never the caller's terminal.
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	var pid uint32
	if count, _, _ := kernel.NewProc("GetConsoleProcessList").Call(uintptr(unsafe.Pointer(&pid)), 1); count == 1 {
		if hwnd, _, _ := kernel.NewProc("GetConsoleWindow").Call(); hwnd != 0 {
			trayCall("ShowWindow", hwnd, 0)
			defer trayCall("ShowWindow", hwnd, 5)
		}
	}
	const callback = 0x8001
	var icon trayIcon
	class := trayClass{Name: trayText("wgshift.tray")}
	class.Size = uint32(unsafe.Sizeof(class))
	class.Module, _, _ = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	taskbar := trayCall("RegisterWindowMessageW", uintptr(unsafe.Pointer(trayText("TaskbarCreated"))))
	class.Proc = windows.NewCallback(func(hwnd, msg, w, l uintptr) uintptr {
		switch msg {
		case callback:
			if l == 0x205 || l == 0x202 {
				trayMenu(c, hwnd)
			}
			return 0
		case 2:
			trayCall("PostQuitMessage", 0)
			return 0
		case taskbar:
			if icon.Hwnd != 0 {
				notifyIcon.Call(0, uintptr(unsafe.Pointer(&icon)))
			}
			return 0
		}
		return trayCall("DefWindowProcW", hwnd, msg, w, l)
	})
	fail := func() int {
		return writeCLIError(c.stderr, "tray_failed", "cannot create notification icon", "run in an interactive Windows session")
	}
	if trayCall("RegisterClassExW", uintptr(unsafe.Pointer(&class))) == 0 {
		return fail()
	}
	defer trayCall("UnregisterClassW", uintptr(unsafe.Pointer(class.Name)), class.Module)
	hwnd := trayCall("CreateWindowExW", 0, uintptr(unsafe.Pointer(class.Name)), 0, 0, 0, 0, 0, 0, 0, 0, class.Module, 0)
	if hwnd == 0 {
		return fail()
	}
	defer trayCall("DestroyWindow", hwnd)
	icon = trayIcon{Hwnd: hwnd, ID: 1, Flags: 7, Message: callback}
	icon.Size = uint32(unsafe.Sizeof(icon))
	icon.Icon = trayCall("LoadIconW", class.Module, 32512)
	if icon.Icon == 0 {
		icon.Icon = trayCall("LoadIconW", 0, 32512)
	}
	copy(icon.Tip[:], windows.StringToUTF16("wgshift "+Version))
	if ok, _, _ := notifyIcon.Call(0, uintptr(unsafe.Pointer(&icon))); ok == 0 {
		return fail()
	}
	defer notifyIcon.Call(2, uintptr(unsafe.Pointer(&icon)))
	var m trayMessage
	for {
		n := int32(trayCall("GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if n == 0 {
			break
		}
		if n < 0 {
			return fail()
		}
		trayCall("TranslateMessage", uintptr(unsafe.Pointer(&m)))
		trayCall("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
	runtime.KeepAlive(class)
	return 0
}

func trayMenu(c commandContext, hwnd uintptr) {
	menu := trayCall("CreatePopupMenu")
	if menu == 0 {
		return
	}
	defer trayCall("DestroyMenu", menu)
	add := func(id uintptr, label string) {
		flags := uintptr(0)
		if id == 0 {
			flags = 1
		}
		text := trayText(label)
		trayCall("AppendMenuW", menu, flags, id, uintptr(unsafe.Pointer(text)))
		runtime.KeepAlive(text)
	}
	profiles, active, _ := config.ListProfiles(c.baseDir)
	dir := config.ProfileDataDir(c.baseDir, active)
	running, _ := state.NewLock(state.LockPath(dir)).Held()
	label := "Stopped"
	if running {
		label = "Running"
	}
	add(0, "wgshift   "+active+"   "+label)
	if ps, err := state.LoadPoolState(state.StatePath(dir)); err == nil && ps.ActiveAddress != nil {
		add(0, *ps.ActiveAddress)
		add(0, fmt.Sprintf("Pool used: %d", ps.NextIndex))
	}
	actions := [][]string{nil, {"start"}, {"stop"}, {"rotate"}, {"status"}, {"doctor"}, {"update"}, {"config", "set", "--interval", "10m"}, {"config", "set", "--interval", "0"}}
	for i, s := range []string{"Start", "Stop", "Rotate IPv6", "Status", "Doctor", "Check for updates", "Rotate every 10m (next start)", "Disable timer (next start)"} {
		add(uintptr(i+1), s)
	}
	add(9, "View recent logs")
	for i, name := range profiles {
		if name != active {
			add(100+uintptr(i), "Use profile: "+name)
		}
	}
	add(10, "Exit tray")
	var pt trayPoint
	trayCall("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
	trayCall("SetForegroundWindow", hwnd)
	id := trayCall("TrackPopupMenu", menu, 0x102, uintptr(pt.X), uintptr(pt.Y), 0, hwnd, 0)
	trayCall("PostMessageW", hwnd, 0, 0, 0)
	if id == 0 {
		return
	}
	if id == 10 {
		trayCall("PostQuitMessage", 0)
		return
	}
	var buf bytes.Buffer
	var args []string
	switch {
	case id == 9:
		f, err := os.Open(state.LogPath(dir))
		if err == nil {
			defer f.Close()
			info, e := f.Stat()
			if e == nil {
				_, _ = f.Seek(max(0, info.Size()-2500), 0)
				_, _ = io.CopyN(&buf, f, 2500)
			}
		}
		if buf.Len() == 0 {
			buf.WriteString("No log entries.")
		}
	case id >= 100 && id-100 < uintptr(len(profiles)):
		if running {
			buf.WriteString("Stop this profile before switching.")
		} else {
			args = []string{"config", "use", profiles[id-100]}
		}
	case id < uintptr(len(actions)):
		args = actions[id]
	}
	if len(args) > 0 {
		runWith(append([]string{"--data-dir", c.baseDir}, args...), &buf, &buf, c.opts)
	}
	message, title := trayText(buf.String()), trayText("wgshift")
	trayCall("MessageBoxW", hwnd, uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), 0)
	runtime.KeepAlive(message)
	runtime.KeepAlive(title)
}
