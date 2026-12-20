package heatmap

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestCSV(t *testing.T) {
	for _, s := range []string{"", "id,a,b\n", "id,a,b\nG,X,0\n", "id,a,b\nG,2,3\nG,1,2\n", "id,a,b\n甲,2,3\n", "id,a,b\nG1,1,2,3\n"} {
		if _, err := readMatrix([]byte(s)); err == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	got := columnNames([]string{"1", "A", "A", "A.1", "Test-1", "if"})
	if !reflect.DeepEqual(got, []string{"X1", "A", "A.2", "A.1", "Test.1", "if."}) {
		t.Fatal(got)
	}
	for _, v := range [][]float64{{1, 2, 3, math.NaN()}, {1, 1}, {math.NaN(), 1}} {
		if err := normalize(v); err != nil {
			t.Fatal(err)
		}
		if len(v) == 4 {
			if !reflect.DeepEqual(v, []float64{-1, 0, 1, 0}) {
				t.Fatal(v)
			}
		} else if v[0] != 0 || v[1] != 0 {
			t.Fatal(v)
		}
	}
}

func TestOptions(t *testing.T) {
	d, err := Open("../../examples/demo.csv")
	if err != nil {
		t.Fatal(err)
	}
	cfg := Settings{Gap: 60, LabelSize: 10}
	chart, err := d.Layout(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if l := chart.Columns[0]; l.Rotation != -30 || l.Size != 10 {
		t.Fatal(l)
	}
	content := string(chart.content())
	if strings.Contains(content, "(Exp)") || !strings.HasSuffix(content, "Q\n") {
		t.Fatal("legend not removed")
	}
	for _, p := range chart.Paths {
		if !p.Closed {
			t.Fatal("tree still visible")
		}
	}
}

func TestSmallMatrices(t *testing.T) {
	for _, n := range []int{1, 2, 3, 7, 14, 15, 16} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var csv strings.Builder
			csv.WriteString("ID,S1,S2,S3\n")
			for i := 0; i < n; i++ {
				fmt.Fprintf(&csv, "R%d,%d,1,3\n", i, i)
			}
			m, err := readMatrix([]byte(csv.String()))
			if err != nil {
				t.Fatal(err)
			}
			tree, order, err := cluster(m)
			if err != nil {
				t.Fatal(err)
			}
			groups := map[int]bool{}
			var visit func(*node)
			visit = func(nd *node) {
				if len(nd.children) == 0 {
					if nd.group == 0 {
						t.Error("leaf without a group")
					}
					groups[nd.group] = true
				}
				for _, child := range nd.children {
					visit(child)
				}
			}
			if n > 1 {
				visit(tree)
				if len(groups) != min(n, 15) {
					t.Fatalf("got %d groups", len(groups))
				}
			}
			chart, err := layoutChart(m, tree, order, Defaults())
			if err != nil {
				t.Fatal(err)
			}
			if len(chart.Rows) != n || chart.Settings.Tree != (n > 1) {
				t.Error("wrong rows or tree")
			}
			data := chart.content()
			if bytes.Contains(data, []byte("NaN")) || bytes.Contains(data, []byte("Inf")) {
				t.Error("non-finite PDF coordinates")
			}
			if _, err = chart.pdf(); err != nil {
				t.Fatal(err)
			}
		})
	}
	m, err := readMatrix([]byte("ID,A,B\nR1,1,2\nR2,1,2\nR3,1,2\n"))
	if err != nil {
		t.Fatal(err)
	}
	tree, order, err := cluster(m)
	if err != nil || tree.height != 0 || !reflect.DeepEqual(order, []int{0, 1, 2}) {
		t.Fatal("identical rows should preserve order")
	}
}
