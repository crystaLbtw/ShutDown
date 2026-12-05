//go:build windows

package main

import (
	"fmt"
	"time"
	"unsafe"
)

// Logical window size (96-DPI units).
const (
	clientW = 400
	clientH = 540
)

// Widget IDs.
const (
	wNone = iota
	wLangRO
	wLangRU
	wLangEN
	wTheme
	wBg
	wActShutdown
	wActRestart
	wModeAfter
	wModeAt
	wS1Minus
	wS1Val
	wS1Plus
	wS2Minus
	wS2Val
	wS2Plus
	wQuick0
	wQuick1
	wQuick2
	wQuick3
	wStart
	wCancel
)

// Fixed layout in 96-DPI units: x, y, w, h.
var layout = map[int][4]int{
	wLangRO: {216, 14, 32, 26},
	wLangRU: {248, 14, 32, 26},
	wLangEN: {280, 14, 32, 26},
	wTheme:  {322, 13, 28, 28},
	wBg:     {354, 13, 28, 28},

	wActShutdown: {30, 246, 170, 32},
	wActRestart:  {200, 246, 170, 32},
	wModeAfter:   {30, 286, 170, 32},
	wModeAt:      {200, 286, 170, 32},

	wS1Minus: {30, 328, 32, 36},
	wS1Val:   {62, 328, 48, 36},
	wS1Plus:  {110, 328, 32, 36},
	wS2Minus: {200, 328, 32, 36},
	wS2Val:   {232, 328, 48, 36},
	wS2Plus:  {280, 328, 32, 36},

	wQuick0: {30, 392, 79, 30},
	wQuick1: {117, 392, 79, 30},
	wQuick2: {204, 392, 79, 30},
	wQuick3: {291, 392, 79, 30},

	wStart:  {30, 432, 166, 38},
	wCancel: {204, 432, 166, 38},
}

var widgetOrder = []int{
	wLangRO, wLangRU, wLangEN, wTheme, wBg,
	wActShutdown, wActRestart, wModeAfter, wModeAt,
	wS1Minus, wS1Val, wS1Plus, wS2Minus, wS2Val, wS2Plus,
	wQuick0, wQuick1, wQuick2, wQuick3, wStart, wCancel,
}

// Static areas (96-DPI units).
var (
	rTitleIcon = [4]int{16, 13, 26, 28}
	rTitleText = [4]int{44, 13, 160, 28}
	rCountdown = [4]int{0, 100, 400, 70}
	rStatus    = [4]int{12, 186, 376, 26}
	rCard      = [4]int{14, 232, 372, 274}
	rUnit1     = [4]int{148, 328, 48, 36}
	rUnit2     = [4]int{318, 328, 52, 36}
	rQuickLbl  = [4]int{30, 372, 340, 18}
	rHint      = [4]int{30, 476, 340, 20}
	rCredit    = [4]int{14, 514, 372, 18}
)

type palette struct {
	solidBg               rgbc
	text, subtext         rgbc
	card                  rgbc
	cardA                 float64
	cardBorder            rgbc
	cardBorderA           float64
	ctl                   rgbc
	ctlA, ctlHoverA       float64
	ctlPressA             float64
	border                rgbc
	borderA               float64
	input                 rgbc
	inputA                float64
	accent, accentHover   rgbc
	accentPress, onAccent rgbc
}

var darkPal = palette{
	solidBg: rgbc{17, 17, 20}, text: rgbc{240, 240, 244}, subtext: rgbc{160, 160, 170},
	card: rgbc{12, 12, 16}, cardA: 0.68, cardBorder: white, cardBorderA: 0.09,
	ctl: white, ctlA: 0.07, ctlHoverA: 0.13, ctlPressA: 0.04,
	border: white, borderA: 0.10, input: black, inputA: 0.35,
	accent: rgbc{206, 36, 40}, accentHover: rgbc{226, 54, 54}, accentPress: rgbc{170, 26, 30}, onAccent: white,
}

var lightPal = palette{
	solidBg: rgbc{240, 240, 244}, text: rgbc{26, 26, 30}, subtext: rgbc{92, 92, 102},
	card: white, cardA: 0.86, cardBorder: black, cardBorderA: 0.08,
	ctl: black, ctlA: 0.05, ctlHoverA: 0.09, ctlPressA: 0.14,
	border: black, borderA: 0.12, input: white, inputA: 0.95,
	accent: rgbc{200, 30, 38}, accentHover: rgbc{218, 46, 50}, accentPress: rgbc{166, 22, 30}, onAccent: white,
}

