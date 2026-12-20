package desktop

import (
	"fmt"
	"path/filepath"
	"strings"

	"circosheat/internal/heatmap"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

func (a *studio) root() {
	ui.Column().Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)),
		s.Background(container), s.TextColor(foreground), s.FontSize(14)).Children(func() {
		a.header()
		rule()
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Width(306), s.Shrink(0)).Children(func() {
				ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Padding(22, 22, 20, 22), s.Gap(20)).Children(func() {
						a.sourcePanel()
						rule()
						a.settingsPanel()
					})
				})
				a.attribution()
			})
			ui.Box().Style(s.Width(1), s.Background(divider))
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				a.toolbar()
				rule()
				a.view.show(a.chart, canvas)
			})
		})
		rule()
		a.statusBar()
	})
}

const sourceURL = "https://iioio.com/post/72"

func (a *studio) attribution() {
	ui.Row().Style(s.Padding(12, 22), s.Align(s.Center), s.Gap(8), s.Shrink(0)).Children(func() {
		ui.Text("软件来源").Style(s.FontSize(12), s.TextColor(muted))
		ui.ButtonBase().Label("iioio.com").Tooltip("在浏览器中打开原文").
			Style(interactive, s.Height(24), s.Gap(4), s.TextColor(accent), s.Hover(s.TextColor(accentHover))).
			Children(func() {
				ui.Text("iioio.com").Style(s.FontSize(13), s.FontWeight(500))
				ui.Icon(lucide.ArrowUpRight()).Style(s.FontSize(14))
			}).OnClick(func() {
			if err := mygo.Shell.OpenExternal(sourceURL); err != nil {
				a.report(fmt.Errorf("无法打开来源页面：%w", err))
			}
		})
	})
}

func (a *studio) header() {
	ui.Row().Style(s.Height(66), s.Shrink(0), s.PaddingX(22), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Box().Style(s.Size(35)).Draw(drawMark)
		ui.Text("CircosHeat").Style(s.FontSize(21), s.LetterSpacing(-0.65), s.FontWeight(700))
		ui.Box().Style(s.Width(1), s.Height(17), s.MarginX(4), s.Background(border))
		ui.Text("环形热图").Style(s.FontSize(14), s.TextColor(secondary))
		spacer()
		button(lucide.FlaskConical(), "载入示例", false).Disabled(a.locked).OnClick(func() { a.open("") })
		button(lucide.Download(), "导出 PDF", true).Disabled(a.locked).OnClick(a.export)
	})
}

func (a *studio) sourcePanel() {
	ui.Column().Style(s.Gap(14)).Children(func() {
		heading(lucide.FileSpreadsheet(), "数据源")
		over := ui.NewSignal(false)
		ui.ButtonBase().Label("导入 CSV").Disabled(a.locked).
			Style(interactive, center, s.Direction(s.Vertical), s.Gap(5), s.Padding(15, 6),
				s.Radius(10), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(border),
				s.Background(colors("#fafafa", "#151517")), s.Hover(s.BorderColor(accent)),
				s.Dynamic(func() s.Attr {
					if over.Get() {
						return s.Of(s.BorderColor(accent), s.Background(tint))
					}
					return s.Attr{}
				})).
			OnClick(a.pickCSV).OnFileDragOver(over.Set).OnFileDrop(func(files []string) {
			over.Set(false)
			if len(files) == 0 {
				return
			}
			if !strings.EqualFold(filepath.Ext(files[0]), ".csv") {
				a.report(fmt.Errorf("请选择 CSV 文件。"))
				return
			}
			a.open(files[0])
		}).Children(func() {
			ui.Icon(lucide.CloudUpload()).Style(s.FontSize(24), s.TextColor(accent))
			ui.Text("点击选择或拖入 CSV").Style(s.FontSize(14), s.FontWeight(500))
			ui.Text("首列为行名，至少 2 列数值").Style(s.FontSize(12), s.TextColor(muted))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Box().Style(s.Size(36), s.Radius(9), center, s.Background(tint)).Children(func() {
				ui.Icon(lucide.FileChartColumn()).Style(s.FontSize(18), s.TextColor(accent))
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(a.fileName).Style(s.SingleLine(true), s.FontWeight(600)).Tooltip(func() string { return a.doc.Get().Source })
				ui.Text(func() string {
					rows, cols := a.doc.Get().Dimensions()
					return fmt.Sprintf("%d 行  ×  %d 列", rows, cols)
				}).Style(s.FontSize(12), s.TextColor(muted))
			})
			ui.Show(func() bool { return a.doc.Get().Source == "" }, func() {
				ui.Text("示例").Style(s.FontSize(12), s.TextColor(accent), s.Background(tint), s.Radius(5), s.Padding(3, 7))
			}, func() {
				iconButton(lucide.RefreshCcw(), "重新读取 CSV").Disabled(a.locked).OnClick(func() { a.open(a.doc.Peek().Source) })
			})
		})
	})
}

