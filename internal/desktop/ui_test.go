package desktop

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"circosheat/internal/heatmap"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func snapshot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("CIRCOS_SCREENSHOTS"); dir != "" {
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}
func demoStudio(t *testing.T) (*studio, error) {
	t.Helper()
	csv, err := os.ReadFile("../../examples/demo.csv")
	if err != nil {
		t.Fatal(err)
	}
	return newStudio(csv)
}

func waitForLoad(t *testing.T, tt *ui.Tester, a *studio) {
	t.Helper()
	end := time.Now().Add(5 * time.Second)
	tt.Frame()
	for a.busy.Peek() != "" && time.Now().Before(end) {
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
	if a.busy.Peek() != "" {
		t.Fatal("file load timed out")
	}
}

func TestStudio(t *testing.T) {
	a, err := demoStudio(t)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.root, 1120, 800)
	snapshot(t, tt, "studio")
	if !tt.HasText("软件来源") || !tt.HasText("iioio.com") {
		t.Fatal("missing source credit")
	}
	click := func(role ui.AccessRole, name string) {
		t.Helper()
		el, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %s in %v", name, tt.Texts())
		}
		r := el.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(time.Second)
		tt.Frame()
	}
	click(ui.RoleButton, "缩小")
	if a.view.percent.Peek() != 75 {
		t.Fatal("zoom out from fit")
	}
	snapshot(t, tt, "zoom75")
	click(ui.RoleButton, "适应窗口")
	click(ui.RoleButton, "放大")
	if a.view.percent.Peek() != 125 {
		t.Fatal("zoom in")
	}
	snapshot(t, tt, "zoom125")
	tt.Drag(ui.Point{X: 725, Y: 420}, ui.Point{X: 755, Y: 450})
	if a.view.dy < 10 {
		t.Errorf("no vertical pan: %+v", a.view)
	}
	click(ui.RoleButton, "适应窗口")
	if a.view.percent.Peek() != 100 || a.view.dy != 0 {
		t.Error("reset viewport")
	}
	// A retained canvas must repaint when the chart changes even if its
	// bounds and zoom are unchanged. Compare only the centre of the page.
	legendPixels := func() []byte {
		img, r := tt.Image(), a.view.bounds
		x, y := int(r.X+r.W/2), int(r.Y+r.H/2)
		var pixels []byte
		for j := y - 50; j < y+50; j++ {
			pixels = append(pixels, img.Pix[img.PixOffset(x-36, j):img.PixOffset(x+36, j)]...)
		}
		return pixels
	}
	visible := legendPixels()
	click(ui.RoleSwitch, "显示图例")
	if a.chart.Peek().Settings.Legend || bytes.Equal(visible, legendPixels()) {
		t.Fatal("preview did not repaint after hiding legend")
	}
	click(ui.RoleSwitch, "显示图例")
	if !bytes.Equal(visible, legendPixels()) {
		t.Fatal("legend did not return")
	}
	click(ui.RoleSwitch, "显示聚类树")
	if a.chart.Peek().Settings.Tree {
		t.Error("tree switch")
	}
	drop := func(name, path string) {
		t.Helper()
		el, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("missing file control %s", name)
		}
		r := el.Bounds
		if !tt.DropFiles(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, path) {
			t.Fatalf("drop failed for %s", name)
		}
		waitForLoad(t, tt, a)
	}
	path := filepath.Join(t.TempDir(), "three.csv")
	if err := os.WriteFile(path, []byte("id,a,b\nx,1,2\ny,2,1\nz,1,1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	drop("导入 CSV", path)
	if a.status.Peek().failed || len(a.chart.Peek().Rows) != 3 || !tt.HasText("按行标准化   ·   欧氏距离   ·   完全链接   ·   3 组") {
		t.Fatal("three row import", tt.Texts())
	}
	if err := os.WriteFile(path, []byte("id,a,b\nonly,2,3\n"), 0600); err != nil {
		t.Fatal(err)
	}
	click(ui.RoleButton, "重新读取 CSV")
	waitForLoad(t, tt, a)
	if !tt.HasText("无可区分的行，已隐藏聚类树") || !tt.HasText("1 行  ×  2 列") {
		t.Fatal("reload did not refresh controls", tt.Texts())
	}
	drop("导入 CSV", "../../testdata/cases/edge.csv")
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "显示聚类树"); !ok {
		t.Fatal("missing tree option after loading multiple rows")
	}
	if len(a.chart.Peek().Columns) != 6 || a.fileName() != "edge.csv" || a.chart.Peek().Settings.Tree {
		t.Error("incorrect import or lost settings")
	}
	click(ui.RoleButton, "恢复默认设置")
	if a.options != heatmap.Defaults() {
		t.Error("settings reset")
	}
	control, ok := tt.AccessByRole(ui.RoleSlider, "缺口角度")
	if !ok {
		t.Fatal("missing slider")
	}
	tt.ClickAt(ui.Point{X: control.Bounds.X + control.Bounds.W*0.75, Y: control.Bounds.Y + control.Bounds.H/2})
	tt.Frame()
	if a.chart.Peek().Settings.Gap <= 30 {
		t.Fatal("slider did not update preview")
	}
	drop("导入 CSV", "missing.csv")
	if !a.status.Peek().failed || a.fileName() != "edge.csv" {
		t.Fatal("invalid CSV replaced a valid document")
	}
	tt.Resize(820, 600)
	tt.SetDark(true)
	tt.Advance(time.Second)
	snapshot(t, tt, "small")
	if issues := tt.Untracked(); len(issues) > 0 {
		t.Errorf("untracked reads: %v", issues)
	}
	if issues := tt.StaticEffects(); len(issues) > 0 {
		t.Errorf("effects without reactive inputs: %v", issues)
	}
}

