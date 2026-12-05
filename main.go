//go:build windows

// ShutDown — portable GUI for scheduling a PC shutdown/restart.
// Based on the console version by crystaL (github.com/crystaLbtw/ShutDown).
package main

import (
	"errors"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	appTitle  = "ShutDown"
	appVer    = "v2.1"
	className = "crystaL.ShutDown.Window"
	mutexName = "Local\\crystaL.ShutDown.SingleInstance"

	winStyle   = WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX
	winExStyle = 0

	timerTick   = 1
	timerRepeat = 2
)

var quickSecs = [4]int{30 * 60, 3600, 2 * 3600, 3 * 3600}

type app struct {
	hwnd, hinst uintptr
	dpi         int
	set         settings
	f           fonts

	cv, scratch *canvas
	bgSrc       *rgbImage
	bgPix       []uint32

	// form state
	action         string // "s" / "r"
	modeAt         bool
	afterH, afterM int
	atH, atM       int

	// interaction
	hover, pressed int
	tracking       bool
	repeatCount    int
	cursorArrow    uintptr
	cursorHand     uintptr

	state      *schedState
	flashText  string
	flashUntil time.Time
	lastSig    string
	lastTitle  string
}

var a = &app{action: "s", afterH: 1}

func init() {
	// The Win32 message loop must stay on one OS thread.
	runtime.LockOSThread()
}

func main() {
	// Single instance: bring the running window to front instead.
	mn := wstr(mutexName)
	_, _, lastErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(mn)))
	runtime.KeepAlive(mn)
	if errno, ok := lastErr.(syscall.Errno); ok && errno == ERROR_ALREADY_EXISTS {
		cn := wstr(className)
		h, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(cn)), 0)
		runtime.KeepAlive(cn)
		if h != 0 {
			procShowWindow.Call(h, SW_RESTORE)
			procSetForegroundWindow.Call(h)
		}
		return
	}

	a.set = loadSettings()
	a.bgSrc = decodeBackground()
	t := time.Now().Add(time.Hour)
	a.atH, a.atM = t.Hour(), t.Minute()-t.Minute()%5

	a.hinst, _, _ = procGetModuleHandleW.Call(0)
	a.cursorArrow, _, _ = procLoadCursorW.Call(0, IDC_ARROW)
	a.cursorHand, _, _ = procLoadCursorW.Call(0, IDC_HAND)
	bigX, _, _ := procGetSystemMetrics.Call(SM_CXICON)
	bigY, _, _ := procGetSystemMetrics.Call(SM_CYICON)
	smX, _, _ := procGetSystemMetrics.Call(SM_CXSMICON)
	smY, _, _ := procGetSystemMetrics.Call(SM_CYSMICON)
	iconBig, _, _ := procLoadImageW.Call(a.hinst, 1, IMAGE_ICON, bigX, bigY, 0)
	iconSm, _, _ := procLoadImageW.Call(a.hinst, 1, IMAGE_ICON, smX, smY, 0)

	cls := wstr(className)
	wc := wndClassEx{
		Style:     CS_DBLCLKS,
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  a.hinst,
		Icon:      iconBig,
		Cursor:    a.cursorArrow,
		ClassName: cls,
		IconSm:    iconSm,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if r, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		messageBox(0, "RegisterClassEx failed.", appTitle, MB_ICONERROR)
		return
	}
	runtime.KeepAlive(cls)

	cwUse := int(int32(-0x80000000)) // CW_USEDEFAULT
	a.hwnd = createWindow(winExStyle, className, appTitle, winStyle, cwUse, cwUse, 400, 400, 0, 0, a.hinst)
	if a.hwnd == 0 {
		messageBox(0, "CreateWindowEx failed.", appTitle, MB_ICONERROR)
		return
	}

	a.dpi = windowDPI(a.hwnd)
	a.makeFonts()
	a.sizeAndCenter()
	a.state = loadState()
	a.ensureSurfaces()
	a.applyTitleBar()
	a.refreshTitle()

	procSetTimer.Call(a.hwnd, timerTick, 250, 0)
	procShowWindow.Call(a.hwnd, SW_SHOW)
	procUpdateWindow.Call(a.hwnd)
	procSetForegroundWindow.Call(a.hwnd)

	var m msgT
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func (a *app) windowSize() (int, int) {
	r := rect{0, 0, int32(a.sc(clientW)), int32(a.sc(clientH))}
	adjustWindowRect(&r, winStyle, winExStyle, a.dpi)
	return int(r.Right - r.Left), int(r.Bottom - r.Top)
}

