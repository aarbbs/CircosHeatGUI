package desktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"circosheat/internal/heatmap"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type notice struct {
	message, saved string
	failed         bool
}

type studio struct {
	window  *mygo.Window
	sample  *heatmap.Document
	doc     *ui.Signal[*heatmap.Document]
	chart   *ui.Signal[*heatmap.Chart]
	options heatmap.Settings
	view    viewport
	busy    *ui.Signal[string]
	status  *ui.Signal[notice]
}

func newStudio(data []byte) (*studio, error) {
	d, err := heatmap.Parse(data)
	if err != nil {
		return nil, err
	}
	opts := heatmap.Defaults()
	chart, err := d.Layout(opts)
	if err != nil {
		return nil, err
	}
	return &studio{
		sample: d, doc: ui.NewSignal(d), chart: ui.NewSignal(chart), options: opts,
		busy: ui.NewSignal(""), status: ui.NewSignal(notice{}),
		view: viewport{percent: ui.NewSignal(100)},
	}, nil
}

// Native dialogs, clustering and file writes run off the UI thread.
// Post the result back to the window that started the operation.
func (a *studio) start(task string, work func() func()) {
	if a.locked() {
		return
	}
	a.busy.Set(task)
	a.status.Set(notice{})
	c := ui.Current()
	go func() {
		finish := work()
		c.Post(func() {
			a.busy.Set("")
			finish()
		})
	}()
}

func (a *studio) locked() bool { return a.busy.Get() != "" }

func (a *studio) report(err error) {
	a.status.Set(notice{message: err.Error(), failed: true})
}

func (a *studio) pickCSV() {
	parent := a.window
	a.start("请选择 CSV 文件…", func() func() {
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: parent, Title: "导入 CSV",
			Filters: []mygo.FileFilter{{Name: "CSV 文件", Extensions: []string{"csv"}}},
		})
		return func() {
			if err != nil {
				a.report(err)
			} else if len(files) > 0 {
				a.open(files[0])
			}
		}
	})
}

func (a *studio) open(source string) {
	opts := a.options
	a.start("正在读取数据并计算聚类…", func() func() {
		d := a.sample
		var err error
		if source != "" {
			d, err = heatmap.Open(source)
		}
		var chart *heatmap.Chart
		if err == nil {
			chart, err = d.Layout(opts)
		}
		return func() {
			if err != nil {
				a.report(err)
				return
			}
			a.doc.Set(d)
			a.chart.Set(chart)
			a.view.reset()
		}
	})
}

func (a *studio) fileName() string {
	if path := a.doc.Get().Source; path != "" {
		return filepath.Base(path)
	}
	return "demo.csv"
}

func (a *studio) export() {
	doc, chart, parent := a.doc.Peek(), a.chart.Peek(), a.window
	name := a.fileName()
	out := strings.TrimSuffix(name, filepath.Ext(name)) + "-heatmap.pdf"
	if doc.Source != "" {
		out = filepath.Join(filepath.Dir(doc.Source), out)
	}
	a.start("正在导出 PDF…", func() func() {
		target, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent: parent, Title: "导出环形热图", DefaultPath: out,
			Filters: []mygo.FileFilter{{Name: "PDF 文档", Extensions: []string{"pdf"}}},
		})
		if err == nil && target != "" {
			if filepath.Ext(target) == "" {
				target += ".pdf"
				// The dialog checked the extensionless path for overwrites.
				if _, statErr := os.Stat(target); statErr == nil {
					err = fmt.Errorf("文件已存在，请在保存窗口中输入完整的 .pdf 文件名以确认替换。")
				} else if !os.IsNotExist(statErr) {
					err = statErr
				}
			}
			if err == nil {
				err = chart.SavePDF(target)
			}
		}
		return func() {
			if err != nil {
				a.report(err)
			} else if target != "" {
				a.status.Set(notice{saved: target, message: "已导出 " + target})
			}
		}
	})
}

// Run starts the native desktop app with the bundled CSV.
func Run(demo []byte) error {
	a, err := newStudio(demo)
	if err != nil {
		return err
	}
	mygo.App.SetName("CircosHeatGUI")
	mygo.App.WhenReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{
			Title: "CircosHeatGUI", Width: 1120, Height: 800, MinWidth: 820, MinHeight: 600,
			BackgroundColor: "light-dark(#f4f5f9, #17171b)", Content: ui.View(a.root),
		})
	})
	return mygo.App.Run()
}
