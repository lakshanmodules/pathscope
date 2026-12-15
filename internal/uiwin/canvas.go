//go:build windows

package uiwin

import (
	"math"
	"syscall"
	"unsafe"

	uiapp "pathscope/internal/app"
)

// gdiCanvas draws the interface with GDI into a memory device context.
type gdiCanvas struct {
	dc      syscall.Handle
	scale   float64
	brushes map[uint32]syscall.Handle
	pens    map[penKey]syscall.Handle
	fonts   map[fontKey]syscall.Handle
}

type penKey struct {
	colour uint32
	width  int
}

type fontKey struct {
	size   int
	weight int
	mono   bool
}

func newCanvas(dc syscall.Handle, scale float64) *gdiCanvas {
	return &gdiCanvas{
		dc:      dc,
		scale:   scale,
		brushes: map[uint32]syscall.Handle{},
		pens:    map[penKey]syscall.Handle{},
		fonts:   map[fontKey]syscall.Handle{},
	}
}

func colourRef(c uiapp.Color) uint32 {
	return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
}

func (g *gdiCanvas) brush(c uiapp.Color) syscall.Handle {
	cr := colourRef(c)
	if h, ok := g.brushes[cr]; ok {
		return h
	}
	h, _, _ := pCreateSolidBrush.Call(uintptr(cr))
	g.brushes[cr] = syscall.Handle(h)
	return syscall.Handle(h)
}

func (g *gdiCanvas) pen(c uiapp.Color, width int) syscall.Handle {
	key := penKey{colourRef(c), width}
	if h, ok := g.pens[key]; ok {
		return h
	}
	h, _, _ := pCreatePen.Call(psSolid, uintptr(width), uintptr(colourRef(c)))
	g.pens[key] = syscall.Handle(h)
	return syscall.Handle(h)
}

func (g *gdiCanvas) px(v int) int { return int(math.Round(float64(v) * g.scale)) }

func (g *gdiCanvas) FillRect(r uiapp.Rect, c uiapp.Color) { g.fill(r, c) }

// fill is the shared implementation used by every shape.
func (g *gdiCanvas) fill(r uiapp.Rect, c uiapp.Color) {
	b := g.brush(c)
	old, _, _ := pSelectObject.Call(uintptr(g.dc), uintptr(b))
	oldPen, _, _ := pSelectObject.Call(uintptr(g.dc), nullPen)
	pRectangle.Call(uintptr(g.dc),
		uintptr(int32(g.px(r.X))), uintptr(int32(g.px(r.Y))),
		uintptr(int32(g.px(r.X+r.W))), uintptr(int32(g.px(r.Y+r.H))))
	pSelectObject.Call(uintptr(g.dc), old)
	pSelectObject.Call(uintptr(g.dc), oldPen)
}

func (g *gdiCanvas) FillRound(r uiapp.Rect, radius int, c uiapp.Color) {
	b := g.brush(c)
	old, _, _ := pSelectObject.Call(uintptr(g.dc), uintptr(b))
	oldPen, _, _ := pSelectObject.Call(uintptr(g.dc), nullPen)
	d := uintptr(g.px(radius) * 2)
	pRoundRect.Call(uintptr(g.dc),
		uintptr(int32(g.px(r.X))), uintptr(int32(g.px(r.Y))),
		uintptr(int32(g.px(r.X+r.W))), uintptr(int32(g.px(r.Y+r.H))), d, d)
	pSelectObject.Call(uintptr(g.dc), old)
	pSelectObject.Call(uintptr(g.dc), oldPen)
}

func (g *gdiCanvas) StrokeRound(r uiapp.Rect, radius, width int, c uiapp.Color) {
	old, _, _ := pSelectObject.Call(uintptr(g.dc), nullBrush)
	pen := g.pen(c, g.px(width))
	oldPen, _, _ := pSelectObject.Call(uintptr(g.dc), uintptr(pen))
	d := uintptr(g.px(radius) * 2)
	pRoundRect.Call(uintptr(g.dc),
		uintptr(int32(g.px(r.X))), uintptr(int32(g.px(r.Y))),
		uintptr(int32(g.px(r.X+r.W))), uintptr(int32(g.px(r.Y+r.H))), d, d)
	pSelectObject.Call(uintptr(g.dc), old)
	pSelectObject.Call(uintptr(g.dc), oldPen)
}

func (g *gdiCanvas) FillCircle(cx, cy, radius int, c uiapp.Color) {
	b := g.brush(c)
	old, _, _ := pSelectObject.Call(uintptr(g.dc), uintptr(b))
	oldPen, _, _ := pSelectObject.Call(uintptr(g.dc), nullPen)
	r := g.px(radius)
	pEllipse.Call(uintptr(g.dc),
		uintptr(int32(g.px(cx)-r)), uintptr(int32(g.px(cy)-r)),
		uintptr(int32(g.px(cx)+r)), uintptr(int32(g.px(cy)+r)))
	pSelectObject.Call(uintptr(g.dc), old)
	pSelectObject.Call(uintptr(g.dc), oldPen)
}

