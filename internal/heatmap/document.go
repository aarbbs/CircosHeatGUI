// Package heatmap loads numeric CSV data and prepares a common layout for
// the desktop preview and the vector PDF export.
package heatmap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Document keeps clustering independent of preview and export settings.
type Document struct {
	Source string
	matrix *Matrix
	root   *node
	order  []int
}

// Open reads a local CSV and records its path to prevent overwriting it.
func Open(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d, err := Parse(data)
	if err != nil {
		return nil, err
	}
	d.Source = path
	return d, nil
}

// Parse loads an in-memory CSV, including the bundled example.
func Parse(data []byte) (*Document, error) {
	m, err := readMatrix(data)
	if err != nil {
		return nil, err
	}
	root, order, err := cluster(m)
	if err != nil {
		return nil, err
	}
	return &Document{matrix: m, root: root, order: order}, nil
}

func (d *Document) Dimensions() (rows, columns int) {
	return len(d.matrix.Rows), len(d.matrix.Columns)
}

// Groups is zero when all rows coincide and there is no dendrogram.
func (d *Document) Groups() int {
	if d.root.height == 0 {
		return 0
	}
	return d.matrix.groupCount()
}

func (d *Document) Layout(opts Settings) (*Chart, error) {
	c, err := layoutChart(d.matrix, d.root, d.order, opts)
	if err != nil {
		return nil, err
	}
	c.source = d.Source
	return c, nil
}

// SavePDF writes a complete PDF via a temporary file in the same directory.
func (chart *Chart) SavePDF(target string) error {
	source := chart.source
	if !strings.EqualFold(filepath.Ext(target), ".pdf") {
		return fmt.Errorf("输出文件请使用 .pdf 扩展名。")
	}
	existing, err := os.Stat(target)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if source != "" && existing != nil {
		src, err := os.Stat(source)
		if err != nil {
			return err
		}
		if os.SameFile(existing, src) {
			return fmt.Errorf("输出文件不能覆盖输入文件。")
		}
	}
	candidate, err := chart.pdf()
	if err != nil {
		return err
	}
	// Stage beside the destination to avoid truncating it on a failed write.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".circos-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(candidate)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}
