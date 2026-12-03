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
| Screen | src/terminal/Screen.zig | 232/232 | logical cases ported; page-level behavior still in progress |
| Input mouse encoding | src/input/mouse_encode.zig | 24/24 | aligned |
| Input paste | src/input/paste.zig | 14/14 | aligned |
| Input key remap | src/input/key_mods.zig | 22/22 | aligned |
| Terminal | src/terminal/Terminal.zig | 511/511 | logical cases ported; page-level behavior still in progress |
| Selection | src/terminal/Selection.zig | 20/20 | aligned (flat mixed-width; page model pending) |
| Input | src/input | 0 | pending |


## Known gaps (not full parity)

The counts above are logical test-case counts. They do **not** mean full
behavioral parity. The page/storage model is still absent, and these Ghostty
cases remain explicitly skipped:

- src/terminal/Screen.zig page model / mixed-width page tests
- ghostty_screen_style_test.go: style interning allocation failure
- ghostty_tabs_test.go: allocator fault injection
- ghostty_terminal_deletewide_test.go: wide char at final column split
- ghostty_terminal_delete_test.go: deleteLines wrap fixture
- ghostty_terminal_indexhistory_test.go: two index-region fixtures
- ghostty_terminal_insertmargins_test.go: insertLines both-margin fixture
- ghostty_dcs_test.go: tmux control mode

Still missing structurally:

- PageList / Pin / Node / serial and page capacity
- variable-width pages and cursorCell
- page-local style/hyperlink refs
- selection/scroll/clone across page boundaries
- real page-boundary tests for Terminal and Screen

No push happens until these are implemented and verified.

## Parser notes

- Tests live in ghostty_parser_test.go.
- Ghostty's parsed OSC command assertions are expressed through the Terminal
  API because govt's Parser deliberately emits raw OSC payloads.
- Parser parameter overflow now drops the whole CSI/DCS command, matching
  Ghostty rather than dispatching a truncated parameter list.