func (a *app) pal() *palette {
	if a.set.Dark {
		return &darkPal
	}
	return &lightPal
}

func (a *app) sc(v int) int { return (v*a.dpi + 48) / 96 }

func (a *app) rc(v [4]int) rect {
	return rect{int32(a.sc(v[0])), int32(a.sc(v[1])), int32(a.sc(v[0] + v[2])), int32(a.sc(v[1] + v[3]))}
}

func (a *app) widgetRect(id int) rect { return a.rc(layout[id]) }

func (a *app) hitTest(x, y int) int {
	for _, id := range widgetOrder {
		if a.widgetRect(id).contains(x, y) {
			return id
		}
	}
	return wNone
}

func clickable(id int) bool { return id != wNone && id != wS1Val && id != wS2Val }

func isStepBtn(id int) bool {
	return id == wS1Minus || id == wS1Plus || id == wS2Minus || id == wS2Plus
}

// ---------- fonts ----------

type fonts struct {
	title, icon, iconSm, normal, semibold, small, status, big, value, lang uintptr
}

func (a *app) makeFonts() {
	old := a.f
	a.f = fonts{
		title:    createFont(11.5, FW_SEMIBOLD, "Segoe UI", a.dpi),
		icon:     createFont(11, FW_NORMAL, "Segoe MDL2 Assets", a.dpi),
		iconSm:   createFont(9, FW_NORMAL, "Segoe MDL2 Assets", a.dpi),
		normal:   createFont(9.5, FW_NORMAL, "Segoe UI", a.dpi),
		semibold: createFont(9.5, FW_SEMIBOLD, "Segoe UI", a.dpi),
		small:    createFont(8, FW_NORMAL, "Segoe UI", a.dpi),
		status:   createFont(10.5, FW_SEMIBOLD, "Segoe UI", a.dpi),
		big:      createFont(36, FW_NORMAL, "Segoe UI Semilight", a.dpi),
		value:    createFont(12.5, FW_SEMIBOLD, "Segoe UI", a.dpi),
		lang:     createFont(8.5, FW_SEMIBOLD, "Segoe UI", a.dpi),
	}
	for _, f := range []uintptr{old.title, old.icon, old.iconSm, old.normal, old.semibold, old.small, old.status, old.big, old.value, old.lang} {
		if f != 0 {
			procDeleteObject.Call(f)
		}
	}
}

// ---------- drawing ----------

const (
	center = DT_CENTER | DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
	left   = DT_LEFT | DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
	right  = DT_RIGHT | DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
)

func (a *app) ensureSurfaces() {
	w, h := clientSize(a.hwnd)
	if a.cv == nil || a.cv.w != w || a.cv.h != h {
		a.cv.free()
		a.scratch.free()
		a.cv = newCanvas(w, h)
		a.scratch = newCanvas(w, h)
		a.bgPix = nil
	}
	if a.set.Bg && a.bgSrc != nil && len(a.bgPix) != w*h {
		a.bgPix = a.bgSrc.coverScaled(w, h)
	}
}

// heroColors: text drawn straight on the background (header, countdown, status).
func (a *app) heroText() (rgbc, rgbc, bool) {
	if a.set.Bg && a.bgPix != nil {
		return white, rgbc{205, 205, 212}, true
	}
	p := a.pal()
	return p.text, p.subtext, false
}

