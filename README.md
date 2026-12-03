# vt — 纯 Go 的 VT 终端内核

[![CI](https://github.com/mengzhuo/vt/actions/workflows/ci.yml/badge.svg)](https://github.com/mengzhuo/vt/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mengzhuo/vt.svg)](https://pkg.go.dev/github.com/mengzhuo/vt)
[![Go Report Card](https://goreportcard.com/badge/github.com/mengzhuo/vt)](https://goreportcard.com/report/github.com/mengzhuo/vt)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

一个可嵌入的终端仿真模块：解析 PTY 输出、维护屏幕/滚动区/光标/样式/模式，并把结果以 Cell 网格暴露给渲染器。

- **纯 Go**：只依赖标准库，无 cgo，无第三方包。
- **独立实现**：借鉴 Ghostty 的终端分层与 DEC/xterm 行为，不复用、不包含 Ghostty（Zig）源码。
- **为复用而设计**：解析器、终端状态、屏幕模型三层解耦；既能整体嵌入终端库，也能单独使用 Parser。
- **颜色子包**：github.com/mengzhuo/vt/color 独立提供调色板、颜色解析、RGBA 与 amd64 SSE2/AVX2、arm64 NEON 加速的填充/合成（SVE Fill 在 GOEXPERIMENT=simd 构建下启用）。
- **面向渲染器**：Cell、Style、Color、Cursor、Margins、Scrollback 都是公开的只读视图。

> Ghostty 是 Zig 写的终端模拟器。本项目借用它的模块划分（Parser → Terminal/Screen）和终端行为约定，用 Go 重新实现核心 VT 能力；两者没有代码依赖。

## Overview (English)

vt is a pure-Go VT terminal emulator core for terminal libraries and
renderers. It parses DEC ANSI output, maintains screen/scrollback/cursor/style
state, and exposes the result as a Cell grid. It has no cgo and no third-party
dependencies.

- Parser, terminal state, and screen model are separate layers.
- Supports primary/alternate screens, reflow, grapheme clusters, margins,
  scrollback, SGR, OSC, DCS, mouse modes, and bracketed paste.
- SIMD kernels for amd64 (AVX2/SSE2), arm64 (NEON), optional arm64 SVE, and
  riscv64 word-at-a-time paths, all with pure-Go fallbacks.
- Includes a reusable color subpackage and a small vtplay demo command.

~~~sh
go get github.com/mengzhuo/vt@latest
~~~

API documentation: https://pkg.go.dev/github.com/mengzhuo/vt

要求 Go 1.27+（go.mod 已声明 go 1.27）。

## 功能

| 模块 | 已实现 |
| --- | --- |
| 解析器 | DEC ANSI 14 状态机、UTF-8 解码、C0/C1、CSI/OSC/DCS/SOS/PM/APC、CAN/SUB 取消、24 个参数、冒号子参数、非法序列恢复 |
| 屏幕 | 主屏/备屏、滚动区（DECSTBM）、左右边距与矩形滚动（DECLRMM/DECSLRM）、宽字符、组合字符、插入/删除/擦除、制表位、自动换行、origin mode |
| 滚动 | 主屏 scrollback、历史行访问、备屏隔离、CSI 3 J 清历史、滚动上限 |
| 重排 | 列数变化时主屏 reflow（可用 Options.DisableReflow 关闭），备屏保持裁剪语义 |
| 样式 | 粗体/暗色/斜体/闪烁/反显/隐藏/删除线/上划线、下划线样式（单/双/波浪/点/虚）、16/256/RGB 颜色、SGR 38/48/58 |
| 模式 | DECCKM、DECOM、DECAWM、DECTCEM、DECSCNM、47/1047/1048/1049、鼠标 9/1000/1002/1003/1005/1006/1015、2004、2026、2027 等 |
| 字符集 | ASCII、DEC Special Graphics、UK；G0-G3、SO/SI、SS2/SS3、ESC ( ) * + 指定 |
| OSC | 0/1/2 标题、4 调色板、7 工作目录、8 超链接、9 通知、52 剪贴板、104/110/111/112 重置、133 提示符标记、777 通知 |
| DCS | DECRQSS、XTGETTCAP；其余（sixel 等）安全忽略 |
| 应答 | DA1/DA2、DSR/CPR、DECRQM、DECRQSS、XTVERSION、窗口大小查询 |
| 其他 | DECALN、DECSTR、RIS、REP、保存/恢复光标、标签栈、暂停模式状态 |

## 安装

~~~sh
go get github.com/mengzhuo/vt@latest
~~~

## 快速开始

~~~go
package main

import (
	"fmt"
	"github.com/mengzhuo/vt"
)

func main() {
	term := vt.New(vt.Options{Cols: 80, Rows: 24, MaxScrollback: 2000})
	term.WriteString("hello \x1b[1;31mworld\x1b[0m\r\n")

	for y := 0; y < term.Screen().Rows(); y++ {
		fmt.Println(term.Screen().Line(y))
	}

	cell := term.Screen().Cell(6, 0)
	r, g, b := term.ResolveColor(cell.Style.FG)
	fmt.Println(cell.Style.Has(vt.AttrBold), r, g, b)
}
~~~

模块路径为 github.com/mengzhuo/vt，import 后包名为 vt。

## API 地图

### Terminal

- New(Options) / Write([]byte) / WriteString(string) / Resize(cols, rows)
- Screen() / Cell(x, y) / Cursor() / ScrollbackLen()
- DefaultForeground() / DefaultBackground() / CursorColor() / ResolveColor(Color)
- DECMode(int) / ANSIMode(int)：查询任意模式
- 输入侧模式：ApplicationCursorKeys()、ApplicationKeypad()、MouseTracking()、SGRMouse()、UTF8Mouse()、BracketedPaste()、FocusEvents()、KeyboardLocked()、NewlineMode()、InsertMode()
- SetCallbacks(Callbacks) / SetPalette / SetDefaultColors / SetResponseWriter
- Options.DisableReflow：关闭主屏重排；Callbacks.ResizeRequest：DECCOLM 等尺寸请求交给宿主
- TakeResponses()：未配置 ResponseWriter 时读取待回写字节
- PlainText()：可见屏幕纯文本
- Reset()：RIS

### Screen

- Cols() / Rows() / Cell(x, y) / Line(y) / RowWrapped(y)
- Cursor() / Margins() / Pen()
- ScrollbackLen() / ScrollbackLine(i) / ScrollbackCell(i, x)
- HistoryLen() / HistoryLine(i)：把 scrollback 与可见屏连成一条历史

### Cell、Style、Color

- Cell：Rune、Combining、Style、Link（OSC 8）、Wide/Cont（宽字符两格）
- Style：FG、BG、UnderlineColor、Attrs；Underline() 返回下划线样式；SGR() 生成 SGR 串
- Color：github.com/mengzhuo/vt/color.Color 的类型别名；ColorDefault、PaletteColor(i)、RGBColor(r, g, b)；IsDefault/IsPalette/IsRGB/RGB/PaletteIndex

### 单独使用 Parser

~~~go
type handler struct{ /* 实现 vt.Handler */ }

p := vt.NewParser(h)
p.WriteString("\x1b[1;31mhello\x1b[0m")
~~~

Handler 提供 Print/Execute/CSI/ESC/OSC/DCS/DCSData/DCSEnd/APC 回调；切片与参数指针只在回调期间有效。嵌入 BaseHandler 后只需实现关心的回调，Version 常量可用于诊断与 XTVERSION 应答。

## vt/color 子包

颜色值、256 色调色板与渲染侧 RGBA 操作独立在 github.com/mengzhuo/vt/color，不依赖终端核心：

~~~go
import "github.com/mengzhuo/vt/color"

c, ok := color.Parse("rgb:ff/00/80") // 也支持 #rrggbb 和基本 CSS 命名色
p := color.DefaultPalette()
fg := p.Get(196)

pixels := make([]color.RGBA, 4096)
color.Fill(pixels, color.RGBA{R: 0, G: 0, B: 0, A: 255})
color.BlendOver(pixels, color.RGBA{R: 255, G: 0, B: 0, A: 128})
~~~

Fill/BlendOver 在 amd64 上提供 AVX2（每批 8 像素）与 SSE2（每批 4 像素）内核；运行时用 CPUID/XGETBV 检测 AVX2，不可用时自动回退 SSE2。arm64 默认走 NEON（扫描 16 字节/批，Fill/Blend 4 像素/批）；用 GOEXPERIMENT=simd 构建时，SVE 可用则 ASCII 扫描与 Fill 走 SVE（运行时 prctl 检测并设置 VL），否则回退 NEON。其他架构或 **-tags purego** 时使用等价的纯 Go 实现。本机 amd64 benchmark：BlendOver 约 29x、Fill 约 8.9x 于标量版本。

## 嵌入到其他终端库

1. 创建 Terminal，把 PTY 读循环直接写给它：io.Copy(term, pty)。
2. 收到窗口尺寸变化时调用 term.Resize(cols, rows)。
3. 渲染循环遍历 Screen().Cell(x, y)；用 ResolveColor 解析 palette，用 Style.SGR() 或自行映射属性。
4. 处理键盘/鼠标时读取模式访问器，决定 CSI/SS3、鼠标协议、bracketed paste 等编码。
5. 把宿主事件接到 Callbacks；把 Terminal 的应答写回 PTY：

~~~go
term := vt.New(vt.Options{
	Cols: 80, Rows: 24,
	ResponseWriter: pty, // DA/DSR/DECRQSS 等应答
	Callbacks: vt.Callbacks{
		Title: func(s string) { /* 更新窗口标题 */ },
		Bell:  func() { /* 响铃 */ },
		Clipboard: func(sel string, data []byte) { /* OSC 52 写入 */ },
	},
})
~~~

Terminal 不开启内部 goroutine，也不做锁；通常由拥有 PTY 的单一循环驱动。需要并发访问时由宿主加锁。

## 命令行 demo

~~~sh
# 把一段含转义序列的日志渲染成最终屏幕
go run ./cmd/vtplay -cols 60 -rows 10 session.log

# include scrollback
go run ./cmd/vtplay -history session.log

# 原样输出 ANSI，直接在终端里看效果
printf '\033[31mred\033[0m and \033[1mbold\033[0m\n' | go run ./cmd/vtplay -ansi

# 生成 HTML 快照（包含颜色与滚动历史）
go run ./cmd/vtplay -html snapshot.html -history session.log
~~~

## 设计要点

- 解析与语义分离：Parser 只负责 DEC 状态机与参数收集，Terminal 实现 Handler 做终端语义；替换 Handler 即可复用解析器。
- 屏幕是直接网格：每行 Cell 切片，scrollback 保存被滚出的行；列数变化时主屏按 Row.Wrapped 重排（reflow），以旧视口首行为锚点并保证光标可见；备屏只裁剪。
- UTF-8 在 Parser 的 ground 状态解码；非法序列按字节回落到状态机，因此 C1 控制符和损坏数据不会破坏后续序列。
- ASCII 快路径：Parser 用 AVX2（32 字节）、SSE2/NEON（16 字节）或 SVE（可变长度）一次扫描可打印 ASCII，批量调用 Terminal.PrintASCII，跳过逐字节状态机与 UTF-8 检查。
- 宽字符占两格：前导格 Wide，后继格 Cont；擦除、删除字符、缩放都会修复半个宽字符。
- 颜色以 32 位打包（default/palette/RGB），Cell 只存索引，渲染时用 ResolveColor 展开。
- 滚动热路径复用行缓冲：被 scrollback 淘汰或滚出的行进入 spare，稳态滚动几乎不分配；默认背景擦除使用 clear()（runtime 向量化 memclr）。
- amd64/arm64 SIMD：ASCII 扫描、颜色填充与 uniform-alpha 合成提供 AVX2/SSE2/NEON 汇编内核；arm64 + GOEXPERIMENT=simd 还提供 SVE 扫描/Fill。内部 CPU 包用 CPUID/XGETBV 与 prctl 做运行时检测，带纯 Go 回退与逐像素/逐字节等价测试。

## 架构支持

| 架构 | 实现 |
| --- | --- |
| amd64 | AVX2（运行时 CPUID/XGETBV 检测）→ SSE2 → 纯 Go |
| arm64 | NEON（默认）→ 纯 Go；GOEXPERIMENT=simd 构建时 SVE（运行时 prctl 检测）→ NEON → 纯 Go |
| riscv64 | 8 字节 SWAR ASCII 扫描、64-bit RGBA 填充；Blend 标量 |
| 其他 | 纯 Go |

Go 1.27 的 SVE 汇编器需要 GOEXPERIMENT=simd 才接受 SVE 指令，因此 SVE 路径是显式 opt-in；默认 arm64 构建仍是 NEON。SVE 路径用 prctl(PR_SVE_GET_VL/SET_VL) 检测并设置向量长度，不可用时回退 NEON。

Go 1.27 的 RISC-V 汇编器已支持 RVV，但当前开发环境没有 riscv64 硬件或 QEMU，无法执行验证，因此没有加入未经验证的 RVV 内核；riscv64 先使用可测试的字级 SWAR 路径。后续可在真实 riscv64 上补充 RVV 扫描/合成。

## 性能

本机（Xeon Gold 6240，amd64）benchmark：

| 场景 | 结果 |
| --- | --- |
| Parser ASCII（AVX2 / purego） | 31.1 GB/s vs 1.7 GB/s，约 **18.6x** |
| ASCII 扫描（AVX2 / purego） | 36.0 GB/s vs 1.7 GB/s，约 **21x** |
| Terminal 纯文本（120x40，约 90KB） | 约 **75 MB/s**，12 allocs/op（行复用前 780） |
| color.BlendOver（AVX2 / 标量） | 17.5 GB/s vs 0.59 GB/s，约 **29x** |
| color.Fill（AVX2 / 标量） | 63 GB/s vs 7.1 GB/s，约 **8.9x** |

SSE2 回退仍明显快于纯 Go：ASCII 扫描 13.4 GB/s、BlendOver 8.5 GB/s、Fill 41.5 GB/s。

arm64 在 qemu-system-aarch64（TCG）下完成了全量测试；相对数字仅作路径可用性参考，不代表真机：NEON ASCII 扫描约 570 MB/s、SVE 约 300 MB/s；NEON Fill 约 5.0 GB/s、SVE Fill 约 0.68 GB/s。TCG 的 SVE 模拟很慢，真机需复测。SVE 目前覆盖 ASCII 扫描与 Fill；BlendOver 仍用 NEON。

~~~sh
go test -bench . ./...
go test -tags purego -bench . ./...   # 标量对照
GOEXPERIMENT=simd go test ./...      # arm64 SVE 路径
~~~

## 测试

CI 在 linux/windows/macos 上运行 `go test`、`-tags purego`、race、覆盖率、交叉编译和 fuzz smoke；配置见 [.github/workflows/ci.yml](.github/workflows/ci.yml)。

~~~sh
go test ./...
go test -run Example -v
go test -fuzz=FuzzTerminal -fuzztime=30s
go vet ./...
~~~

测试覆盖解析器状态与参数边界、SGR（含冒号扩展色）、OSC 全系列、DCS/DECRQSS、模式切换、滚动区、宽字符与组合字符、resize/reflow、历史与备屏隔离等。

当前覆盖率（go test -cover ./...）：**vt 库 89.5%**，**cmd/vtplay 93.2%**，**vt/color 98.5%**，合计 90.4%；约 226 个测试用例/子测试，另有 FuzzTerminal 持续模糊解析与终端状态。

## 边界与取舍

这些不是未完成项，而是分层边界：

- **属于宿主/渲染层**：选择、搜索、字体渲染、PTY 管理、滚轮视口。模块只维护终端状态和 Cell 网格。
- **属于输入方向**：kitty keyboard、modifyOtherKeys 等把按键编码成字节；本模块是输出解析器，只暴露输入层需要的模式。
- **属于可选图形协议**：kitty graphics、sixel、iTerm2 内联图片。它们有独立的图像/帧生命周期，适合单独包；核心 VT 只保证 APC/DCS 被安全跳过。
- **遗留且现代终端很少用**：DECDWL/DECDHL 双宽/双高行，不影响普通 TUI。
- **仍然简化**：grapheme clustering 覆盖组合字符、ZWJ、旗帜、肤色修饰和 keycap，但不是完整 UAX #29；DECCOLM 通过 Callbacks.ResizeRequest 通知宿主，由宿主决定是否调整窗口。
- reflow 只作用于主屏；备屏按现代终端习惯裁剪，应用收到 resize 后自行重绘。

Ghostty 本身还包含 GUI、渲染器、配置系统和输入协议栈；本模块对齐的是它 terminal 内核的状态与行为，而不是整个应用。

## 参考

- DEC ANSI 状态机：https://vt100.net/emu/dec_ansi_parser
- Ghostty（灵感来源，无代码依赖）：https://github.com/ghostty-org/ghostty
- xterm control sequences：https://invisible-island.net/xterm/ctlseqs/ctlseqs.html

## 参与贡献

欢迎提交 issue 和 PR。开发、测试、SIMD 验证和提交要求见 [CONTRIBUTING.md](CONTRIBUTING.md)；行为准则见 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)，安全问题请按 [SECURITY.md](SECURITY.md) 私下报告。

## License

MIT，见 LICENSE。
