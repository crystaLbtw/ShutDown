//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	procRegisterClassExW         = user32.NewProc("RegisterClassExW")
	procCreateWindowExW          = user32.NewProc("CreateWindowExW")
	procDefWindowProcW           = user32.NewProc("DefWindowProcW")
	procDestroyWindow            = user32.NewProc("DestroyWindow")
	procGetMessageW              = user32.NewProc("GetMessageW")
	procTranslateMessage         = user32.NewProc("TranslateMessage")
	procDispatchMessageW         = user32.NewProc("DispatchMessageW")
	procPostQuitMessage          = user32.NewProc("PostQuitMessage")
	procSendMessageW             = user32.NewProc("SendMessageW")
	procSetWindowTextW           = user32.NewProc("SetWindowTextW")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procShowWindow               = user32.NewProc("ShowWindow")
	procUpdateWindow             = user32.NewProc("UpdateWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procFindWindowW              = user32.NewProc("FindWindowW")
	procMessageBoxW              = user32.NewProc("MessageBoxW")
	procLoadCursorW              = user32.NewProc("LoadCursorW")
	procSetCursor                = user32.NewProc("SetCursor")
	procLoadImageW               = user32.NewProc("LoadImageW")
	procGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	procSetTimer                 = user32.NewProc("SetTimer")
	procKillTimer                = user32.NewProc("KillTimer")
	procGetDpiForWindow          = user32.NewProc("GetDpiForWindow")
	procAdjustWindowRectEx       = user32.NewProc("AdjustWindowRectEx")
	procAdjustWindowRectExForDpi = user32.NewProc("AdjustWindowRectExForDpi")
	procMonitorFromWindow        = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
	procGetDC                    = user32.NewProc("GetDC")
	procReleaseDC                = user32.NewProc("ReleaseDC")
	procInvalidateRect           = user32.NewProc("InvalidateRect")
	procBeginPaint               = user32.NewProc("BeginPaint")
	procEndPaint                 = user32.NewProc("EndPaint")
	procGetClientRect            = user32.NewProc("GetClientRect")
	procSetCapture               = user32.NewProc("SetCapture")
	procReleaseCapture           = user32.NewProc("ReleaseCapture")
	procTrackMouseEvent          = user32.NewProc("TrackMouseEvent")
	procScreenToClient           = user32.NewProc("ScreenToClient")
	procDrawTextW                = user32.NewProc("DrawTextW")

	procCreateFontW        = gdi32.NewProc("CreateFontW")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procSetTextColor       = gdi32.NewProc("SetTextColor")
	procSetBkMode          = gdi32.NewProc("SetBkMode")
	procGetDeviceCaps      = gdi32.NewProc("GetDeviceCaps")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procGdiFlush           = gdi32.NewProc("GdiFlush")

	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procGetModuleFileNameW  = kernel32.NewProc("GetModuleFileNameW")
	procCreateMutexW        = kernel32.NewProc("CreateMutexW")
	procGetTickCount64      = kernel32.NewProc("GetTickCount64")
	procGetSystemDirectoryW = kernel32.NewProc("GetSystemDirectoryW")

	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	WM_DESTROY        = 0x0002
	WM_PAINT          = 0x000F
	WM_CLOSE          = 0x0010
	WM_ERASEBKGND     = 0x0014
	WM_SETCURSOR      = 0x0020
	WM_NCACTIVATE     = 0x0086
	WM_KEYDOWN        = 0x0100
	WM_TIMER          = 0x0113
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONDOWN    = 0x0201
	WM_LBUTTONUP      = 0x0202
	WM_LBUTTONDBLCLK  = 0x0203
	WM_MOUSEWHEEL     = 0x020A
	WM_CAPTURECHANGED = 0x0215
	WM_MOUSELEAVE     = 0x02A3
	WM_DPICHANGED     = 0x02E0

	WS_OVERLAPPED  = 0x00000000
	WS_CAPTION     = 0x00C00000
	WS_SYSMENU     = 0x00080000
	WS_MINIMIZEBOX = 0x00020000

	SW_SHOW    = 5
	SW_RESTORE = 9

	SWP_NOSIZE       = 0x0001
	SWP_NOMOVE       = 0x0002
	SWP_NOZORDER     = 0x0004
	SWP_NOACTIVATE   = 0x0010
	SWP_FRAMECHANGED = 0x0020

	MB_ICONERROR   = 0x00000010
	MB_ICONWARNING = 0x00000030

	IMAGE_ICON  = 1
	SM_CXICON   = 11
	SM_CYICON   = 12
	SM_CXSMICON = 49
	SM_CYSMICON = 50
	IDC_ARROW   = 32512
	IDC_HAND    = 32649
	HTCLIENT    = 1
	LOGPIXELSX  = 88
	TRANSPARENT = 1
	SRCCOPY     = 0x00CC0020
	TME_LEAVE   = 0x00000002
	VK_RETURN   = 0x0D
	VK_ESCAPE   = 0x1B

	DT_LEFT         = 0x0000
	DT_CENTER       = 0x0001
	DT_RIGHT        = 0x0002
	DT_VCENTER      = 0x0004
	DT_SINGLELINE   = 0x0020
	DT_NOPREFIX     = 0x0800
	DT_END_ELLIPSIS = 0x8000

	MONITOR_DEFAULTTONEAREST = 2

	FW_NORMAL   = 400
	FW_SEMIBOLD = 600

	ERROR_ALREADY_EXISTS = 183
	CS_DBLCLKS           = 0x0008
)