func (a *app) render() {
	c := a.cv
	p := a.pal()
	t := langs[a.set.Lang]
	if a.set.Bg && a.bgPix != nil {
		gdiFlush()
		copy(c.pix, a.bgPix)
	} else {
		c.fill(p.solidBg)
	}
	heroCol, heroSub, onImage := a.heroText()

	// header
	ir, tr := a.rc(rTitleIcon), a.rc(rTitleText)
	if onImage {
		c.textShadow(a.scratch, "ShutDown", a.f.title, tr, left, 0.8, a.sc(3), a.sc(1))
	}
	c.text("\uE7E8", a.f.icon, p.accentHover, ir, center)
	c.text("ShutDown", a.f.title, heroCol, tr, left)

	langRect := rect{a.widgetRect(wLangRO).Left, a.widgetRect(wLangRO).Top, a.widgetRect(wLangEN).Right, a.widgetRect(wLangEN).Bottom}
	a.drawSegBase(langRect, onImage, float64(a.sc(7)))
	for i, id := range []int{wLangRO, wLangRU, wLangEN} {
		a.drawSegItem(id, []string{"RO", "RU", "EN"}[i], a.set.Lang == langOrder[i], onImage, a.f.lang)
	}
	themeIcon := "\uE708" // moon
	if !a.set.Dark {
		themeIcon = "\uE706" // sun
	}
	a.drawIconBtn(wTheme, themeIcon, true, onImage)
	a.drawIconBtn(wBg, "", a.set.Bg, onImage)

	// hero: countdown + status
	countdown, status, hint := a.displayTexts()
	cr, sr := a.rc(rCountdown), a.rc(rStatus)
	cdCol := heroSub
	if a.state != nil {
		cdCol = heroCol
		if !onImage {
			cdCol = p.accent
		}
	}
	if onImage {
		c.textShadow(a.scratch, countdown, a.f.big, cr, center, 1.4, a.sc(5), a.sc(2))
		c.textShadow(a.scratch, status, a.f.status, sr, center, 1.1, a.sc(3), a.sc(1))
	}
	c.text(countdown, a.f.big, cdCol, cr, center)
	c.text(status, a.f.status, heroCol, sr, center)

	// card
	card := a.rc(rCard)
	rad := float64(a.sc(14))
	c.rrect(card, rad, p.card, p.cardA, 0)
	c.rrect(card, rad, p.cardBorder, p.cardBorderA, 1)

	// action + mode
	a.drawSegBase(rect{a.widgetRect(wActShutdown).Left, a.widgetRect(wActShutdown).Top, a.widgetRect(wActRestart).Right, a.widgetRect(wActRestart).Bottom}, false, float64(a.sc(8)))
	a.drawSegItem(wActShutdown, t.Shutdown, a.action == "s", false, a.f.semibold)
	a.drawSegItem(wActRestart, t.Restart, a.action == "r", false, a.f.semibold)
	a.drawSegBase(rect{a.widgetRect(wModeAfter).Left, a.widgetRect(wModeAfter).Top, a.widgetRect(wModeAt).Right, a.widgetRect(wModeAt).Bottom}, false, float64(a.sc(8)))
	a.drawSegItem(wModeAfter, t.After, !a.modeAt, false, a.f.semibold)
	a.drawSegItem(wModeAt, t.At, a.modeAt, false, a.f.semibold)

	// steppers
	v1, v2 := fmt.Sprintf("%d", a.afterH), fmt.Sprintf("%02d", a.afterM)
	u1, u2 := t.UnitH, t.UnitM
	if a.modeAt {
		v1, v2 = fmt.Sprintf("%02d", a.atH), fmt.Sprintf("%02d", a.atM)
		u1, u2 = t.UnitHAt, t.UnitMAt
	}
	a.drawStepper(wS1Minus, wS1Val, wS1Plus, v1)
	a.drawStepper(wS2Minus, wS2Val, wS2Plus, v2)
	c.text(u1, a.f.normal, p.subtext, a.rc(rUnit1), left)
	c.text(u2, a.f.normal, p.subtext, a.rc(rUnit2), left)

	// quick
	c.text(t.Quick, a.f.small, p.subtext, a.rc(rQuickLbl), left)
	for i := 0; i < 4; i++ {
		a.drawButton(wQuick0+i, t.QuickBtns[i], false, a.f.normal)
	}
	a.drawButton(wStart, t.Start, true, a.f.semibold)
	a.drawButton(wCancel, t.Cancel, false, a.f.semibold)

	c.text(hint, a.f.small, p.subtext, a.rc(rHint), center)

	creditCol := heroSub
	if onImage {
		c.textShadow(a.scratch, appVer+"  ·  Powered by crystaL", a.f.small, a.rc(rCredit), right, 0.9, a.sc(2), a.sc(1))
	}
	c.text(appVer+"  ·  Powered by crystaL", a.f.small, creditCol, a.rc(rCredit), right)
}

func (a *app) state3(id int) (hover, pressed bool) {
	hover = a.hover == id && (a.pressed == wNone || a.pressed == id)
	pressed = a.pressed == id && a.hover == id
	return
}

