# govt — 纯 Go 的 VT 终端内核

[![CI](https://github.com/mengzhuo/govt/actions/workflows/ci.yml/badge.svg)](https://github.com/mengzhuo/govt/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mengzhuo/govt.svg)](https://pkg.go.dev/github.com/mengzhuo/govt)
[![codecov](https://codecov.io/gh/mengzhuo/govt/graph/badge.svg)](https://app.codecov.io/gh/mengzhuo/govt)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

[English](README.md) | **简体中文**

govt 是一个可嵌入的 VT 终端仿真内核，面向终端库和渲染器。它解析 PTY 输出，
维护屏幕、滚动区、光标、样式和模式状态，并以 Cell 网格暴露结果。

本项目是 DEC/xterm 行为模型的独立实现，不包含、也不链接 Ghostty（Zig）代码。

## 功能

- 纯 Go：只依赖标准库，无 cgo，无第三方依赖。
- 分层设计：Parser、Terminal、Screen 可整体嵌入，也可单独使用 Parser。
- 屏幕模型：主屏/备屏、scrollback、DECSTBM 边距、resize reflow、宽字符、
  组合字符、插入/删除/擦除、制表位、自动换行、origin mode。
- 协议覆盖：CSI、OSC、DCS、SOS、PM、APC、C0/C1、UTF-8、SGR、鼠标模式、
  bracketed paste、超链接、剪贴板、终端查询。
- 键盘协议：传统 xterm、xterm modifyOtherKeys 和 Kitty keyboard，支持
  press/repeat/release、alternate key 与文本上报。
- 选择绑定 Revision 和逻辑 RowID，新输出、滚动和 reflow 后仍可解析。
- 渲染帧包含调色板、默认前景/背景、光标颜色和超链接 URI 表。
- Session 提供发送队列、合并重绘、进程退出码和 OnExit。
- 独立 color 子包：调色板、颜色解析、RGBA 填充与 alpha 合成。
- amd64/arm64 SIMD 加速，并提供纯 Go 回退；SVE 通过 Go SIMD 实验启用，amd64 还提供 AVX2 Cell 样式填充。
- pty/unix 提供 Linux PTY；pty/windows 提供 Windows ConPTY。
- 其他 Unix 平台仍是平台边界。
- 汇编集中在 internal/ascii、color、internal/cpu 子包，根包保持纯 Go。

## 并发

`Terminal` 及其 `Screen` 可安全并发使用。写方法获取独占锁，读方法共享读锁。
需要用多个读方法读取一致状态时，使用 `Terminal.WithReadView`（热路径可用
`AcquireReadView` / `Release`）；`render.Capture` 已走这条路径。`search.FindTerminal`
和选择 API 等基于接口的辅助函数可在 `WithReadView` 回调内接收该 `ReadView`，
让整次读取保持在同一个锁下。`Session` 继续负责整个会话及其重绘的串行化。

回调、`ResponseWriter` 与 `WithHistoryRow` 回调在持锁期间同步执行，不得重入
`Terminal` 或 `Screen`。`HistoryRowRef` 与 `Screen.Row` 返回借用存储，调用返回后
不受保护；需与写入方串行，或改用 `HistoryRow` / `WithHistoryRow`。

## 安装

~~~sh
go get github.com/mengzhuo/govt@latest
~~~

要求 Go 1.27 或更高版本。

## 快速开始

~~~go
package main

import (
	"fmt"

	"github.com/mengzhuo/govt"
)

func main() {
	term := govt.New(govt.Options{Cols: 80, Rows: 24, MaxScrollback: 2000})
	_, _ = term.WriteString("hello \x1b[1;31mworld\x1b[0m\r\n")
	fmt.Println(term.Screen().Line(0))
}
~~~

更多内容见 [API 文档](https://pkg.go.dev/github.com/mengzhuo/govt) 和
[示例](example_test.go)。

## 包结构

| 包 | 用途 |
| --- | --- |
| github.com/mengzhuo/govt | Parser、终端状态、屏幕模型、样式与模式 |
| github.com/mengzhuo/govt/mode | 核心与输入编码器共享的只读模式状态 |
| github.com/mengzhuo/govt/input | xterm、modifyOtherKeys、Kitty 键盘编码及鼠标/粘贴/焦点 |
| github.com/mengzhuo/govt/keybind | 键位 trigger/action 解析、序列与 chain |
| github.com/mengzhuo/govt/selection | 绑定 Revision/RowID 的单元格/词/行选择 |
| github.com/mengzhuo/govt/render | 带主题元数据的不可变帧、dirty 跟踪和超链接表 |
| github.com/mengzhuo/govt/search | 对渲染帧和终端历史做文本搜索 |
| github.com/mengzhuo/govt/session | 加锁、合并重绘、发送队列、OnExit 与进程退出 |
| github.com/mengzhuo/govt/pty | 支持 resize 与进程 wait 的 Transport 接口 |
| github.com/mengzhuo/govt/pty/unix | Linux PTY 实现 |
| github.com/mengzhuo/govt/pty/windows | Windows ConPTY 实现 |
| github.com/mengzhuo/govt/testkit | 可复用的字节样例和测试断言 |
| github.com/mengzhuo/govt/color | 调色板、颜色解析、RGBA 与合成 |
| github.com/mengzhuo/govt/cmd/govtplay | 演示命令：文本、ANSI、HTML 快照 |

## 核心接口

外围包不需要触碰私有字段，即可读取历史、判断快照是否过期并管理视口：

~~~go
term.HistoryLen()
term.HistoryCell(row, col)
term.HistoryRow(row)
term.Revision()
term.RowID(row)
term.SetDefaultCursor(govt.CursorBar, false)

term.ScrollBy(3)
term.ScrollToRow(0)
term.ScrollToBottom()
term.AtBottom()
~~~

`RowID` 标识逻辑行，滚动和 reflow 后保持不变；同一逻辑行折行后的多个物理行共享该 ID。

### 输入、选择、帧与 Session

~~~go
// 键盘协议。
term.KittyKeyboard()
term.ModifyOtherKeys()
key := input.KeyEvent{Rune: '2', ShiftedRune: '@', Mods: input.ModShift, Action: input.KeyPress}

// 稳定选择。
sel := selection.NewAt(term, selection.Point{Row: 4, Col: 2})
sel.ExtendAt(term, selection.Point{Row: 6, Col: 8})
sel.Stale(term) // 新输出后为 true；Text 仍按 RowID 解析
sel.Text(term)

// 帧元数据。
f := render.Capture(term)
f.Palette[f.Rows[0].Cells[0].Style.FG.PaletteIndex()]
f.DefaultFG
f.DefaultBG
f.CursorColor
f.Hyperlinks[f.Rows[0].Cells[0].Link]

// Session 生命周期。
s := session.New(term)
s.Attach(transport)
s.SendString("echo hello\r")
s.OnExit(func(e session.Exit) { /* e.Code */ })
s.Resize(120, 40)
exit := s.Wait()
s.Close()
~~~

可打印按键可以携带 `ShiftedRune` 或 `Text`；若宿主只提供物理键，则使用
US 布局的 Shift 回退表。

`session` 不导入 PTY 后端；`pty.Transport` 现在包含 `Wait() (int, error)`，
`pty/windows.Close` 会先给 ConPTY 一段短暂的优雅退出时间，再终止子进程。

`pty` 只定义 Transport 边界；`pty/unix` 实现 Linux PTY，`pty/windows` 实现
ConPTY；其他 Unix 目标在宿主实现前返回 `pty.ErrUnsupported`。

## 包边界

根包只负责解析器和终端状态。`mode` 是共享的小型只读状态包。`input` 只依赖
`mode`；`selection`、`render`、`search`、`session` 依赖 govt，
`search` 还依赖 `render`。`pty` 不依赖 govt 核心，`session` 不依赖 pty；
宿主应用负责组合这些包。

## 平台支持

| 架构 | 实现 |
| --- | --- |
| amd64 | AVX2 → SSE2 → 纯 Go |
| arm64 | 默认 NEON；GOEXPERIMENT=simd 时 SVE → NEON |
| riscv64 | 8 字节 SWAR ASCII 扫描、字级 RGBA/40 字节 cell 填充 |
| 其他 | 纯 Go |

构建方式：

~~~sh
go test ./...                          # 默认
go test -tags purego ./...             # 强制纯 Go
GOEXPERIMENT=simd go test ./...        # arm64 SVE
~~~

## 性能

Xeon Gold 6240 上的代表性 amd64 结果：

| 路径 | 吞吐 |
| --- | --- |
| ASCII 扫描 | 约 36 GB/s（AVX2） |
| Parser ASCII | 约 34 GB/s（AVX2） |
| color.Fill | 约 63 GB/s（AVX2） |
| Cell 样式填充 | 约 35.7 GB/s（AVX2），标量约 17.9 GB/s |
| Terminal 文本（120x40） | 约 500 MB/s |
| 彩色输出（每行 SGR） | 约 80 MB/s |
| 整行擦除负载 | 约 77 MB/s |
| 80k 行回滚，无字节上限 | 约 85 MB/s |
| 80k 行回滚，1 MiB 上限 | 约 75 MB/s |
| color.BlendOver | 约 17.5 GB/s（AVX2） |

riscv64（SpacemiT X100，Go 1.27，8 核）：

| 路径 | 吞吐 |
| --- | --- |
| ASCII 扫描（32B SWAR） | 约 4.9 GB/s |
| Parser ASCII | 约 4.9 GB/s |
| Terminal 文本（120x40） | 约 129 MB/s |
| Cell 样式填充（word 路径） | 约 17.3 GB/s（标量约 11.6） |
| color.Fill（word 路径） | 约 10.8 GB/s（标量约 2.4） |

本地运行 benchmark：

~~~sh
go test -bench . ./...
go test -tags purego -bench . ./...
~~~

## 测试

项目使用表驱动测试、SIMD 与标量对拍、示例、fuzz 目标，以及
linux/windows/macos CI 矩阵：

~~~sh
go test ./...
go test -tags purego ./...
go vet ./...
go test -run '^$' -fuzz=FuzzTerminal -fuzztime=30s
~~~

CI 每次运行都会上传语句覆盖率（含 parity 黑盒测试的 -coverpkg 归因），最新数值见 Codecov；
Windows CI 在 ConPTY 可用时还会运行 ConPTY 往返和 resize 测试，CI 配置见
[.github/workflows/ci.yml](.github/workflows/ci.yml)。

## 参与贡献

欢迎提交 issue 和 PR。开发与 benchmark 约定见
[CONTRIBUTING.md](CONTRIBUTING.md)，行为准则见
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)，安全问题请按
[SECURITY.md](SECURITY.md) 私下报告。

## License

MIT，见 [LICENSE](LICENSE)。
