package preview

import (
	"pathscope/internal/app"
)

// Render paints the interface once and returns the canvas.
func Render(st *app.State, w, h int, scale float64) (*Canvas, error) {
	c, err := New(w, h, scale)
	if err != nil {
		return nil, err
	}
	st.SetSize(w, h)
	app.Paint(c, st)
	return c, nil
}
