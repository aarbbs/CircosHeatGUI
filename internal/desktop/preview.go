package desktop

import (
	"math"
	"strconv"
	"time"

	"circosheat/internal/heatmap"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ink(c heatmap.RGB) style.Color { return style.RGB(c[0], c[1], c[2]) }

// Draw the same point lists and label origins used by the PDF device.
// Only the screen rasterizer and the screen font differ.
func drawChart(p *ui.Painter, chart *heatmap.Chart, page ui.Rect) {
	s := page.W / 576
	xy := func(pt heatmap.Point) (float32, float32) {
		return page.X + float32(pt.X)*s, page.Y + (576-float32(pt.Y))*s
	}
	black := style.RGB(0, 0, 0)
	drawText := func(x, y float32, label string, size float32) {
		p.Text(p.ShapeText(label, style.FontSize(size), 0), x, y, black)
	}
	text := func(labels []heatmap.Label) {
		for _, l := range labels {
			x, y := xy(l.Pos)
			size := float32(l.Size) * s
			p.Transform(ui.Rotation(-float32(l.Rotation)).Around(x, y), func() {
				drawText(x, y-1.01*size, l.Text, size)
			})
		}
	}
	text(chart.Rows)
	var outline ui.Path
	for _, shape := range chart.Paths {
		outline.Reset()
		outline.MoveTo(xy(shape.Points[0]))
		for _, v := range shape.Points[1:] {
			outline.LineTo(xy(v))
		}
		color := ink(shape.Color)
		if shape.Closed {
			outline.Close()
			p.FillPath(&outline, color)
		}
		p.StrokePath(&outline, 0.75*s, color)
	}
	text(chart.Columns)
	if chart.Settings.Legend {
		x, y := xy(heatmap.Point{X: 275.21, Y: 311.48})
		for i := 0; i < 100; i++ {
			z := 4 - 8*float64(i)/99
			p.Fill(ui.Rect{X: x, Y: y + float32(i)*0.6*s, W: 11.34 * s, H: 0.6*s + 0.7}, ink(heatmap.ColorFor(z)), 0)
		}
		drawText(x, y-15.8*s, "Exp", 10*s)
		for i := 0; i < 5; i++ {
			ty := y + (2+float32(i)*13.96)*s
			drawText(x+14.18*s, ty-6.6*s, strconv.Itoa(4-2*i), 10*s)
			p.Line(x, ty, x+2.27*s, ty, s, style.RGB(255, 255, 255))
			p.Line(x+9.07*s, ty, x+11.34*s, ty, s, style.RGB(255, 255, 255))
		}
	}
}

const (
	minZoom  = 25
	maxZoom  = 400
	zoomStep = 25
)

type viewport struct {
	percent         *ui.Signal[int]
	dx, dy          float32
	bounds          ui.Rect
	scrollRemainder float32
	lastScroll      time.Time
}

func (v *viewport) reset() {
	v.dx, v.dy, v.scrollRemainder = 0, 0, 0
	v.percent.Set(100)
}

func (v *viewport) zoom(delta int) {
	v.scrollRemainder = 0
	v.zoomAt(delta, 0, 0)
}

// x and y are offsets from the centre of the viewport. Scale around
// the pointed-at location until the page reaches a pan boundary.
func (v *viewport) zoomAt(delta int, x, y float32) {
	before := v.percent.Peek()
	after := max(minZoom, min(maxZoom, before+delta))
	v.percent.Set(after)
	if after <= 100 {
		v.dx, v.dy = 0, 0
		return
	}
	if before == after {
		return
	}
	ratio := float32(after) / float32(before)
	v.dx = x + (v.dx-x)*ratio
	v.dy = y + (v.dy-y)*ratio
}

// MyGo dispatches scroll events here only when the pointer is over the preview.
func (v *viewport) handleWheel(ev ui.ScrollEvent) bool {
	if ev.Phase == ui.ScrollBegan || ev.Phase == ui.ScrollEnded || ev.Phase == ui.ScrollCanceled {
		v.scrollRemainder = 0
	}
	if ev.DY == 0 || ev.Momentum {
		return false
	}
	steps := 1
	if ev.DY > 0 {
		steps = -1
	}
	if ev.Precise {
		// Accumulate high-resolution scroll events instead of jumping one
		// zoom level per pixel. Discard leftovers between gestures.
		const threshold = 60
		now := ui.Current().Now()
		if now.Sub(v.lastScroll) > 250*time.Millisecond || v.scrollRemainder*ev.DY > 0 {
			v.scrollRemainder = 0
		}
		v.lastScroll = now
		v.scrollRemainder -= ev.DY
		steps = int(v.scrollRemainder / threshold)
		v.scrollRemainder -= float32(steps * threshold)
	} else {
		v.scrollRemainder = 0
	}
	if steps != 0 {
		v.zoomAt(steps*zoomStep, ev.X-v.bounds.W/2, ev.Y-v.bounds.H/2)
	}
	return true
}

func (v *viewport) show(chart *ui.Signal[*heatmap.Chart], bg style.Color) ui.Element {
	panel := ui.Box().Style(style.Grow(1), style.Basis(0), style.MinHeight(0),
		style.Overflow(style.Clip), style.Background(bg),
		style.Dynamic(func() style.Attr {
			if v.percent.Get() > 100 {
				return style.Of(style.Cursor(style.CursorGrab), style.Pressed(style.Cursor(style.CursorGrabbing)))
			}
			return style.Attr{}
		})).OnScroll(v.handleWheel)
	var last ui.Point
	panel.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		if ev.Kind == ui.PointerMove && v.percent.Peek() > 100 {
			v.dx += ev.X - last.X
			v.dy += ev.Y - last.Y
			panel.Repaint()
		}
		last = ui.Point{X: ev.X, Y: ev.Y}
	})
	ui.Effect(func() {
		chart.Get()
		v.percent.Get()
		panel.Repaint()
	})
	return panel.Draw(func(p *ui.Painter, r ui.Rect) {
		v.bounds = r
		if r.W < 50 || r.H < 50 {
			return
		}
		side := (min(r.W, r.H) - 36) * float32(v.percent.Peek()) / 100
		mx, my := max(0, (side-r.W)/2+18), max(0, (side-r.H)/2+18)
		v.dx = max(-mx, min(v.dx, mx))
		v.dy = max(-my, min(v.dy, my))
		page := ui.Rect{X: r.X + (r.W-side)/2 + v.dx, Y: r.Y + (r.H-side)/2 + v.dy, W: side, H: side}
		// Element.Clip clips children. The custom painter also draws the page
		// and its shadow, so constrain the entire draw pass to the viewport.
		p.Clip(r, 0, func() {
			p.Shadow(page, 3, 0, 3, 16, 0, style.RGBA(28, 34, 68, 0.10))
			p.Fill(page, style.RGB(255, 255, 255), 3)
			p.Border(page, style.RGBA(28, 34, 68, 0.08), 1, 3)
			p.Clip(page, 0, func() { drawChart(p, chart.Peek(), page) })
		})
	})
}

// A small pair of segmented arcs echoes the heatmap and its opening.
func drawMark(p *ui.Painter, r ui.Rect) {
	colors := []style.Color{style.Hex("#6244e8"), style.Hex("#8670fa"), style.Hex("#baacf9"), style.Hex("#ff846c")}
	for track := 0; track < 2; track++ {
		for i := 0; i < 10; i++ {
			var line ui.Path
			for k := 0; k <= 5; k++ {
				a := (float64(i)*32 + float64(k)*5.9 + 6) * math.Pi / 180
				rad := r.W * (0.43 - float32(track)*0.155)
				x, y := r.X+r.W/2+rad*float32(math.Cos(a)), r.Y+r.H/2+rad*float32(math.Sin(a))
				if k == 0 {
					line.MoveTo(x, y)
				} else {
					line.LineTo(x, y)
				}
			}
			p.StrokePath(&line, r.W*0.125, colors[[]int{0, 0, 1, 2, 3, 2, 1, 0, 0, 1, 2, 3}[i+track*2]])
		}
	}
}
