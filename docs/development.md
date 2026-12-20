# 开发与测试

[返回使用说明](../README.md)

## 目录与职责

这是一个单入口的 Go 应用。根目录的 `main.go` 将示例 CSV 编入程序，并根据参数启动桌面界面或执行命令行导出。

| 路径 | 用途 |
| --- | --- |
| `main.go`、`export_test.go` | 程序入口、命令行参数、导出和文件保护测试 |
| [internal/desktop](../internal/desktop) | MyGo 窗口、Lobe MyGo 图标与控件适配、文件操作、预览交互和界面测试 |
| [internal/heatmap](../internal/heatmap) | CSV 解析、标准化、聚类、布局、PDF 生成和数值测试 |
| [internal/heatmap/assets](../internal/heatmap/assets) | 编入程序的颜色阈值、Helvetica 字宽、固定图例和 sRGB ICC 配置 |
| [assets](../assets) | Windows 应用图标源文件。根目录的 `icon_windows_amd64.syso` 是对应的图标资源，构建时由 Go 链接 |
| [examples](../examples) | 内置示例的原始数据和当前版本生成的 PDF |
| [testdata](../testdata) | 回归用 CSV、数值摘要、历史参考图和基准环境记录 |
| [docs/images](images) | 界面截图、示例 PDF 渲染图和缺口局部图 |
| `dist/` | 本地构建输出：Windows x64 可执行文件、第三方许可和发布包；已加入 `.gitignore`，发布产物上传到 Release 资产 |

`heatmap.Parse` 或 `heatmap.Open` 生成一份已完成聚类的 `Document`。修改角度、字号或显示选项时，`Document.Layout` 复用聚类结果，计算预览和 PDF 共用的 `Chart`。桌面端只在绘制时应用缩放、平移和裁剪。屏幕字体与抗锯齿效果可能和 PDF 阅读器略有差别。

## 界面依赖

[go.mod](../go.mod) 锁定 [MyGo v1.0.0-beta.14](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.14)。这个版本采用保留式界面。窗口挂载时构建控件，后续通过信号更新数据和状态。设置变化时，`ui.Watch` 触发布局计算。预览区通过 `Element.OnScroll`处理滚轮输入，图形或缩放比例改变时调用 `Repaint`。后台任务完成后，通过 `Context.Post` 将结果交给界面线程。