func (a *studio) settingsPanel() {
	gap, size := ui.NewSignal(a.options.Gap), ui.NewSignal(a.options.LabelSize)
	tree, legend := ui.NewSignal(a.options.Tree), ui.NewSignal(a.options.Legend)
	ui.Watch(func() heatmap.Settings {
		return heatmap.Settings{Gap: gap.Get(), LabelSize: size.Get(), Tree: tree.Get(), Legend: legend.Get()}
	}, func(next, _ heatmap.Settings) {
		if next == a.options {
			return
		}
		chart, err := a.doc.Peek().Layout(next)
		if err != nil {
			a.report(err)
			return
		}
		a.options = next
		a.chart.Set(chart)
		a.status.Set(notice{})
	})
	ui.Column().Style(s.Gap(14)).Children(func() {
		ui.Row().Style(s.Height(24), s.Align(s.Center)).Children(func() {
			heading(lucide.SlidersHorizontal(), "绘图设置")
			spacer()
			iconButton(lucide.RotateCcw(), "恢复默认设置").Disabled(a.locked).OnClick(func() {
				d := heatmap.Defaults()
				gap.Set(d.Gap)
				size.Set(d.LabelSize)
				tree.Set(d.Tree)
				legend.Set(d.Legend)
			})
		})
		slider("缺口角度", "°", gap, 15, 90, a.locked)
		slider("列名字号上限", " pt", size, 5, 12, a.locked)
		ui.Show(func() bool { return a.doc.Get().Groups() > 0 }, func() {
			toggle("显示聚类树", tree, a.locked)
		}, func() {
			ui.Text("无可区分的行，已隐藏聚类树").Style(s.FontSize(12), s.TextColor(muted))
		})
		toggle("显示图例", legend, a.locked)
	})
}

func (a *studio) toolbar() {
	zoom := a.view.percent
	ui.Row().Style(s.Height(50), s.Shrink(0), s.PaddingX(18), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text("预览").Style(s.FontWeight(600))
		ui.Text("8 × 8 英寸").Style(s.FontSize(12), s.MarginX(6), s.TextColor(muted))
		spacer()
		ui.Text(func() string {
			if zoom.Get() > 100 {
				return "滚轮缩放 · 拖动平移"
			}
			return "滚轮缩放"
		}).Style(s.FontSize(12), s.TextColor(muted), s.MarginX(10), s.SingleLine(true))
		iconButton(lucide.Minus(), "缩小").Disabled(func() bool { return zoom.Get() <= minZoom }).OnClick(func() { a.view.zoom(-zoomStep) })
		ui.Textf("%d%%", zoom).Style(s.FontSize(13), s.FontFeatures("tnum"), s.Width(48), s.TextAlign(s.Center))
		iconButton(lucide.Plus(), "放大").Disabled(func() bool { return zoom.Get() >= maxZoom }).OnClick(func() { a.view.zoom(zoomStep) })
		ui.Box().Style(s.Width(1), s.Height(16), s.Background(border), s.MarginX(4))
		iconButton(lucide.Scan(), "适应窗口").OnClick(a.view.reset)
	})
}

func (a *studio) statusBar() {
	ui.Row().Style(s.Height(38), s.Shrink(0), s.PaddingX(20), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Dynamic(func() {
			state := a.status.Get()
			msg, ink, icon := "已就绪", colors("#00a03f", "#80c933"), lucide.CircleCheck()
			switch {
			case a.locked():
				msg, ink, icon = a.busy.Get(), accent, lucide.Clock()
			case state.failed:
				msg, ink, icon = state.message, colors("#f35837", "#e95350"), lucide.CircleAlert()
			case state.saved != "":
				msg = state.message
			}
			ui.Icon(icon).Style(s.FontSize(15), s.TextColor(ink))
			ui.Text(msg).Style(s.SingleLine(true), s.FontSize(12), s.MinWidth(0), s.Shrink(1), s.TextColor(ink)).Tooltip(msg)
			if state.saved != "" {
				ui.ButtonBase().Style(interactive, s.TextColor(accent), s.FontSize(12)).Children(func() {
					ui.Text("在文件夹中显示")
				}).OnClick(func() { mygo.Shell.ShowItemInFolder(state.saved) })
			}
			spacer()
			if !state.failed && state.saved == "" {
				summary := "按行标准化   ·   按 CSV 行序显示"
				if groups := a.doc.Get().Groups(); groups > 0 {
					summary = fmt.Sprintf("按行标准化   ·   欧氏距离   ·   完全链接   ·   %d 组", groups)
				}
				ui.Text(summary).Style(s.FontSize(12), s.TextColor(muted))
			}
		})
	})
}
