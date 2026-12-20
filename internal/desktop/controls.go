package desktop

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Adapted from Lobe MyGo's theme, action and choice packages for the
// retained MyGo 1.0 widget bases. See dist/THIRD-PARTY-NOTICES.txt.
func colors(light, dark string) s.Color {
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

var (
	container   = colors("#ffffff", "#0d0d0d")
	canvas      = colors("#f2f3f8", "#17171b")
	foreground  = colors("#1e2130", "#e6e6e6")
	secondary   = colors("#565c70", "#b4b4b4")
	muted       = colors("#72788a", "#8f8f8f")
	border      = colors("#e3e3e3", "#38383c")
	divider     = colors("#e7e8ef", "#29292c")
	accent      = colors("#6244e8", "#927cfa")
	accentHover = colors("#7359eb", "#a28efc")
	tint        = colors("#f1eeff", "#272139")
	fill        = colors("#efeff1", "#353538")
	interactive = s.Of(s.Cursor(s.CursorPointer), s.Disabled(s.Opacity(0.45), s.Cursor(s.CursorNotAllowed)))
	center      = s.Of(s.Align(s.Center), s.Justify(s.Center))
)

func spacer() { ui.Box().Style(s.Grow(1), s.Basis(0)) }
func rule()   { ui.Box().Style(s.Height(1), s.Shrink(0), s.Background(divider)) }

func iconButton(icon *ui.SVG, title string) ui.Element {
	return ui.ButtonBase().Label(title).Tooltip(title).
		Style(interactive, s.Size(30), s.Radius(7), s.TextColor(muted),
			s.Hover(s.Background(fill), s.TextColor(foreground)), s.Pressed(s.Background(tint))).
		Children(func() { ui.Icon(icon).Style(s.FontSize(16)) })
}

func button(icon *ui.SVG, title string, primary bool) ui.Element {
	b := ui.ButtonBase().Label(title).Style(interactive, s.Height(36), s.PaddingX(14), s.Radius(9), s.Gap(8))
	if primary {
		b.Style(s.Background(accent), s.TextColor(s.Hex("#ffffff")), s.Hover(s.Background(accentHover)), s.Pressed(s.Opacity(0.8)))
	} else {
		b.Style(s.BorderWidth(1), s.BorderColor(border), s.Hover(s.Background(fill)), s.Pressed(s.Background(tint)))
	}
	return b.Children(func() {
		ui.Icon(icon).Style(s.FontSize(16))
		ui.Text(title).Style(s.FontSize(14), s.FontWeight(500))
	})
}

func heading(icon *ui.SVG, title string) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Icon(icon).Style(s.FontSize(17))
		ui.Text(title).Style(s.FontSize(15), s.FontWeight(600))
	})
}

func slider(title, unit string, value *ui.Signal[float64], lo, hi float64, locked func() bool) {
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text(title)
			spacer()
			ui.Text(func() string { return fmt.Sprintf("%.0f%s", value.Get(), unit) }).
				Style(s.FontSize(13), s.FontFeatures("tnum"), s.FontWeight(500), s.TextColor(accent),
					s.Background(tint), s.Radius(5), s.Padding(2, 8))
		})
		const thumbW, thumbH = 8, 16
		sl := ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: 1}).Label(title).Disabled(locked).
			Style(interactive, s.Height(20), s.PaddingX(thumbW/2), s.Width(s.Percent(100)))
		sl.Draw(func(p *ui.Painter, r ui.Rect) {
			x0, w := r.X+thumbW/2, r.W-thumbW
			cy := r.Y + r.H/2
			x := x0 + w*float32((value.Peek()-lo)/(hi-lo))
			p.Fill(ui.Rect{X: x0, Y: cy - 2, W: w, H: 4}, fill, 2)
			p.Fill(ui.Rect{X: x0, Y: cy - 2, W: x - x0, H: 4}, accent, 2)
			ring := container
			if p.Hovered() || p.Pressed() {
				ring = tint
			}
			p.Fill(ui.Rect{X: x - thumbW/2 - 1, Y: cy - thumbH/2 - 1, W: thumbW + 2, H: thumbH + 2}, ring, thumbW/2+1)
			p.Fill(ui.Rect{X: x - thumbW/2, Y: cy - thumbH/2, W: thumbW, H: thumbH}, accent, thumbW/2)
		})
		ui.Effect(func() { value.Get(); sl.Repaint() })
	})
}

func toggle(title string, on *ui.Signal[bool], locked func() bool) {
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		ui.Text(title)
		spacer()
		ui.SwitchBase(on).Label(title).Disabled(locked).
			Style(interactive, s.Size(36, 22), s.Padding(2), s.Radius(11), s.Background(fill),
				s.Checked(s.Background(accent)), s.Hover(s.Opacity(0.88)), ui.Animate(&ui.Transition{Colors: true})).
			Children(func() {
				ui.Box().Style(s.Size(18), s.Radius(9), s.Background(container),
					s.Shadow(s.BoxShadow{Y: 2, Blur: 5, Color: s.RGBA(0, 20, 64, 0.2)}),
					s.X(func() float32 {
						if on.Get() {
							return 14
						}
						return 0
					}), ui.Animate(&ui.Transition{Pose: true}))
			})
	})
}