[Lobe MyGo 的固定版本](https://github.com/lobehub/lobe-mygo/blob/301314e8685532d0a8b8225930d120a20a6dd504/go.mod) 使用旧版 MyGo 接口。项目直接引用其中的 `pkg/lucide` 图标，在 [controls.go](../internal/desktop/controls.go) 和 [ui.go](../internal/desktop/ui.go) 中使用新版 MyGo 的控件基础类型适配原有按钮、滑块、开关和文件拖放。构建无需修改模块缓存。

## 本地构建

已在 Windows x64、Go 1.27.4 环境测试。首次构建需要下载 [go.mod](../go.mod) 中的依赖。界面使用 MyGo 的原生绘制模式，PDF 压缩使用 Go 标准库 `compress/zlib`。常规构建只需要 Go 工具链，运行时无需 WebView2 或外部 zlib。

在项目根目录打开 PowerShell，执行以下命令。

```powershell
$env:CGO_ENABLED = '0'
go mod download
go mod verify
go test ./...
go vet ./...
go build -trimpath -ldflags "-s -w -H=windowsgui" -o dist/CircosHeatGUI.exe .
go version -m dist/CircosHeatGUI.exe | Select-String "github.com/egoist/mygo"
```

最后一条命令检查 EXE 的实际依赖，输出应包含 `github.com/egoist/mygo v1.0.0-beta.14`。调试界面可直接运行 `go run .`。无参数时程序打开内置示例。示例和绘图资源均通过 `go:embed` 编入程序，更新资源后需要重新构建。

## 命令行导出

传入两个位置参数，依次为 CSV 输入路径和 PDF 输出路径。命令行使用默认设置，即缺口 30°、列名字号上限 7 磅、显示聚类树和图例。需要查看终端输出时，可以从源码运行。

```powershell
go run . examples/demo.csv demo-new.pdf
```

发布版是 Windows 图形程序。用 PowerShell 等待应用退出可以获得实际退出码。

```powershell
$p = Start-Process -FilePath '.\dist\CircosHeatGUI.exe' -ArgumentList '"examples/demo.csv" "demo-new.pdf"' -Wait -PassThru -WindowStyle Hidden
$p.ExitCode
```

退出码 0 表示导出成功，2 表示参数、读取、计算或写入失败。目标文件须使用 `.pdf` 扩展名。程序会在目标目录写入临时文件，再替换目标文件。命令行会覆盖已有的同名 PDF，请先检查路径。程序会阻止覆盖输入文件。

## 回归测试

在项目根目录执行 `go test -count=1 ./...` 可以跳过测试缓存，完整复测三部分。

- **数值与排版。** 内置示例和 [7 组补充输入](../testdata/cases) 覆盖标准化结果、聚类高度、行序、颜色和缺口标签对齐。测试使用 [reference.json](../testdata/reference.json) 中的摘要，基准来自 Windows x64 下的 R 4.5.2，详见[基准包版本](../testdata/reference/versions.txt)。小矩阵另测 1、2、3、7、14、15、16 行及标准化后相同行的情况。
- **PDF 与文件保护。** [导出测试](../export_test.go) 检查重复导出的确定性、失败时的文件保护，以及解压后的页面绘图指令和 ICC 配置与[对齐后的基准 PDF](../testdata/reference/demo-aligned.pdf) 是否一致。压缩器的变化可能改变 PDF 字节和大小。历史 [R 输出](../testdata/reference/demo-r.pdf) 仅供查阅，当前列名布局以对齐后的版本为准。
- **界面与交互。** [界面测试](../internal/desktop/ui_test.go) 使用 MyGo 的 UI 测试器，覆盖 CSV 拖放、设置恢复、来源标注、预览区滚轮与按钮缩放、放大后拖动以及画面裁剪。可对照 [75% 预览](images/preview-75.png) 和 [125% 预览](images/preview-125.png)。

如需重新生成界面截图，在测试前指定截图目录。生成的 `studio.png`、`zoom75.png`、`zoom125.png` 对应上文界面和两种缩放状态。`small.png` 用于检查小窗口下的错误提示。

```powershell
$env:CIRCOS_SCREENSHOTS = (New-Item -ItemType Directory -Path tmp/screenshots -Force).FullName
go test -count=1 -run '^TestStudio$' ./internal/desktop
Remove-Item Env:CIRCOS_SCREENSHOTS
```

## 更新发布包

确认测试通过后，用当前构建重新导出示例，再将程序、示例和 `dist/THIRD-PARTY-NOTICES.txt` 放入同一个 ZIP。`dist/` 只是本地构建目录，已加入 `.gitignore`，产物通过 Release 资产分发。更新依赖时一并核对许可声明。内嵌的 sRGB IEC61966-2.1 配置保留原始 Hewlett-Packard 版权信息。

```powershell
$p = Start-Process -FilePath '.\dist\CircosHeatGUI.exe' -ArgumentList '"examples/demo.csv" "examples/demo.pdf"' -Wait -PassThru -WindowStyle Hidden
if ($p.ExitCode -ne 0) { throw '示例 PDF 导出失败' }
$files = 'dist/CircosHeatGUI.exe', 'dist/THIRD-PARTY-NOTICES.txt', 'examples/demo.csv', 'examples/demo.pdf'
Compress-Archive -LiteralPath $files -DestinationPath dist/CircosHeatGUI-windows-amd64.zip -Force
```
