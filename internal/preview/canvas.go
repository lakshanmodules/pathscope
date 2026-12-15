// Package preview draws the interface into a PNG with the same layout code
// the Windows window uses. It exists so the layout can be checked without a
// Windows machine; it is not part of the shipped exe.
package preview

import (
	"embed"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"pathscope/internal/app"
)

//go:embed fonts/*.ttf
var fontFS embed.FS

var (
	loadOnce sync.Once
	uiFaces  map[int]*opentype.Font // weight -> font
	monoFont *opentype.Font
	loadErr  error
)

func loadFonts() error {
	loadOnce.Do(func() {
		uiFaces = map[int]*opentype.Font{}
		for weight, name := range map[int]string{
			400: "fonts/Inter-Regular.ttf",
			500: "fonts/Inter-Medium.ttf",
			600: "fonts/Inter-SemiBold.ttf",
		} {
			data, err := fontFS.ReadFile(name)
			if err != nil {
				loadErr = err
				return
			}
			f, err := opentype.Parse(data)
			if err != nil {
				loadErr = err
				return
			}
			uiFaces[weight] = f
		}
		if data, err := readSystemMono(); err == nil {
			if f, err := opentype.Parse(data); err == nil {
				monoFont = f
			}
		}
		if monoFont == nil {
			monoFont = uiFaces[400]
		}
	})
	return loadErr
}

// Canvas draws into an image at a fixed scale.
type Canvas struct {
	img   *image.RGBA
	scale float64
	clip  image.Rectangle
	faces map[faceKey]font.Face
}

type faceKey struct {
	weight int
	size   int
	mono   bool
}

// New returns a canvas of the given size in device independent pixels.
func New(w, h int, scale float64) (*Canvas, error) {
	if err := loadFonts(); err != nil {
		return nil, err
	}
	pw := int(math.Round(float64(w) * scale))
	ph := int(math.Round(float64(h) * scale))
	img := image.NewRGBA(image.Rect(0, 0, pw, ph))
	return &Canvas{
		img:   img,
		scale: scale,
		clip:  img.Bounds(),
		faces: map[faceKey]font.Face{},
	}, nil
}

// Image exposes the pixels for saving.
func (c *Canvas) Image() *image.RGBA { return c.img }

func (c *Canvas) px(v int) int { return int(math.Round(float64(v) * c.scale)) }

func (c *Canvas) rect(r app.Rect) image.Rectangle {
	return image.Rect(c.px(r.X), c.px(r.Y), c.px(r.X+r.W), c.px(r.Y+r.H))
}

func col(c app.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }

func (c *Canvas) FillRect(r app.Rect, cc app.Color) {
	c.fill(c.rect(r), col(cc))
}

func (c *Canvas) fill(r image.Rectangle, cc color.RGBA) {
	r = r.Intersect(c.clip)
	if r.Empty() {
		return
	}
	draw.Draw(c.img, r, &image.Uniform{cc}, image.Point{}, draw.Src)
}

// spanAt gives the horizontal span of a rounded box on one pixel row.
func spanAt(rr image.Rectangle, rad, y int) (int, int) {
	if y < rr.Min.Y || y >= rr.Max.Y {
		return 0, 0
	}
	if rad <= 0 {
		return rr.Min.X, rr.Max.X
	}
	dy := 0
	if y < rr.Min.Y+rad {
		dy = rr.Min.Y + rad - y
	} else if y >= rr.Max.Y-rad {
		dy = y - (rr.Max.Y - rad) + 1
	}
	inset := 0
	if dy > 0 && dy <= rad {
		inset = rad - int(math.Round(math.Sqrt(float64(rad*rad-dy*dy))))
	}
	return rr.Min.X + inset, rr.Max.X - inset
}

func (c *Canvas) FillRound(r app.Rect, radius int, cc app.Color) {
	rr := c.rect(r)
	rad := c.px(radius)
	if rr.Empty() {
		return
	}
	rows := rr.Intersect(c.clip)
	for y := rows.Min.Y; y < rows.Max.Y; y++ {
		x1, x2 := spanAt(rr, rad, y)
		c.fill(image.Rect(x1, y, x2, y+1), col(cc))
	}
}

func (c *Canvas) StrokeRound(r app.Rect, radius, width int, cc app.Color) {
	rr := c.rect(r)
	rad := c.px(radius)
	w := c.px(width)
	if w < 1 {
		w = 1
	}
	if rr.Empty() {
		return
	}
	inner := rr.Inset(w)
	innerRad := rad - w
	if innerRad < 0 {
		innerRad = 0
	}
	rows := rr.Intersect(c.clip)
	for y := rows.Min.Y; y < rows.Max.Y; y++ {
		o1, o2 := spanAt(rr, rad, y)
		i1, i2 := spanAt(inner, innerRad, y)
		if i1 >= i2 {
			c.fill(image.Rect(o1, y, o2, y+1), col(cc))
			continue
		}
		c.fill(image.Rect(o1, y, i1, y+1), col(cc))
		c.fill(image.Rect(i2, y, o2, y+1), col(cc))
	}
}

