package heatmap

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// All geometry is in PDF points, with the origin at bottom left.
// Retain the reference renderer's binary64 rounding for the device transform.
const (
	scale      = 0.43981481481481477
	radius     = 253.3333333333333
	gap        = 30.
	heatHeight = 0.35
	treeHeight = 0.18
	margin     = 0.02
	inset      = 0.5 * 72 / 25.4
)

var palette = []RGB{{}, {223, 83, 107}, {97, 208, 79}, {34, 151, 230}, {40, 226, 229}, {205, 11, 188}, {245, 199, 16}, {158, 158, 158}}

//go:embed assets/helvetica.txt
var metrics string
var widths [128]int
var kern [128][128]int

func init() {
	parts := strings.Fields(metrics)
	for i := 32; i <= 126; i++ {
		widths[i], _ = strconv.Atoi(parts[i-32])
	}
	for i := 95; i < len(parts); i += 3 {
		a, _ := strconv.Atoi(parts[i])
		b, _ := strconv.Atoi(parts[i+1])
		kern[a][b], _ = strconv.Atoi(parts[i+2])
	}
}
func glyphs(s string) (string, float64) {
	var b strings.Builder
	width := 0
	changed := false
	var prev byte
	b.WriteByte('(')
	for i := 0; i < len(s); i++ {
		ch := s[i]
		k := kern[prev][ch]
		width += widths[ch] + k
		if k != 0 {
			changed = true
			fmt.Fprintf(&b, ") %d (", -k)
		}
		if ch == '(' || ch == ')' || ch == '\\' {
			b.WriteByte('\\')
		}
		b.WriteByte(ch)
		prev = ch
	}
	if changed {
		return "[" + b.String() + ")] TJ", float64(width) / 1000
	}
	return b.String() + ") Tj", float64(width) / 1000
}

type Point struct{ X, Y float64 }
type Path struct {
	Points []Point
	Color  RGB
	Closed bool
}
type Label struct {
	Text           string
	operand        string
	Pos            Point
	Size, Rotation float64
	dx, dy         float64
}

// Chart stores the shared geometry in PDF points with a bottom-left origin.
type Chart struct {
	source        string
	Rows, Columns []Label
	Paths         []Path
	Settings      Settings
}

type Settings struct {
	Gap, LabelSize float64
	Tree, Legend   bool
}

func Defaults() Settings {
	return Settings{Gap: gap, LabelSize: 7, Tree: true, Legend: true}
}

func polar(angle, r float64) Point {
	a := angle / 180 * math.Pi
	return Point{576 * (0.5 + r*math.Cos(a)*scale), 576 * (0.5 + r*math.Sin(a)*scale)}
}
func textAt(name string, size, r, angle, rot, offset float64) Label {
	pos := polar(angle, r)
	a := rot * math.Pi / 180
	dx, dy := size*math.Cos(a), size*math.Sin(a)
	pos.X += offset * math.Cos(a)
	pos.Y += offset * math.Sin(a)
	pos.X += 0.359 * dy
	pos.Y -= 0.359 * dx
	operand, _ := glyphs(name)
	return Label{name, operand, pos, size, rot, dx, dy}
}

func layoutChart(m *Matrix, root *node, order []int, opts Settings) (*Chart, error) {
	opts.Tree = opts.Tree && root.height > 0
	chart := &Chart{Settings: opts}
	angle := func(x float64) float64 { return 360 - x/float64(len(order))*(360-opts.Gap) }
	var longest float64
	for _, name := range m.Rows {
		_, width := glyphs(name)
		longest = max(longest, width*16)
	}
	labelR := 1 - longest/radius
	heatR := labelR - margin
	treeR := heatR - heatHeight - margin
	if treeR < treeHeight+margin {
		return nil, fmt.Errorf("行名过长，8 英寸画布没有足够空间绘制聚类树。")
	}
	for _, left := range []bool{true, false} {
		for i, idx := range order {
			a := angle(float64(i) + 0.5)
			if (90 <= a && a < 270) != left {
				continue
			}
			rot, r := a, labelR
			if left {
				_, w := glyphs(m.Rows[idx])
				rot -= 180
				r += 16 * w / radius
			}
			chart.Rows = append(chart.Rows, textAt(m.Rows[idx], 16, r, a, rot, 0))
		}
	}
	// Subdivide in the polar plane exactly as circlize does.
	addPath := func(color RGB, closed, straight, omit bool, r func(float64) float64, vertices ...Point) {
		start := vertices[0]
		points := make([]Point, 0, 16)
		if !omit {
			points = append(points, polar(angle(start.X), r(start.Y)))
		}
		for _, end := range vertices[1:] {
			count := 1
			if !straight {
				da := math.Abs(angle(start.X)-angle(end.X)) / 180 * math.Pi
				dr := r(end.Y) - r(start.Y)
				count += int(math.Sqrt(da*da+dr*dr) / (2 * math.Pi / 500))
			}
			for i := 1; i <= count; i++ {
				t := float64(i) / float64(count)
				a := angle(start.X + (end.X-start.X)*t)
				points = append(points, polar(a, r(start.Y+(end.Y-start.Y)*t)))
			}
			start = end
		}
		chart.Paths = append(chart.Paths, Path{points, color, closed})
	}
	n := float64(len(m.Columns))
	heat := func(y float64) float64 { return heatR - y/n*heatHeight }
	tree := func(y float64) float64 { return treeR - y/root.height*treeHeight }
	for j := range m.Columns {
		omit := false
		y := float64(j)
		for i, idx := range order {
			col := ColorFor(m.Values[idx][j])
			if col == (RGB{255, 255, 255}) {
				continue
			}
			x := float64(i)
			addPath(col, true, false, omit, heat, Point{x, y + 1}, Point{x, y}, Point{x + 1, y}, Point{x + 1, y + 1}, Point{x, y + 1})
			omit = true
		}
	}
	var branch func(*node)
	branch = func(parent *node) {
		for _, child := range parent.children {
			var col RGB
			if child.group > 0 {
				col = palette[(child.group-1)%len(palette)]
			}
			joint := Point{child.x, parent.height}
			addPath(col, false, true, false, tree, Point{child.x, child.height}, joint)
			addPath(col, false, false, false, tree, joint, Point{parent.x, parent.height})
		}
		for _, child := range parent.children {
			branch(child)
		}
	}
	if opts.Tree {
		branch(root)
	}
	// Centre each label on its own band, starting at the outermost ring.
	size := min(opts.LabelSize, heatHeight*radius/n)
	for j, name := range m.Columns {
		chart.Columns = append(chart.Columns, textAt(name, size, heat(float64(j)+0.5), opts.Gap, opts.Gap-90, inset))
	}
	return chart, nil
}
