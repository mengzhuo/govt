# vt — 纯 Go 的 VT 终端内核

[![CI](https://github.com/mengzhuo/vt/actions/workflows/ci.yml/badge.svg)](https://github.com/mengzhuo/vt/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mengzhuo/vt.svg)](https://pkg.go.dev/github.com/mengzhuo/vt)
[![codecov](https://codecov.io/gh/mengzhuo/vt/graph/badge.svg)](https://app.codecov.io/gh/mengzhuo/vt)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

[English](README.md) | **简体中文**

vt 是一个可嵌入的 VT 终端仿真内核，面向终端库和渲染器。它解析 PTY 输出，
维护屏幕、滚动区、光标、样式和模式状态，并以 Cell 网格暴露结果。

本项目是 DEC/xterm 行为模型的独立实现，不包含、也不链接 Ghostty（Zig）代码。

## 功能

- 纯 Go：只依赖标准库，无 cgo，无第三方依赖。
- 分层设计：Parser、Terminal、Screen 可整体嵌入，也可单独使用 Parser。
- 屏幕模型：主屏/备屏、scrollback、DECSTBM 边距、resize reflow、宽字符、
  组合字符、插入/删除/擦除、制表位、自动换行、origin mode。
- 协议覆盖：CSI、OSC、DCS、SOS、PM、APC、C0/C1、UTF-8、SGR、鼠标模式、
  bracketed paste、超链接、剪贴板、终端查询。
- 独立 color 子包：调色板、颜色解析、RGBA 填充与 alpha 合成。
- amd64/arm64 SIMD 加速，并提供纯 Go 回退；SVE 通过 Go SIMD 实验启用。
- 汇编集中在 internal/ascii、color、internal/cpu 子包，根包保持纯 Go。

## 安装

~~~sh
go get github.com/mengzhuo/vt@latest
~~~

要求 Go 1.27 或更高版本。

## 快速开始

~~~go
package main

import (
	"fmt"

	"github.com/mengzhuo/vt"
)

func main() {
	term := vt.New(vt.Options{Cols: 80, Rows: 24, MaxScrollback: 2000})
	_, _ = term.WriteString("hello \x1b[1;31mworld\x1b[0m\r\n")
	fmt.Println(term.Screen().Line(0))
}
~~~

更多内容见 [API 文档](https://pkg.go.dev/github.com/mengzhuo/vt) 和
[示例](example_test.go)。

## 包结构

| 包 | 用途 |
| --- | --- |
| github.com/mengzhuo/vt | Parser、终端状态、屏幕模型、样式与模式 |
| github.com/mengzhuo/vt/color | 调色板、颜色解析、RGBA 与合成 |
| github.com/mengzhuo/vt/cmd/vtplay | 演示命令：文本、ANSI、HTML 快照 |

## 平台支持

| 架构 | 实现 |
| --- | --- |
| amd64 | AVX2 → SSE2 → 纯 Go |
| arm64 | 默认 NEON；GOEXPERIMENT=simd 时 SVE → NEON |
| riscv64 | 8 字节 SWAR ASCII 扫描、字级填充 |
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
| Parser ASCII | 约 31 GB/s（AVX2） |
| color.Fill | 约 63 GB/s（AVX2） |
| color.BlendOver | 约 17.5 GB/s（AVX2） |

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

当前语句覆盖率约 90%，CI 配置见
[.github/workflows/ci.yml](.github/workflows/ci.yml)。

## 参与贡献

欢迎提交 issue 和 PR。开发与 benchmark 约定见
[CONTRIBUTING.md](CONTRIBUTING.md)，行为准则见
[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)，安全问题请按
[SECURITY.md](SECURITY.md) 私下报告。

## License

MIT，见 [LICENSE](LICENSE)。