func TestPreviewBounds(t *testing.T) {
	a, err := demoStudio(t)
	if err != nil {
		t.Fatal(err)
	}
	const padding = 50
	bg := s.RGB(21, 40, 61)
	var panel ui.Element
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(600), s.Height(500), s.Padding(padding), s.Background(bg)).Children(func() {
			panel = a.view.show(a.chart, s.RGB(166, 177, 188))
		})
	}, 600, 500)
	for _, pct := range []int{25, 75, 100, 125, 200, 400} {
		a.view.zoom(pct - a.view.percent.Peek())
		for _, pan := range []float32{0, -10000, 10000} {
			a.view.dx, a.view.dy = pan, pan
			panel.Repaint()
			tt.Frame()
			img := tt.Image()
			for y := 0; y < 500; y++ {
				for x := 0; x < 600; x++ {
					if x >= padding && x < 600-padding && y >= padding && y < 500-padding {
						continue
					}
					p := img.RGBAAt(x, y)
					if p.R != bg.R || p.G != bg.G || p.B != bg.B {
						t.Fatalf("zoom %d pan %.1f painted outside viewport at %d,%d: %v", pct, pan, x, y, p)
					}
				}
			}
			if pct <= 100 {
				// At 75% the left margin grows by 45.5 px on this viewport.
				white := img.RGBAAt(138, 100).R > 245
				if white != (pct == 100) {
					t.Fatalf("unexpected page scale at %d", pct)
				}
			}
		}
	}
	a.view.zoom(25)
	if a.view.percent.Peek() != maxZoom {
		t.Error("exceeded zoom maximum")
	}
	a.view.zoom(-1000)
	if a.view.percent.Peek() != minZoom || a.view.dx != 0 || a.view.dy != 0 {
		t.Error("zoom minimum or centering")
	}
}

func TestWheelZoom(t *testing.T) {
	a, err := demoStudio(t)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.root, 1120, 800)
	original := a.chart.Peek()
	check := func(percent int) {
		t.Helper()
		if a.view.percent.Peek() != percent || !tt.HasText(fmt.Sprintf("%d%%", percent)) {
			t.Fatalf("zoom is %d, want %d", a.view.percent.Peek(), percent)
		}
	}
	tt.Wheel(ui.Point{X: 100, Y: 350}, 0, -99, false, 0) // sidebar
	tt.Wheel(ui.Point{X: 680, Y: 95}, 0, -99, false, 0)  // toolbar
	tt.Wheel(ui.Point{X: 700, Y: 320}, 99, 0, false, 0)  // horizontal
	check(100)
	// A point 100 DIPs above the centre should stay under the cursor when
	// the scale grows to 125%, moving the centre 25 DIPs down.
	r := a.view.bounds
	x, y := r.X+r.W/2, r.Y+r.H/2-100
	tt.Wheel(ui.Point{X: x, Y: y}, 0, -99, false, 0)
	check(125)
	if a.view.dy != 25 {
		t.Errorf("wheel did not zoom about the pointer: %+v", a.view)
	}
	tt.Wheel(ui.Point{X: x, Y: y}, 0, 99, false, 0)
	check(100)
	if a.view.dx != 0 || a.view.dy != 0 {
		t.Error("did not recenter")
	}
	tt.Wheel(ui.Point{X: 700, Y: 320}, 0, 99, false, 0)
	check(75)
	tt.Scroll(ui.Point{X: 700, Y: 320}, 0, -20)
	check(75)
	tt.Scroll(ui.Point{X: 700, Y: 320}, 0, -40)
	check(100)
	for i := 0; i < 5; i++ {
		tt.Wheel(ui.Point{X: 700, Y: 320}, 0, 99, false, 0)
	}
	check(minZoom)
	for i := 0; i < 18; i++ {
		tt.Wheel(ui.Point{X: 700, Y: 320}, 0, -99, false, 0)
	}
	check(maxZoom)
	if a.chart.Peek() != original || a.options != heatmap.Defaults() {
		t.Error("zoom must not change the document")
	}
}
