//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"runtime"
	"unsafe"
)

//go:embed assets/bg.jpg
var bgJPEG []byte

type rgbc struct{ R, G, B uint8 }

func (c rgbc) colorref() uintptr { return uintptr(c.R) | uintptr(c.G)<<8 | uintptr(c.B)<<16 }

var (
	white = rgbc{255, 255, 255}
	black = rgbc{0, 0, 0}
)

// canvas is a 32-bpp top-down DIB section: Go writes pixels directly,
// GDI draws text into the same memory.
type canvas struct {
	w, h          int
	dc, bmp, prev uintptr
	pix           []uint32
}

func newCanvas(w, h int) *canvas {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	c := &canvas{w: w, h: h}
	c.dc, _, _ = procCreateCompatibleDC.Call(0)
	bi := bitmapInfo{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	bi.Size = 40
	var bits uintptr
	c.bmp, _, _ = procCreateDIBSection.Call(c.dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	c.prev, _, _ = procSelectObject.Call(c.dc, c.bmp)
	c.pix = unsafe.Slice(ptrFrom[uint32](bits), w*h)
	procSetBkMode.Call(c.dc, TRANSPARENT)
	return c
}

func (c *canvas) free() {
	if c == nil {
		return
	}
	procSelectObject.Call(c.dc, c.prev)
	procDeleteObject.Call(c.bmp)
	procDeleteDC.Call(c.dc)
	c.pix = nil
}

func (c *canvas) blend(i int, col rgbc, a float64) {
	ai := uint32(a*256 + 0.5)
	if ai == 0 {
		return
	}
	if ai >= 256 {
		c.pix[i] = uint32(col.R)<<16 | uint32(col.G)<<8 | uint32(col.B)
		return
	}
	p := c.pix[i]
	ia := 256 - ai
	r := ((p>>16)&255*ia + uint32(col.R)*ai) >> 8
	g := ((p>>8)&255*ia + uint32(col.G)*ai) >> 8
	b := ((p&255)*ia + uint32(col.B)*ai) >> 8
	c.pix[i] = r<<16 | g<<8 | b
}

func (c *canvas) fill(col rgbc) {
	gdiFlush()
	v := uint32(col.R)<<16 | uint32(col.G)<<8 | uint32(col.B)
	for i := range c.pix {
		c.pix[i] = v
	}
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampf(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// sdRRect: signed distance from (px,py) to a rounded rectangle.
func sdRRect(px, py, cx, cy, hx, hy, r float64) float64 {
	dx := math.Abs(px-cx) - (hx - r)
	dy := math.Abs(py-cy) - (hy - r)
	ox, oy := math.Max(dx, 0), math.Max(dy, 0)
	return math.Sqrt(ox*ox+oy*oy) + math.Min(math.Max(dx, dy), 0) - r
}

// fillRRect draws an anti-aliased rounded rectangle; stroke>0 draws only a border.
func (c *canvas) rrect(r rect, rad float64, col rgbc, alpha, stroke float64) {
	if alpha <= 0 {
		return
	}
	gdiFlush()
	x, y := float64(r.Left), float64(r.Top)
	w, h := float64(r.Right-r.Left), float64(r.Bottom-r.Top)
	rad = math.Min(rad, math.Min(w, h)/2)
	cx, cy, hx, hy := x+w/2, y+h/2, w/2, h/2
	x0, x1 := clampi(int(r.Left), 0, c.w), clampi(int(r.Right), 0, c.w)
	y0, y1 := clampi(int(r.Top), 0, c.h), clampi(int(r.Bottom), 0, c.h)
	inner := rad + 1.5
	for py := y0; py < y1; py++ {
		fy := float64(py) + 0.5
		for px := x0; px < x1; px++ {
			fx := float64(px) + 0.5
			var cov float64
			// fast path: far inside the straight part
			if stroke == 0 && fx > x+inner && fx < x+w-inner || stroke == 0 && fy > y+inner && fy < y+h-inner {
				cov = 1
			} else {
				sd := sdRRect(fx, fy, cx, cy, hx, hy, rad)
				cov = clampf(0.5 - sd)
				if stroke > 0 {
					cov -= clampf(0.5 - (sd + stroke))
				}
			}
			if cov > 0 {
				c.blend(py*c.w+px, col, cov*alpha)
			}
		}
	}
}

func (c *canvas) text(s string, font uintptr, col rgbc, r rect, flags uint32) {
	procSelectObject.Call(c.dc, font)
	procSetTextColor.Call(c.dc, col.colorref())
	p := wstr(s)
	procDrawTextW.Call(c.dc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(flags|DT_NOPREFIX))
	runtime.KeepAlive(p)
}

// textShadow paints a soft dark shadow under text (drawn separately afterwards).
func (c *canvas) textShadow(scratch *canvas, s string, font uintptr, r rect, flags uint32, strength float64, blur, dy int) {
	pad := blur*3 + 2
	x0, x1 := clampi(int(r.Left)-pad, 0, c.w), clampi(int(r.Right)+pad, 0, c.w)
	y0, y1 := clampi(int(r.Top)-pad+dy, 0, c.h), clampi(int(r.Bottom)+pad+dy, 0, c.h)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	gdiFlush()
	for y := y0; y < y1; y++ {
		row := scratch.pix[y*scratch.w+x0 : y*scratch.w+x1]
		for i := range row {
			row[i] = 0
		}
	}
	sr := r
	sr.Top += int32(dy)
	sr.Bottom += int32(dy)
	scratch.text(s, font, white, sr, flags)
	gdiFlush()

	mw, mh := x1-x0, y1-y0
	m := make([]float32, mw*mh)
	for y := 0; y < mh; y++ {
		for x := 0; x < mw; x++ {
			m[y*mw+x] = float32((scratch.pix[(y+y0)*scratch.w+x+x0]>>8)&255) / 255
		}
	}
	for pass := 0; pass < 2; pass++ {
		boxBlur(m, mw, mh, blur)
	}
	for y := 0; y < mh; y++ {
		for x := 0; x < mw; x++ {
			if a := float64(m[y*mw+x]) * strength; a > 0.004 {
				c.blend((y+y0)*c.w+x+x0, black, math.Min(a, 1))
			}
		}
	}
}

func boxBlur(m []float32, w, h, r int) {
	if r < 1 {
		return
	}
	tmp := make([]float32, len(m))
	norm := 1 / float32(2*r+1)
	for y := 0; y < h; y++ {
		var acc float32
		for x := -r; x <= r; x++ {
			acc += m[y*w+clampi(x, 0, w-1)]
		}
		for x := 0; x < w; x++ {
			tmp[y*w+x] = acc * norm
			acc += m[y*w+clampi(x+r+1, 0, w-1)] - m[y*w+clampi(x-r, 0, w-1)]
		}
	}
	for x := 0; x < w; x++ {
		var acc float32
		for y := -r; y <= r; y++ {
			acc += tmp[clampi(y, 0, h-1)*w+x]
		}
		for y := 0; y < h; y++ {
			m[y*w+x] = acc * norm
			acc += tmp[clampi(y+r+1, 0, h-1)*w+x] - tmp[clampi(y-r, 0, h-1)*w+x]
		}
	}
}

// ---------- background image ----------

type rgbImage struct {
	w, h int
	px   []uint8 // RGB
}

func decodeBackground() *rgbImage {
	img, err := jpeg.Decode(bytes.NewReader(bgJPEG))
	if err != nil {
		return nil
	}
	b := img.Bounds()
	out := &rgbImage{w: b.Dx(), h: b.Dy(), px: make([]uint8, b.Dx()*b.Dy()*3)}
	ycc, ok := img.(*image.YCbCr)
	for y := 0; y < out.h; y++ {
		for x := 0; x < out.w; x++ {
			var r, g, bl uint8
			if ok {
				yi := ycc.YOffset(x+b.Min.X, y+b.Min.Y)
				ci := ycc.COffset(x+b.Min.X, y+b.Min.Y)
				r, g, bl = color.YCbCrToRGB(ycc.Y[yi], ycc.Cb[ci], ycc.Cr[ci])
			} else {
				cr, cg, cb, _ := img.At(x+b.Min.X, y+b.Min.Y).RGBA()
				r, g, bl = uint8(cr>>8), uint8(cg>>8), uint8(cb>>8)
			}
			i := (y*out.w + x) * 3
			out.px[i], out.px[i+1], out.px[i+2] = r, g, bl
		}
	}
	return out
}

type span struct {
	i0 int
	w  []float32
}

func areaWeights(start, step float64, n, srcN int) []span {
	out := make([]span, n)
	for o := 0; o < n; o++ {
		a := start + float64(o)*step
		b := a + step
		i0 := clampi(int(math.Floor(a)), 0, srcN-1)
		i1 := clampi(int(math.Ceil(b)), i0+1, srcN)
		ws := make([]float32, 0, i1-i0)
		var sum float32
		for i := i0; i < i1; i++ {
			ov := math.Min(b, float64(i+1)) - math.Max(a, float64(i))
			if ov < 0 {
				ov = 0
			}
			ws = append(ws, float32(ov))
			sum += float32(ov)
		}
		if sum == 0 {
			ws[0], sum = 1, 1
		}
		for k := range ws {
			ws[k] /= sum
		}
		out[o] = span{i0, ws}
	}
	return out
}

// coverScaled returns the image scaled to cover dw×dh (centered horizontally,
// anchored to the top so the moon stays in place), as 0x00RRGGBB pixels.
func (src *rgbImage) coverScaled(dw, dh int) []uint32 {
	scale := math.Max(float64(dw)/float64(src.w), float64(dh)/float64(src.h))
	rw, rh := float64(dw)/scale, float64(dh)/scale
	rx := (float64(src.w) - rw) / 2
	ry := 0.0
	xs := areaWeights(rx, rw/float64(dw), dw, src.w)
	ys := areaWeights(ry, rh/float64(dh), dh, src.h)

	// horizontal pass for the rows we need
	rowLo, rowHi := src.h, 0
	for _, s := range ys {
		if s.i0 < rowLo {
			rowLo = s.i0
		}
		if e := s.i0 + len(s.w); e > rowHi {
			rowHi = e
		}
	}
	tmp := make([]float32, (rowHi-rowLo)*dw*3)
	for y := rowLo; y < rowHi; y++ {
		row := src.px[y*src.w*3 : (y+1)*src.w*3]
		t := tmp[(y-rowLo)*dw*3:]
		for x, s := range xs {
			var r, g, b float32
			for k, wgt := range s.w {
				i := (s.i0 + k) * 3
				r += float32(row[i]) * wgt
				g += float32(row[i+1]) * wgt
				b += float32(row[i+2]) * wgt
			}
			t[x*3], t[x*3+1], t[x*3+2] = r, g, b
		}
	}
	out := make([]uint32, dw*dh)
	for y, s := range ys {
		for x := 0; x < dw; x++ {
			var r, g, b float32
			for k, wgt := range s.w {
				i := ((s.i0+k-rowLo)*dw + x) * 3
				r += tmp[i] * wgt
				g += tmp[i+1] * wgt
				b += tmp[i+2] * wgt
			}
			out[y*dw+x] = uint32(clampi(int(r+0.5), 0, 255))<<16 | uint32(clampi(int(g+0.5), 0, 255))<<8 | uint32(clampi(int(b+0.5), 0, 255))
		}
	}
	return out
}

// fillCircle draws an anti-aliased disc.
func (c *canvas) fillCircle(cx, cy, r float64, col rgbc, alpha float64) {
	gdiFlush()
	x0, x1 := clampi(int(cx-r-1), 0, c.w), clampi(int(cx+r+2), 0, c.w)
	y0, y1 := clampi(int(cy-r-1), 0, c.h), clampi(int(cy+r+2), 0, c.h)
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			d := math.Hypot(float64(px)+0.5-cx, float64(py)+0.5-cy) - r
			if cov := clampf(0.5 - d); cov > 0 {
				c.blend(py*c.w+px, col, cov*alpha)
			}
		}
	}
}

// fillTri draws an anti-aliased triangle (4×4 supersampling).
func (c *canvas) fillTri(ax, ay, bx, by, qx, qy float64, col rgbc, alpha float64) {
	gdiFlush()
	x0 := clampi(int(math.Floor(math.Min(ax, math.Min(bx, qx)))), 0, c.w)
	x1 := clampi(int(math.Ceil(math.Max(ax, math.Max(bx, qx)))), 0, c.w)
	y0 := clampi(int(math.Floor(math.Min(ay, math.Min(by, qy)))), 0, c.h)
	y1 := clampi(int(math.Ceil(math.Max(ay, math.Max(by, qy)))), 0, c.h)
	edge := func(x1, y1, x2, y2, px, py float64) float64 { return (x2-x1)*(py-y1) - (y2-y1)*(px-x1) }
	area := edge(ax, ay, bx, by, qx, qy)
	if area == 0 {
		return
	}
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			n := 0
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 4; sx++ {
					fx, fy := float64(px)+(float64(sx)+0.5)/4, float64(py)+(float64(sy)+0.5)/4
					w0, w1, w2 := edge(bx, by, qx, qy, fx, fy), edge(qx, qy, ax, ay, fx, fy), edge(ax, ay, bx, by, fx, fy)
					if area < 0 {
						w0, w1, w2 = -w0, -w1, -w2
					}
					if w0 >= 0 && w1 >= 0 && w2 >= 0 {
						n++
					}
				}
			}
			if n > 0 {
				c.blend(py*c.w+px, col, float64(n)/16*alpha)
			}
		}
	}
}

// pictureIcon: a small framed landscape (mountains + sun), centred in r.
func (c *canvas) pictureIcon(r rect, s float64, col rgbc) {
	cx, cy := float64(r.Left+r.Right)/2, float64(r.Top+r.Bottom)/2
	w, h := 16*s, 12.5*s
	l, t := math.Round(cx-w/2), math.Round(cy-h/2)
	frame := rect{int32(l), int32(t), int32(l + w), int32(t + h)}
	c.rrect(frame, 2.5*s, col, 1, 1.35*s)
	b := t + h - 2.4*s
	c.fillTri(l+2.4*s, b, l+6.6*s, t+4.6*s, l+10.8*s, b, col, 1)
	c.fillTri(l+8.2*s, b, l+10.9*s, t+6.6*s, l+13.6*s, b, col, 1)
	c.fillCircle(l+11.4*s, t+4.0*s, 1.35*s, col, 1)
}
