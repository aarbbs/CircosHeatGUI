package heatmap

import (
	"container/heap"
	"fmt"
	"math"
	"slices"
)

type node struct {
	index, group int
	height, x    float64
	children     []*node
}
type pair struct {
	i, j int
	d    float64
}
type pairs []pair

func (q pairs) Len() int { return len(q) }
func (q pairs) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.d != b.d {
		return a.d < b.d
	}
	if a.i != b.i {
		return a.i < b.i
	}
	return a.j < b.j
}
func (q pairs) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *pairs) Push(p any)   { *q = append(*q, p.(pair)) }
func (q *pairs) Pop() any     { a := *q; p := a[len(a)-1]; *q = a[:len(a)-1]; return p }

func (m *Matrix) groupCount() int {
	return min(15, len(m.Rows))
}

// Complete linkage retains the lower active index. Resolve ties by the original
// row indices; the branch order follows the hclust merge indices.
func cluster(m *Matrix) (*node, []int, error) {
	n := len(m.Rows)
	if n == 0 {
		return nil, nil, fmt.Errorf("没有可绘制的数据。")
	}
	// Single or identical rows have no nonzero merge height. Keep CSV order
	// and draw the bands without a dendrogram.
	if !slices.ContainsFunc(m.Values[1:], func(v []float64) bool { return !slices.Equal(v, m.Values[0]) }) {
		order := make([]int, n)
		for i := range order {
			order[i] = i
		}
		return &node{}, order, nil
	}
	active := make([]*node, n)
	dist := make([][]float64, n)
	// Store only the upper triangle. Skip obsolete heap entries after each merge.
	at := func(i, j int) *float64 {
		if i > j {
			i, j = j, i
		}
		return &dist[i][j-i-1]
	}
	var q pairs
	for i, row := range m.Values {
		active[i] = &node{index: i}
		dist[i] = make([]float64, n-i-1)
		for j := i + 1; j < n; j++ {
			var d float64
			for k, x := range row {
				delta := x - m.Values[j][k]
				d += float64(delta * delta)
			}
			d = math.Sqrt(d)
			*at(i, j) = d
			q = append(q, pair{i, j, d})
		}
	}
	heap.Init(&q)
	for step := 0; step < n-1; {
		p := heap.Pop(&q).(pair)
		i, j := p.i, p.j
		l, r := active[i], active[j]
		if l == nil || r == nil || *at(i, j) != p.d {
			continue
		}
		if l.index > r.index {
			l, r = r, l
		}
		active[i] = &node{index: n + step, height: p.d, children: []*node{l, r}}
		active[j] = nil
		for k, x := range active {
			if k == i || x == nil {
				continue
			}
			prev, next := at(i, k), *at(j, k)
			if next > *prev {
				*prev = next
				heap.Push(&q, pair{min(i, k), max(i, k), next})
			}
		}
		step++
	}
	root := active[0]
	cutoff := 2*n - m.groupCount()
	order := make([]int, 0, n)
	groups := 0
	var position func(*node, int)
	position = func(t *node, group int) {
		if group == 0 && t.index < cutoff {
			groups++
			group = groups
		}
		t.group = group
		if len(t.children) == 0 {
			t.x = float64(len(order)) + 0.5
			order = append(order, t.index)
			return
		}
		for _, child := range t.children {
			position(child, group)
		}
		t.x = (t.children[0].x + t.children[1].x) / 2
	}
	position(root, 0)
	return root, order, nil
}