// drawSegBase: the track behind a segmented control.
func (a *app) drawSegBase(r rect, onImage bool, rad float64) {
	p := a.pal()
	if onImage {
		a.cv.rrect(r, rad, black, 0.40, 0)
		a.cv.rrect(r, rad, white, 0.12, 1)
		return
	}
	a.cv.rrect(r, rad, p.ctl, p.ctlA, 0)
	a.cv.rrect(r, rad, p.border, p.borderA*0.8, 1)
}

func (a *app) drawSegItem(id int, label string, selected, onImage bool, font uintptr) {
	p := a.pal()
	r := a.widgetRect(id)
	in := int32(a.sc(3))
	ir := rect{r.Left + in, r.Top + in, r.Right - in, r.Bottom - in}
	rad := float64(a.sc(6))
	hover, pressed := a.state3(id)
	col := p.text
	if onImage {
		col = rgbc{225, 225, 230}
	}
	switch {
	case selected:
		fill := p.accent
		if pressed {
			fill = p.accentPress
		} else if hover {
			fill = p.accentHover
		}
		a.cv.rrect(ir, rad, fill, 1, 0)
		col = p.onAccent
	case pressed:
		if onImage {
			a.cv.rrect(ir, rad, white, 0.06, 0)
		} else {
			a.cv.rrect(ir, rad, p.ctl, p.ctlPressA, 0)
		}
	case hover:
		if onImage {
			a.cv.rrect(ir, rad, white, 0.14, 0)
		} else {
			a.cv.rrect(ir, rad, p.ctl, p.ctlHoverA, 0)
		}
	}
	a.cv.text(label, font, col, r, center)
}

func (a *app) drawIconBtn(id int, glyph string, active, onImage bool) {
	p := a.pal()
	r := a.widgetRect(id)
	rad := float64(a.sc(7))
	hover, pressed := a.state3(id)
	col, dim := p.text, p.subtext
	fillC, base, hov, prs := p.ctl, p.ctlA, p.ctlHoverA, p.ctlPressA
	if onImage {
		col, dim = white, rgbc{150, 150, 158}
		fillC, base, hov, prs = black, 0.40, 0.58, 0.30
	}
	alpha := base
	if pressed {
		alpha = prs
	} else if hover {
		alpha = hov
	}
	a.cv.rrect(r, rad, fillC, alpha, 0)
	if onImage {
		a.cv.rrect(r, rad, white, 0.12, 1)
	} else {
		a.cv.rrect(r, rad, p.border, p.borderA*0.8, 1)
	}
	if !active {
		col = dim
	}
	if glyph == "" {
		a.cv.pictureIcon(r, float64(a.dpi)/96, col)
		return
	}
	a.cv.text(glyph, a.f.icon, col, r, center)
}

func (a *app) drawButton(id int, label string, primary bool, font uintptr) {
	p := a.pal()
	r := a.widgetRect(id)
	rad := float64(a.sc(8))
	hover, pressed := a.state3(id)
	if primary {
		fill := p.accent
		if pressed {
			fill = p.accentPress
		} else if hover {
			fill = p.accentHover
		}
		a.cv.rrect(r, rad, fill, 1, 0)
		a.cv.text(label, font, p.onAccent, r, center)
		return
	}
	alpha := p.ctlA
	if pressed {
		alpha = p.ctlPressA
	} else if hover {
		alpha = p.ctlHoverA
	}
	a.cv.rrect(r, rad, p.ctl, alpha, 0)
	a.cv.rrect(r, rad, p.border, p.borderA, 1)
	a.cv.text(label, font, p.text, r, center)
}

func (a *app) drawStepper(minusID, valID, plusID int, value string) {
	p := a.pal()
	whole := rect{a.widgetRect(minusID).Left, a.widgetRect(minusID).Top, a.widgetRect(plusID).Right, a.widgetRect(plusID).Bottom}
	rad := float64(a.sc(8))
	a.cv.rrect(whole, rad, p.input, p.inputA, 0)
	a.cv.rrect(whole, rad, p.border, p.borderA, 1)
	in := int32(a.sc(4))
	for _, b := range []struct {
		id    int
		glyph string
	}{{minusID, "\uE738"}, {plusID, "\uE710"}} {
		r := a.widgetRect(b.id)
		ir := rect{r.Left + in, r.Top + in, r.Right - in, r.Bottom - in}
		hover, pressed := a.state3(b.id)
		if pressed {
			a.cv.rrect(ir, float64(a.sc(6)), p.ctl, p.ctlPressA+0.06, 0)
		} else if hover {
			a.cv.rrect(ir, float64(a.sc(6)), p.ctl, p.ctlHoverA, 0)
		}
		a.cv.text(b.glyph, a.f.iconSm, p.text, r, center)
	}
	a.cv.text(value, a.f.value, p.text, a.widgetRect(valID), center)
}

