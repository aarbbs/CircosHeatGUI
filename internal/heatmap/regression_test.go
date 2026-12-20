package heatmap

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"testing"
)

func TestReference(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/reference.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]map[string]string
	if err = json.Unmarshal(bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf")), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 8 {
		t.Fatalf("got %d reference cases", len(cases))
	}
	for path, ref := range cases {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile("../../" + path)
			if err != nil {
				t.Fatal(err)
			}
			m, err := readMatrix(data)
			if err != nil {
				t.Fatal(err)
			}
			root, order, err := cluster(m)
			if err != nil {
				t.Fatal(err)
			}
			check := func(k string, b []byte) {
				if fmt.Sprintf("%x", sha256.Sum256(b)) != ref[k] {
					t.Errorf("%s differs from R", k)
				}
			}
			var values, merges []byte
			var rows, colors bytes.Buffer
			for _, i := range order {
				fmt.Fprintln(&rows, i+1)
			}
			for _, row := range m.Values {
				for _, v := range row {
					values = binary.LittleEndian.AppendUint64(values, math.Float64bits(v))
					col := ColorFor(v)
					fmt.Fprintf(&colors, "#%02X%02X%02XFF\n", col[0], col[1], col[2])
				}
			}
			var heights []float64
			var visit func(*node)
			visit = func(n *node) {
				if n.children == nil {
					return
				}
				heights = append(heights, n.height)
				for _, child := range n.children {
					visit(child)
				}
			}
			visit(root)
			sort.Float64s(heights)
			for _, v := range heights {
				merges = binary.LittleEndian.AppendUint64(merges, math.Float64bits(v))
			}
			check("values", values)
			check("colors", colors.Bytes())
			check("order", rows.Bytes())
			check("heights", merges)
			normal, err := layoutChart(m, root, order, Defaults())
			if err != nil {
				t.Fatal(err)
			}
			var maxW float64
			for _, name := range m.Rows {
				_, w := glyphs(name)
				maxW = max(maxW, 16*w)
			}
			band := heatHeight * radius / float64(len(m.Columns))
			s, co := math.Sincos(gap * math.Pi / 180)
			if len(normal.Columns) != len(m.Columns) {
				t.Fatal("missing labels")
			}
			for j, l := range normal.Columns {
				x, y := l.Pos.X-288-0.359*l.dy, l.Pos.Y-288+0.359*l.dx
				want := radius*(1-margin) - maxW - (float64(j)+0.5)*band
				if l.Text != m.Columns[j] || math.Abs(x*co+y*s-want) > 0.01 || math.Abs(x*s-y*co-inset) > 0.01 || l.Size > band+0.01 {
					t.Errorf("label %s misaligned", l.Text)
				}
			}
		})
	}
}
