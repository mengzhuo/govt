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
| Tabstops | src/terminal/Tabstops.zig | 7/7 | aligned (allocator fault case skipped) |
| Screen | src/terminal/Screen.zig | 75/232 | in progress (+ rectangle selectionString) |
| Input mouse encoding | src/input/mouse_encode.zig | 18/24 | aligned (pixel/viewport/dedupe skipped) |
| Input paste | src/input/paste.zig | 9/14 | aligned (writer/error API cases skipped) |
| Input key remap | src/input/key_mods.zig | 22/22 | aligned |
| Terminal | src/terminal/Terminal.zig | 14/511 | in progress (resize + print/wrap + charset) |
| Terminal | src/terminal/Terminal.zig | 0 | pending |
| Selection | src/terminal/Selection.zig | 18/20 | aligned (2 mixed-width page cases skipped) |
| Input | src/input | 0 | pending |

## Parser notes

- Tests live in ghostty_parser_test.go.
- Ghostty's parsed OSC command assertions are expressed through the Terminal
  API because govt's Parser deliberately emits raw OSC payloads.
- Parser parameter overflow now drops the whole CSI/DCS command, matching
  Ghostty rather than dispatching a truncated parameter list.
