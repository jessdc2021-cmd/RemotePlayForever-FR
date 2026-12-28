//go:build windows

package platform

import (
	"fmt"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var pGetForeground = u.NewProc("GetForegroundWindow")
var pSendInput = u.NewProc("SendInput")
var pEnumWindows = u.NewProc("EnumWindows")
var pGetText = u.NewProc("GetWindowTextW")
var pIsVisible = u.NewProc("IsWindowVisible")
var pGetRect = u.NewProc("GetWindowRect")
var pMap = u.NewProc("MapVirtualKeyW")
var pMetrics = u.NewProc("GetSystemMetrics")

type rect struct{ L, T, R, B int32 }
type input struct {
	Type uint32
	Data [40]byte
}
type Injector struct {
	mu     sync.Mutex
	Target uintptr
	held   map[string]bool
}

func New() *Injector { return &Injector{held: map[string]bool{}} }
func (i *Injector) Apply(keys []string, x, y int, down bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	fg, _, _ := pGetForeground.Call()
	if fg == 0 || i.Target == 0 || fg != i.Target {
		return
	}
	want := map[string]bool{}
	for _, k := range keys {
		want[k] = true
	}
	for k := range i.held {
		if !want[k] {
			i.key(k, true)
		}
	}
	for k := range want {
		if !i.held[k] {
			i.key(k, false)
		}
	}
	i.held = want
	_ = x
	_ = y
	_ = down
}
func (i *Injector) key(code string, up bool) {
	vk, ext := codeToVK(code)
	if vk == 0 {
		return
	}
	scan, _, _ := pMap.Call(uintptr(vk), 0)
	flags := uint32(0x0008)
	if up {
		flags |= 0x0002
	}
	if ext {
		flags |= 0x0001
	}
	var b input
	b.Type = 1
	*(*uint16)(unsafe.Pointer(&b.Data[0])) = uint16(scan)
	*(*uint32)(unsafe.Pointer(&b.Data[4])) = flags
	pSendInput.Call(1, uintptr(unsafe.Pointer(&b)), unsafe.Sizeof(b))
}
func codeToVK(c string) (uint16, bool) {
	if strings.HasPrefix(c, "Key") && len(c) == 4 {
		return uint16(c[3]), false
	}
	if strings.HasPrefix(c, "Digit") && len(c) == 6 {
		return uint16(c[5]), false
	}
	m := map[string]uint16{"Space": 0x20, "Enter": 0x0D, "Escape": 0x1B, "Tab": 0x09, "Backspace": 0x08, "ShiftLeft": 0xA0, "ShiftRight": 0xA1, "ControlLeft": 0xA2, "ControlRight": 0xA3, "AltLeft": 0xA4, "AltRight": 0xA5, "ArrowUp": 0x26, "ArrowDown": 0x28, "ArrowLeft": 0x25, "ArrowRight": 0x27, "F1": 0x70, "F2": 0x71, "F3": 0x72, "F4": 0x73, "F5": 0x74}
	v := m[c]
	return v, c == "ArrowUp" || c == "ArrowDown" || c == "ArrowLeft" || c == "ArrowRight" || c == "AltRight" || c == "ControlRight"
}
func (i *Injector) SetTarget(hwnd uintptr) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Target = hwnd
	i.held = map[string]bool{}
}
func Windows() []string {
	out := []string{}
	cb := syscall.NewCallback(func(hwnd, lp uintptr) uintptr {
		vis, _, _ := pIsVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		buf := make([]uint16, 512)
		n, _, _ := pGetText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 {
			var r rect
			pGetRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
			out = append(out, fmt.Sprintf("HWND=%#x | %s | %dx%d", hwnd, syscall.UTF16ToString(buf), r.R-r.L, r.B-r.T))
		}
		return 1
	})
	pEnumWindows.Call(cb, 0)
	return out
}
func Monitors() []string {
	w, _, _ := pMetrics.Call(0)
	h, _, _ := pMetrics.Call(1)
	return []string{fmt.Sprintf("Écran principal: %dx%d (coordonnées globales non calibrées)", w, h)}
}
