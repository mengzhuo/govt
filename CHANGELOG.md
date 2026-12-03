# Changelog

All notable changes to this project are documented here.

## [Unreleased]

## [0.1.0] - 2026-12-03

### Added

- Pure-Go DEC ANSI parser with UTF-8, C0/C1, CSI, OSC, DCS, SOS, PM, and APC.
- Terminal screen model with alternate screen, scrollback, margins, reflow,
  graphemes, wide cells, SGR styles, and xterm modes.
- vt/color palette, parsing, RGBA, fill, and alpha blending helpers.
- amd64 AVX2/SSE2, arm64 NEON, and optional arm64 SVE kernels with runtime
  dispatch and pure-Go fallbacks.
- riscv64 word-at-a-time ASCII scan and RGBA fill.
- vtplay demo command with plain, ANSI, and HTML output.
- CI, tests, fuzz target, examples, and benchmarks.