func (g *gdiCanvas) Line(x1, y1, x2, y2, width int, c uiapp.Color) {
	if width < 1 {
		width = 1
	}
	pen := g.pen(c, g.px(width))
	oldPen, _, _ := pSelectObject.Call(uintptr(g.dc), uintptr(pen))
	pMoveToEx.Call(uintptr(g.dc), uintptr(int32(g.px(x1))), uintptr(int32(g.px(y1))), 0)
	pLineTo.Call(uintptr(g.dc), uintptr(int32(g.px(x2))), uintptr(int32(g.px(y2))))
	pSelectObject.Call(uintptr(g.dc), oldPen)
}

func (g *gdiCanvas) font(t uiapp.Text) syscall.Handle {
	weight := t.Weight
	if weight == 0 {
		weight = 400
	}
	size := g.px(int(math.Round(t.Size)))
	if size < 8 {
		size = 8
	}
	key := fontKey{size, weight, t.Mono}
	if h, ok := g.fonts[key]; ok {
		return h
	}
	face := "Inter"
	if t.Mono {
		face = "Consolas"
	}
	facePtr, _ := syscall.UTF16PtrFromString(face)
	h, _, _ := pCreateFont.Call(
		uintptr(int32(-size)), 0, 0, 0,
		uintptr(weight),
		0, 0, 0,
		defaultCharset, 0, 0, cleartypeQuality, 0,
		uintptr(unsafe.Pointer(facePtr)))
	g.fonts[key] = syscall.Handle(h)
	return syscall.Handle(h)
}

func (g *gdiCanvas) Text(s string, r uiapp.Rect, t uiapp.Text) {
	if s == "" {
		return
	}
	ptr, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		return
	}
	f := g.font(t)
	old, _, _ := pSelectObject.Call(uintptr(g.dc), uintptr(f))
	pSetTextColor.Call(uintptr(g.dc), uintptr(colourRef(t.Color)))
	pSetBkMode.Call(uintptr(g.dc), transparent)

	rc := winRect{int32(g.px(r.X)), int32(g.px(r.Y)), int32(g.px(r.X + r.W)), int32(g.px(r.Y + r.H))}
	flags := uintptr(dtNoPrefix)
	if t.Wrap {
		flags |= dtWordBreak
	} else {
		flags |= dtSingleLine
		if t.VCenter {
			flags |= dtVCenter
		}
	}
	if t.Ellipsis {
		flags |= dtEndEllipsis
	}
	switch t.Align {
	case uiapp.AlignCenter:
		flags |= dtCenter
	case uiapp.AlignRight:
		flags |= dtRight
	}
	pDrawText.Call(uintptr(g.dc), uintptr(unsafe.Pointer(ptr)), ^uintptr(0),
		uintptr(unsafe.Pointer(&rc)), flags)
	pSelectObject.Call(uintptr(g.dc), old)
}

func (g *gdiCanvas) Measure(s string, t uiapp.Text) (int, int) {
	if s == "" {
		return 0, 0
	}
	u := syscall.StringToUTF16(s)
	if len(u) < 2 {
		return 0, 0
	}
	ptr := &u[0]
	f := g.font(t)
	old, _, _ := pSelectObject.Call(uintptr(g.dc), uintptr(f))
	var sz sizeT
	pGetTextExtent.Call(uintptr(g.dc), uintptr(unsafe.Pointer(ptr)), uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&sz)))
	pSelectObject.Call(uintptr(g.dc), old)
	return int(math.Round(float64(sz.cx) / g.scale)), int(math.Round(float64(sz.cy) / g.scale))
}

func (g *gdiCanvas) Clip(r uiapp.Rect) func() {
	saved, _, _ := pSaveDC.Call(uintptr(g.dc))
	pIntersectClipRect.Call(uintptr(g.dc),
		uintptr(int32(g.px(r.X))), uintptr(int32(g.px(r.Y))),
		uintptr(int32(g.px(r.X+r.W))), uintptr(int32(g.px(r.Y+r.H))))
	return func() { pRestoreDC.Call(uintptr(g.dc), saved) }
}

// close releases the cached GDI objects when the window goes away.
func (g *gdiCanvas) close() {
	for _, h := range g.brushes {
		pDeleteObject.Call(uintptr(h))
	}
	for _, h := range g.pens {
		pDeleteObject.Call(uintptr(h))
	}
	for _, h := range g.fonts {
		pDeleteObject.Call(uintptr(h))
	}
	g.brushes = map[uint32]syscall.Handle{}
	g.pens = map[penKey]syscall.Handle{}
	g.fonts = map[fontKey]syscall.Handle{}
}