func (c *Canvas) FillCircle(cx, cy, radius int, cc app.Color) {
	ccx, ccy, rad := c.px(cx), c.px(cy), c.px(radius)
	for y := ccy - rad; y <= ccy+rad; y++ {
		dy := y - ccy
		span := rad*rad - dy*dy
		if span < 0 {
			continue
		}
		w := int(math.Sqrt(float64(span)))
		c.fill(image.Rect(ccx-w, y, ccx+w+1, y+1), col(cc))
	}
}

func (c *Canvas) Line(x1, y1, x2, y2, width int, cc app.Color) {
	if width < 1 {
		width = 1
	}
	w := c.px(width)
	switch {
	case y1 == y2:
		c.fill(image.Rect(c.px(x1), c.px(y1), c.px(x2), c.px(y1)+w), col(cc))
		return
	case x1 == x2:
		c.fill(image.Rect(c.px(x1), c.px(y1), c.px(x1)+w, c.px(y2)), col(cc))
		return
	}
	steps := int(math.Abs(float64(c.px(x2)-c.px(x1)))) + 1
	if steps < 2 {
		return
	}
	for i := 0; i < steps; i++ {
		t := float64(i) / float64(steps-1)
		x := float64(c.px(x1)) + t*float64(c.px(x2)-c.px(x1))
		y := float64(c.px(y1)) + t*float64(c.px(y2)-c.px(y1))
		c.fill(image.Rect(int(x), int(y), int(x)+w, int(y)+w), col(cc))
	}
}

func (c *Canvas) Clip(r app.Rect) func() {
	prev := c.clip
	c.clip = c.clip.Intersect(c.rect(r))
	return func() { c.clip = prev }
}

func (c *Canvas) face(t app.Text) font.Face {
	weight := t.Weight
	if weight == 0 {
		weight = 400
	}
	size := int(math.Round(t.Size * c.scale))
	if size < 6 {
		size = 6
	}
	key := faceKey{weight, size, t.Mono}
	if f, ok := c.faces[key]; ok {
		return f
	}
	src := uiFaces[400]
	if t.Mono {
		src = monoFont
	} else if f, ok := uiFaces[weight]; ok {
		src = f
	}
	face, err := opentype.NewFace(src, &opentype.FaceOptions{
		Size:    float64(size),
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		face = nil
	}
	c.faces[key] = face
	return face
}

func (c *Canvas) Measure(s string, t app.Text) (int, int) {
	f := c.face(t)
	if f == nil {
		return 0, 0
	}
	d := font.Drawer{Face: f}
	w := d.MeasureString(s).Ceil()
	m := f.Metrics()
	h := (m.Ascent + m.Descent).Ceil()
	return int(math.Round(float64(w) / c.scale)), int(math.Round(float64(h) / c.scale))
}

func (c *Canvas) Text(s string, r app.Rect, t app.Text) {
	f := c.face(t)
	if f == nil || s == "" {
		return
	}
	m := f.Metrics()
	lineH := (m.Ascent + m.Descent).Ceil()
	box := c.rect(r)
	width := box.Dx()
	if width <= 0 || c.clip.Empty() {
		return
	}

	lines := []string{s}
	if t.Wrap {
		lines = c.wrap(s, f, width)
	} else if t.Ellipsis {
		lines[0] = c.ellipsis(s, f, width)
	}

	total := lineH * len(lines)
	y := box.Min.Y
	if t.VCenter {
		y = box.Min.Y + (box.Dy()-total)/2
	}
	// Draw into the clip sub image so text never bleeds outside its box.
	dst, _ := c.img.SubImage(c.clip).(*image.RGBA)
	cc := col(t.Color)
	meas := font.Drawer{Face: f}
	for _, ln := range lines {
		if ln != "" {
			w := meas.MeasureString(ln).Ceil()
			x := box.Min.X
			switch t.Align {
			case app.AlignCenter:
				x = box.Min.X + (width-w)/2
			case app.AlignRight:
				x = box.Max.X - w
			}
			// dst is a sub image, so coordinates stay absolute and the
			// sub image bounds do the clipping.
			d := font.Drawer{
				Dst:  dst,
				Src:  &image.Uniform{cc},
				Face: f,
				Dot:  fixed.P(x, y+m.Ascent.Ceil()),
			}
			d.DrawString(ln)
		}
		y += lineH
	}
}

func (c *Canvas) ellipsis(s string, f font.Face, width int) string {
	d := font.Drawer{Face: f}
	if d.MeasureString(s).Ceil() <= width {
		return s
	}
	const dot = "..."
	runes := []rune(s)
	for i := len(runes) - 1; i > 0; i-- {
		cand := string(runes[:i]) + dot
		if d.MeasureString(cand).Ceil() <= width {
			return cand
		}
	}
	return dot
}

func (c *Canvas) wrap(s string, f font.Face, width int) []string {
	d := font.Drawer{Face: f}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		line := ""
		for _, w := range words {
			cand := w
			if line != "" {
				cand = line + " " + w
			}
			if d.MeasureString(cand).Ceil() <= width || line == "" {
				line = cand
				continue
			}
			out = append(out, line)
			line = w
		}
		out = append(out, line)
	}
	return out
}