func (a *app) sizeAndCenter() {
	w, h := a.windowSize()
	mon, _, _ := procMonitorFromWindow.Call(a.hwnd, MONITOR_DEFAULTTONEAREST)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	x := int(mi.Work.Left) + (int(mi.Work.Right-mi.Work.Left)-w)/2
	y := int(mi.Work.Top) + (int(mi.Work.Bottom-mi.Work.Top)-h)/2
	if y < int(mi.Work.Top) {
		y = int(mi.Work.Top)
	}
	procSetWindowPos.Call(a.hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), SWP_NOZORDER|SWP_NOACTIVATE)
}

func (a *app) flash(s string) {
	a.flashText = s
	a.flashUntil = time.Now().Add(5 * time.Second)
}

func (a *app) refreshTitle() {
	title := appTitle
	if a.state != nil {
		title = formatLeft(time.Until(a.state.Target)) + " · " + appTitle
	}
	if title != a.lastTitle {
		a.lastTitle = title
		setText(a.hwnd, title)
	}
}

// tick repaints only when something visible changed.
func (a *app) tick() {
	cd, st, hint := a.displayTexts()
	if sig := cd + "|" + st + "|" + hint; sig != a.lastSig {
		a.lastSig = sig
		a.invalidate()
	}
	a.refreshTitle()
}

// ---------- form logic ----------

func (a *app) step(which, delta int) {
	if a.modeAt {
		total := a.atH*60 + a.atM
		if which == 1 {
			total += delta * 60
		} else {
			total += delta
		}
		total = ((total % 1440) + 1440) % 1440
		a.atH, a.atM = total/60, total%60
	} else {
		total := a.afterH*60 + a.afterM
		if which == 1 {
			total += delta * 60
		} else {
			total += delta
		}
		total = clampi(total, 0, 99*60+59)
		a.afterH, a.afterM = total/60, total%60
	}
	a.invalidate()
}

func (a *app) stepFor(id int) {
	d := 1
	if a.repeatCount > 25 && (id == wS2Minus || id == wS2Plus) {
		d = 5
	}
	switch id {
	case wS1Minus:
		a.step(1, -1)
	case wS1Plus:
		a.step(1, 1)
	case wS2Minus:
		a.step(2, -d)
	case wS2Plus:
		a.step(2, d)
	}
}

func (a *app) activate(id int) {
	switch id {
	case wLangRO, wLangRU, wLangEN:
		a.set.Lang = langOrder[id-wLangRO]
		saveSettings(a.set)
	case wTheme:
		a.set.Dark = !a.set.Dark
		saveSettings(a.set)
		a.applyTitleBar()
	case wBg:
		a.set.Bg = !a.set.Bg
		saveSettings(a.set)
		a.ensureSurfaces()
		a.applyTitleBar()
	case wActShutdown:
		a.action = "s"
	case wActRestart:
		a.action = "r"
	case wModeAfter:
		a.modeAt = false
	case wModeAt:
		a.modeAt = true
	case wQuick0, wQuick1, wQuick2, wQuick3:
		a.schedule(a.action, quickSecs[id-wQuick0])
	case wStart:
		a.onStart()
	case wCancel:
		a.onCancel()
	}
	a.lastSig = ""
	a.invalidate()
}

// ---------- shutdown.exe ----------

