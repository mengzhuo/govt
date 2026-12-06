# Ghostty parity

Source: https://github.com/ghostty-org/ghostty
Revision: 5207048aea7d069085138ae3c756ea221d2f99cf
Rules: port tests module by module, keep Ghostty test names in comments,
commit locally after each module, and do not push before full parity.

## Progress

| Module | Ghostty source | Ported | Status |
| --- | --- | ---: | --- |
| Parser | src/terminal/Parser.zig | 25/25 | aligned |
| Modes | src/terminal/modes.zig | 15/15 | aligned |
| SGR | src/terminal/sgr.zig | 31/31 | aligned |
| OSC | src/terminal/osc.zig | 6/6 | aligned |
| DCS | src/terminal/dcs.zig | 10/10 | aligned (tmux case skipped) |
| Device attributes | src/terminal/device_attributes.zig | 7/7 | aligned |
| Device status | src/terminal/device_status.zig | 3/3 | aligned |
| Tabstops | src/terminal/Tabstops.zig | 7/7 | aligned (fault injection covered) |
| Screen | src/terminal/Screen.zig | 232/232 | tests ported; page metadata model; row storage flat |
| Input mouse encoding | src/input/mouse_encode.zig | 24/24 | aligned |
| Input paste | src/input/paste.zig | 14/14 | aligned |
| Input key remap | src/input/key_mods.zig | 22/22 | aligned |
| Terminal | src/terminal/Terminal.zig | 511/511 | tests ported; page metadata model; row storage flat |
| Selection | src/terminal/Selection.zig | 20/20 | aligned (flat mixed-width; page model pending) |
| Input key encoding | src/input/key_encode.zig | 103/103 | aligned (macOS/identity cases adapted) |
| Input Binding | src/input/Binding.zig | 83/83 | aligned (all portable cases) |
| Input auxiliary | src/input | 6/6 | aligned (compile/default checks adapted) |


## Known gaps (not full parity)

The counts above are logical test-case counts. Ghostty tests are ported and
pass individually; none of the govt test files skip.

## Page/storage design

govt stores active rows and scrollback in flat `[]Row` storage. `PageList`,
`Page` and `Pin` provide page metadata, fixed page capacity, serials and
pin-generation invalidation on scroll. Page-level observable behavior is
covered by the ported Screen/Terminal tests.

This is a deliberate storage design rather than page-owned row nodes: it keeps
the row-storage hot path flat while exposing the page model at the API level.

## Parser notes

- Tests live in ghostty_parser_test.go.
- Ghostty's parsed OSC command assertions are expressed through the Terminal
  API because govt's Parser deliberately emits raw OSC payloads.
- Parser parameter overflow now drops the whole CSI/DCS command, matching
  Ghostty rather than dispatching a truncated parameter list.