// ---------- text content ----------

func (a *app) displayTexts() (countdown, status, hint string) {
	t := langs[a.set.Lang]
	now := time.Now()
	countdown, status = "0:00:00", t.NoneScheduled
	if s := a.state; s != nil {
		left := s.Target.Sub(now)
		f := t.WillShutdown
		if s.Action == "r" {
			f = t.WillRestart
		}
		status = fmt.Sprintf(f, a.whenText(s.Target, now))
		countdown = formatLeft(left)
		hint = t.HintPending
		if left <= 0 {
			hint = t.Now
		}
	}
	if a.flashText != "" && now.Before(a.flashUntil) {
		hint = a.flashText
	}
	return
}

func (a *app) whenText(tm, now time.Time) string {
	t := langs[a.set.Lang]
	y1, m1, d1 := now.Date()
	y2, m2, d2 := tm.Date()
	days := int(time.Date(y2, m2, d2, 12, 0, 0, 0, time.Local).Sub(time.Date(y1, m1, d1, 12, 0, 0, 0, time.Local)).Hours()+12) / 24
	hhmm := tm.Format("15:04")
	switch days {
	case 0:
		return fmt.Sprintf(t.Today, hhmm)
	case 1:
		return fmt.Sprintf(t.Tomorrow, hhmm)
	default:
		return fmt.Sprintf(t.OnDate, tm.Format("02.01"), hhmm)
	}
}

func formatLeft(d time.Duration) string {
	secs := int((d + time.Second - 1) / time.Second)
	if secs < 0 {
		secs = 0
	}
	return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs%3600/60, secs%60)
}

// ---------- paint & title bar ----------

func (a *app) paint() {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	a.ensureSurfaces()
	a.render()
	gdiFlush()
	procBitBlt.Call(hdc, 0, 0, uintptr(a.cv.w), uintptr(a.cv.h), a.cv.dc, 0, 0, SRCCOPY)
	procEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (a *app) invalidate() { procInvalidateRect.Call(a.hwnd, 0, 0) }

// applyTitleBar matches the window caption to the theme / background.
func (a *app) applyTitleBar() {
	dark := a.set.Dark || a.set.Bg
	v := uint32(0)
	if dark {
		v = 1
	}
	if !dwmSet(a.hwnd, 20, v) { // DWMWA_USE_IMMERSIVE_DARK_MODE
		dwmSet(a.hwnd, 19, v) // older Windows 10 builds
	}
	caption, text := uint32(0xFFFFFFFF), uint32(0xFFFFFFFF) // DWMWA_COLOR_DEFAULT
	if a.set.Bg && len(a.bgPix) > 0 && a.cv != nil {
		var r, g, b uint32
		n := uint32(a.cv.w)
		for x := 0; x < a.cv.w; x++ {
			p := a.bgPix[x]
			r += (p >> 16) & 255
			g += (p >> 8) & 255
			b += p & 255
		}
		caption = r/n | (g/n)<<8 | (b/n)<<16
		text = 0x00F0F0F0
	} else if a.set.Dark {
		caption = uint32(darkPal.solidBg.colorref())
		text = 0x00F0F0F0
	}
	dwmSet(a.hwnd, 35, caption) // DWMWA_CAPTION_COLOR (Windows 11)
	dwmSet(a.hwnd, 36, text)    // DWMWA_TEXT_COLOR
	procSetWindowPos.Call(a.hwnd, 0, 0, 0, 0, 0, SWP_NOMOVE|SWP_NOSIZE|SWP_NOZORDER|SWP_NOACTIVATE|SWP_FRAMECHANGED)
	if fg, _, _ := procGetForegroundWindow.Call(); fg == a.hwnd {
		procSendMessageW.Call(a.hwnd, WM_NCACTIVATE, 0, 0)
		procSendMessageW.Call(a.hwnd, WM_NCACTIVATE, 1, 0)
	}
}