type point struct{ X, Y int32 }

type rect struct{ Left, Top, Right, Bottom int32 }

func (r rect) contains(x, y int) bool {
	return x >= int(r.Left) && x < int(r.Right) && y >= int(r.Top) && y < int(r.Bottom)
}

type msgT struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type paintStruct struct {
	Hdc        uintptr
	Erase      int32
	RcPaint    rect
	Restore    int32
	IncUpdate  int32
	RgbReserve [32]byte
}

type bitmapInfo struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
	Colors        [1]uint32
}

type trackMouseEvent struct {
	Size      uint32
	Flags     uint32
	Hwnd      uintptr
	HoverTime uint32
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

func wstr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("")
	}
	return p
}

func loword(v uintptr) int { return int(v & 0xffff) }
func hiword(v uintptr) int { return int((v >> 16) & 0xffff) }

// Signed coordinates packed in an lParam.
func xyFromLParam(l uintptr) (int, int) {
	return int(int16(l & 0xffff)), int(int16((l >> 16) & 0xffff))
}

func createWindow(exStyle uint32, class, text string, style uint32, x, y, w, h int, parent, menu, inst uintptr) uintptr {
	c, t := wstr(class), wstr(text)
	r, _, _ := procCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, menu, inst, 0)
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	return r
}

func setText(h uintptr, s string) {
	p := wstr(s)
	procSetWindowTextW.Call(h, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}

func messageBox(owner uintptr, text, caption string, flags uint32) {
	t, c := wstr(text), wstr(caption)
	procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), uintptr(flags))
	runtime.KeepAlive(t)
	runtime.KeepAlive(c)
}

func createFont(pt float64, weight int, face string, dpi int) uintptr {
	height := -int32(pt*float64(dpi)/72.0 + 0.5)
	f := wstr(face)
	r, _, _ := procCreateFontW.Call(uintptr(height), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(f)))
	runtime.KeepAlive(f)
	return r
}

func windowDPI(h uintptr) int {
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(h); d != 0 {
			return int(d)
		}
	}
	dc, _, _ := procGetDC.Call(0)
	d, _, _ := procGetDeviceCaps.Call(dc, LOGPIXELSX)
	procReleaseDC.Call(0, dc)
	if d == 0 {
		return 96
	}
	return int(d)
}

func adjustWindowRect(r *rect, style, exStyle uint32, dpi int) {
	if procAdjustWindowRectExForDpi.Find() == nil {
		procAdjustWindowRectExForDpi.Call(uintptr(unsafe.Pointer(r)), uintptr(style), 0, uintptr(exStyle), uintptr(dpi))
		return
	}
	procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(r)), uintptr(style), 0, uintptr(exStyle))
}

func clientSize(h uintptr) (int, int) {
	var r rect
	procGetClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

func systemDirectory() string {
	buf := make([]uint16, 300)
	n, _, _ := procGetSystemDirectoryW.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || int(n) > len(buf) {
		return `C:\Windows\System32`
	}
	return syscall.UTF16ToString(buf[:n])
}

func exePath() string {
	buf := make([]uint16, 1024)
	n, _, _ := procGetModuleFileNameW.Call(0, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:n])
}

func tickCount64() uint64 {
	r, _, _ := procGetTickCount64.Call()
	return uint64(r)
}

func gdiFlush() { procGdiFlush.Call() }

func dwmSet(hwnd uintptr, attr uint32, val uint32) bool {
	if procDwmSetWindowAttribute.Find() != nil {
		return false
	}
	v := val
	r, _, _ := procDwmSetWindowAttribute.Call(hwnd, uintptr(attr), uintptr(unsafe.Pointer(&v)), 4)
	return r == 0
}

// ptrFrom turns an OS-owned address (lParam, DIB bits) into a typed pointer.
func ptrFrom[T any](l uintptr) *T {
	return *(**T)(unsafe.Pointer(&l))
}
