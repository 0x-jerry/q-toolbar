//go:build windows

package selection

import (
	"log"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	whMouseLL      = 14
	wmLeftButtonDown = 0x0201
	wmLeftButtonUp   = 0x0202
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	procHook = user32.NewProc("SetWindowsHookExW")
	procNext = user32.NewProc("CallNextHookEx")
	procGet  = user32.NewProc("GetMessageW")
	procXlat = user32.NewProc("TranslateMessage")
	procDisp = user32.NewProc("DispatchMessageW")
	procPos  = user32.NewProc("GetCursorPos")
)

type mousePoint struct{ X, Y int32 }

type windowMessage struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       mousePoint
	lPrivate uint32
}

var (
	hookOnce   sync.Once
	hookJobs   chan struct{}
	hookOnText func(string)
	hookState  ClickState
	hookMu     sync.Mutex
	hookCb     uintptr
)

// Start installs a low-level mouse hook and reports selected text.
// The hook callback only classifies the gesture; UI Automation runs on
// another goroutine so a slow app can never stall the mouse.
func Start(onSelect func(string)) {
	hookOnce.Do(func() {
		hookOnText = onSelect
		hookJobs = make(chan struct{}, 1)
		go worker()
		go loop()
	})
}

func loop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hookCb = syscall.NewCallback(mouseProc)
	h, _, err := procHook.Call(whMouseLL, hookCb, 0, 0)
	if h == 0 {
		log.Printf("selection: SetWindowsHookEx failed: %v", err)
		return
	}

	var msg windowMessage
	for {
		ret, _, _ := procGet.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			return
		}
		procXlat.Call(uintptr(unsafe.Pointer(&msg)))
		procDisp.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func mouseProc(nCode int32, wParam uintptr, lParam uintptr) uintptr {
	if nCode < 0 {
		r, _, _ := procNext.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	if p, ok := cursorPos(); ok {
		switch wParam {
		case wmLeftButtonDown:
			hookMu.Lock()
			hookState.Press(p, time.Now())
			hookMu.Unlock()
		case wmLeftButtonUp:
			hookMu.Lock()
			trigger := hookState.Release(p, time.Now())
			hookMu.Unlock()
			if trigger {
				select {
				case hookJobs <- struct{}{}:
				default:
				}
			}
		}
	}

	r, _, _ := procNext.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func cursorPos() (Point, bool) {
	var p mousePoint
	r, _, _ := procPos.Call(uintptr(unsafe.Pointer(&p)))
	return Point{int(p.X), int(p.Y)}, r != 0
}

func worker() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := windows.CoInitializeEx(0, coinitApartment); err != nil {
		log.Printf("selection: CoInitializeEx: %v", err)
		return
	}
	initAutomation()

	for range hookJobs {
		log.Printf("selection: gesture triggered")
		if ownWindowFocused() {
			log.Printf("selection: skipped, own window focused")
			continue
		}
		text, err := readSelection()
		if err == errNoTextPattern {
			// A lazily enabled provider builds its tree asynchronously; the
			// click that woke it up usually finds nothing yet.
			time.Sleep(150 * time.Millisecond)
			text, err = readSelection()
		}
		if err != nil {
			log.Printf("selection: %v", err)
			continue
		}
		text = strings.TrimSpace(text)
		if text == "" || hookOnText == nil {
			log.Printf("selection: skipped, empty text")
			continue
		}
		logVerbosef("selection: emitting %q", text)
		hookOnText(text)
	}
}

func ownWindowFocused() bool {
	hwnd := windows.GetForegroundWindow()
	if hwnd == 0 {
		return false
	}
	var pid uint32
	windows.GetWindowThreadProcessId(hwnd, &pid)
	return pid == windows.GetCurrentProcessId()
}