func runShutdown(args ...string) (int, error) {
	cmd := exec.Command(filepath.Join(systemDirectory(), "shutdown.exe"), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000 /*CREATE_NO_WINDOW*/}
	err := cmd.Run()
	if err == nil {
		return 0, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	return -1, err
}

func (a *app) describeCode(code int) string {
	msg := strings.TrimSpace(syscall.Errno(code).Error())
	return fmt.Sprintf("%s (%s %d)", msg, langs[a.set.Lang].Code, code)
}

func (a *app) schedule(action string, secs int) {
	t := langs[a.set.Lang]
	if secs < 1 {
		secs = 1
	}
	now := time.Now()
	// Replace any pending shutdown, otherwise Windows refuses (error 1190).
	runShutdown("/a")
	flag := "/s"
	if action == "r" {
		flag = "/r"
	}
	code, err := runShutdown(flag, "/t", strconv.Itoa(secs), "/c", t.Comment)
	if err != nil {
		messageBox(a.hwnd, t.CantRun+"\n"+err.Error(), appTitle, MB_ICONERROR)
		return
	}
	if code != 0 {
		messageBox(a.hwnd, t.Refused+"\n"+a.describeCode(code), appTitle, MB_ICONERROR)
		return
	}
	a.state = &schedState{Action: action, Target: now.Add(time.Duration(secs) * time.Second), Created: now}
	saveState(a.state)
	a.flashText = ""
	a.refreshTitle()
}

func (a *app) onStart() {
	now := time.Now()
	if a.modeAt {
		target := time.Date(now.Year(), now.Month(), now.Day(), a.atH, a.atM, 0, 0, time.Local)
		if !target.After(now) {
			target = target.AddDate(0, 0, 1)
		}
		a.schedule(a.action, int(math.Ceil(target.Sub(now).Seconds())))
		return
	}
	total := a.afterH*3600 + a.afterM*60
	if total <= 0 {
		messageBox(a.hwnd, langs[a.set.Lang].ZeroTime, appTitle, MB_ICONWARNING)
		return
	}
	a.schedule(a.action, total)
}

func (a *app) onCancel() {
	t := langs[a.set.Lang]
	code, err := runShutdown("/a")
	a.state = nil
	clearState()
	switch {
	case err != nil:
		messageBox(a.hwnd, t.CantRun+"\n"+err.Error(), appTitle, MB_ICONERROR)
	case code == 0:
		a.flash(t.Cancelled)
	case code == 1116: // ERROR_NO_SHUTDOWN_IN_PROGRESS
		a.flash(t.NothingToCancel)
	default:
		messageBox(a.hwnd, t.CantCancel+"\n"+a.describeCode(code), appTitle, MB_ICONERROR)
	}
	a.refreshTitle()
}

// ---------- window procedure ----------

func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_PAINT:
		a.paint()
		return 0

	case WM_ERASEBKGND:
		return 1

	case WM_TIMER:
		switch wParam {
		case timerTick:
			a.tick()
		case timerRepeat:
			if isStepBtn(a.pressed) && a.hover == a.pressed {
				a.repeatCount++
				a.stepFor(a.pressed)
			}
			procSetTimer.Call(hwnd, timerRepeat, 45, 0)
		}
		return 0

	case WM_MOUSEMOVE:
		x, y := xyFromLParam(lParam)
		if h := a.hitTest(x, y); h != a.hover {
			a.hover = h
			a.invalidate()
		}
		if !a.tracking {
			tme := trackMouseEvent{Flags: TME_LEAVE, Hwnd: hwnd}
			tme.Size = uint32(unsafe.Sizeof(tme))
			procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.tracking = true
		}
		return 0

	case WM_MOUSELEAVE:
		a.tracking = false
		if a.hover != wNone {
			a.hover = wNone
			a.invalidate()
		}
		return 0

	case WM_LBUTTONDOWN, WM_LBUTTONDBLCLK:
		x, y := xyFromLParam(lParam)
		h := a.hitTest(x, y)
		a.hover = h
		if clickable(h) {
			a.pressed = h
			procSetCapture.Call(hwnd)
			if isStepBtn(h) {
				a.repeatCount = 0
				a.stepFor(h)
				procSetTimer.Call(hwnd, timerRepeat, 380, 0)
			}
			a.invalidate()
		}
		return 0

	case WM_LBUTTONUP:
		x, y := xyFromLParam(lParam)
		h := a.hitTest(x, y)
		p := a.pressed
		a.pressed = wNone
		procKillTimer.Call(hwnd, timerRepeat)
		procReleaseCapture.Call()
		a.hover = h
		if p != wNone && p == h && !isStepBtn(p) {
			a.activate(p)
		}
		a.invalidate()
		return 0

	case WM_CAPTURECHANGED:
		if a.pressed != wNone {
			a.pressed = wNone
			procKillTimer.Call(hwnd, timerRepeat)
			a.invalidate()
		}
		return 0

	case WM_MOUSEWHEEL:
		pt := point{int32(int16(lParam & 0xffff)), int32(int16((lParam >> 16) & 0xffff))}
		procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		delta := 1
		if int16(hiword(wParam)) < 0 {
			delta = -1
		}
		switch a.hitTest(int(pt.X), int(pt.Y)) {
		case wS1Minus, wS1Val, wS1Plus:
			a.step(1, delta)
		case wS2Minus, wS2Val, wS2Plus:
			a.step(2, delta)
		}
		return 0

	case WM_SETCURSOR:
		if loword(lParam) == HTCLIENT {
			if clickable(a.hover) {
				procSetCursor.Call(a.cursorHand)
			} else {
				procSetCursor.Call(a.cursorArrow)
			}
			return 1
		}

	case WM_KEYDOWN:
		switch wParam {
		case VK_RETURN:
			a.onStart()
			a.lastSig = ""
			a.invalidate()
		case VK_ESCAPE:
			procDestroyWindow.Call(hwnd)
		}
		return 0

	case WM_DPICHANGED:
		a.dpi = loword(wParam)
		suggested := ptrFrom[rect](lParam)
		a.makeFonts()
		w, h := a.windowSize()
		procSetWindowPos.Call(hwnd, 0, uintptr(suggested.Left), uintptr(suggested.Top),
			uintptr(w), uintptr(h), SWP_NOZORDER|SWP_NOACTIVATE)
		a.ensureSurfaces()
		a.applyTitleBar()
		a.invalidate()
		return 0

	case WM_CLOSE:
		procDestroyWindow.Call(hwnd)
		return 0

	case WM_DESTROY:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
