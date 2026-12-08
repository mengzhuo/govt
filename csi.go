package govt

import "fmt"

func paramInt(p *CSIParams, i, def int) int {
	if i < 0 || i >= p.N {
		return def
	}
	return int(p.V[i])
}

func paramCountZero(p *CSIParams, i int) int {
	return int(p.Get(i, 1))
}

func paramCount(p *CSIParams, i int) int {
	n := paramInt(p, i, 1)
	if n < 1 {
		n = 1
	}
	return n
}

// CSI implements Handler.
func hasIntermediate(ii []byte, b byte) bool {
	for _, c := range ii {
		if c == b {
			return true
		}
	}
	return false
}

func (t *Terminal) CSI(p *CSIParams, intermediates []byte, final byte) {
	s := t.screen
	priv := byte(0)
	var hasDollar, hasSpace, hasBang bool
	for _, b := range intermediates {
		switch b {
		case '?', '>', '<', '=':
			if priv == 0 {
				priv = b
			}
		case '$':
			hasDollar = true
		case ' ':
			hasSpace = true
		case '!':
			hasBang = true
		}
	}

	// Colon sub-parameters are only meaningful for SGR; like Ghostty,
	// drop other colon-separated commands instead of misinterpreting them.
	if final != 'm' && p.Sep != 0 {
		return
	}

	switch final {
	case 'm':
		if priv == '>' && p.N > 0 && int(p.V[0]) == 4 {
			level := 0
			if p.N > 1 {
				level = int(p.V[1])
			}
			if level < 0 {
				level = 0
			}
			if level > 2 {
				level = 2
			}
			t.modifyOtherKeys = uint8(level)
			t.touch()
			return
		}
		if priv == '?' && p.N > 0 && int(p.V[0]) == 4 {
			t.respond(fmt.Sprintf("\x1b[>4;%dm", t.modifyOtherKeys))
			return
		}
		t.sgr(p)
		return
	case 'h', 'l':
		on := final == 'h'
		for i := 0; i < p.N; i++ {
			mode := int(p.V[i])
			if priv == '?' {
				t.setDECMode(mode, on)
			} else {
				t.setANSIMode(mode, on)
			}
		}
		return
	case 'p':
		if hasDollar && (priv == '?' || priv == 0) {
			t.reportMode(priv, paramInt(p, 0, 0))
			return
		}
		if hasBang {
			t.softReset()
			return
		}
		return
	case 'q':
		if hasSpace {
			t.setCursorStyle(paramInt(p, 0, 0))
			return
		}
		if hasIntermediate(intermediates, '"') {
			if paramInt(p, 0, 0) == 1 {
				t.SetProtectedMode(ProtectedISO)
			} else {
				t.SetProtectedMode(ProtectedOff)
			}
			return
		}
		if priv == '>' {
			if !t.suppressXTVERSION {
				t.respond("\x1bP>|govt " + Version + "\x1b\\")
			}
			return
		}
		return
	case 'c':
		switch priv {
		case '>':
			t.respond(DASecondary{}.Encode())
			return
		case '=':
			t.respond(DATertiary{}.Encode())
			return
		}
		t.respondDA1()
		return
	case 'n':
		t.deviceStatusReport(priv, paramInt(p, 0, 0))
		return
	case 'r':
		t.setScrollRegion(p)
		return
	case 's':
		if t.decMode(69) && p.N > 0 {
			t.setLeftRightMargins(p)
			return
		}
		s.saveCursor(t.decMode(6))
		return
	case 'u':
		if priv == '>' || priv == '=' {
			flags := paramInt(p, 0, 0)
			mode := 1
			if priv == '=' {
				mode = paramInt(p, 1, 1)
			}
			t.setKittyKeyboard(flags, mode)
			return
		}
		if priv == '?' {
			t.respond(fmt.Sprintf("\x1b[?%du", t.kittyKeyboard))
			return
		}
		if origin, ok := s.restoreCursor(); ok {
			t.decModes[6] = origin
		}
		return
	case 't':
		t.windowOp(p)
		return
	case 'x':
		t.respond("\x1b[2;1;1;112;112;1;0x")
		return
	case 'g':
		t.tabClear(paramInt(p, 0, 0))
		return
	case 'b':
		t.repeatLast(paramCount(p, 0))
		return
	}

	switch final {
	case 'A':
		n := paramCount(p, 0)
		y := s.cursor.Y - n
		limit := 0
		if s.cursor.Y >= s.top {
			limit = s.top
		}
		if y < limit {
			y = limit
		}
		s.setCursor(s.cursor.X, y)
	case 'B':
		n := paramCount(p, 0)
		y := s.cursor.Y + n
		limit := s.rows - 1
		if s.cursor.Y <= s.bottom {
			limit = s.bottom
		}
		if y > limit {
			y = limit
		}
		s.setCursor(s.cursor.X, y)
	case 'C':
		n := paramCount(p, 0)
		x := s.cursor.X + n
		limit := s.cols - 1
		if t.decMode(69) && s.cursor.X >= s.left && s.cursor.X <= s.right {
			limit = s.right
		}
		if x > limit {
			x = limit
		}
		s.setCursor(x, s.cursor.Y)
	case 'D':
		t.cursorBack(paramCount(p, 0))
		return
	case 'E':
		n := paramCount(p, 0)
		y := s.cursor.Y + n
		if y > s.bottom {
			y = s.bottom
		}
		if y >= s.rows {
			y = s.rows - 1
		}
		s.setCursor(0, y)
	case 'F':
		n := paramCount(p, 0)
		y := s.cursor.Y - n
		if y < s.top {
			y = s.top
		}
		if y < 0 {
			y = 0
		}
		s.setCursor(0, y)
	case 'G', 0x60:
		x := paramCount(p, 0) - 1
		maxX := s.cols - 1
		if t.decMode(6) {
			x += s.left
			maxX = s.right
		}
		if x > maxX {
			x = maxX
		}
		s.setCursor(x, s.cursor.Y)
	case 'H', 'f':
		t.cursorPosition(p)
	case 'I':
		s.tabForward(paramCount(p, 0), t.tabs)
	case 'Z':
		limit := 0
		if t.decMode(6) {
			limit = s.left
		}
		s.tabBackward(paramCount(p, 0), t.tabs, limit)
	case 'J':
		s.eraseDisplay(paramInt(p, 0, 0), s.eraseStyle())
	case 'K':
		s.eraseLine(paramInt(p, 0, 0), s.eraseStyle())
	case 'L':
		s.insertLines(paramCountZero(p, 0))
	case 'M':
		s.deleteLines(paramCountZero(p, 0))
	case 'P':
		s.deleteChars(paramCountZero(p, 0))
	case '@':
		s.insertChars(paramCountZero(p, 0))
	case 'X':
		s.eraseChars(paramCountZero(p, 0))
	case 'S':
		s.scrollUp(paramCount(p, 0))
	case 'T':
		s.scrollDown(paramCount(p, 0))
	case 'd':
		y := paramCount(p, 0) - 1
		maxY := s.rows - 1
		if t.decMode(6) {
			y += s.top
			maxY = s.bottom
		}
		if y > maxY {
			y = maxY
		}
		s.setCursor(s.cursor.X, y)
	case 'e':
		n := paramCount(p, 0)
		y := s.cursor.Y + n
		if y > s.bottom {
			y = s.bottom
		}
		if y >= s.rows {
			y = s.rows - 1
		}
		s.setCursor(s.cursor.X, y)
	case 'a':
		x := s.cursor.X + paramCount(p, 0)
		if x >= s.cols {
			x = s.cols - 1
		}
		s.setCursor(x, s.cursor.Y)
	}
}

func (t *Terminal) cursorPosition(p *CSIParams) {
	s := t.screen
	row := paramInt(p, 0, 1)
	col := paramInt(p, 1, 1)
	if row < 1 {
		row = 1
	}
	if col < 1 {
		col = 1
	}
	y := row - 1
	x := col - 1
	maxY := s.rows - 1
	maxX := s.cols - 1
	if t.decMode(6) {
		y += s.top
		x += s.left
		maxY = s.bottom
		maxX = s.right
	}
	if y > maxY {
		y = maxY
	}
	if x > maxX {
		x = maxX
	}
	s.setCursor(x, y)
}

func (t *Terminal) setScrollRegion(p *CSIParams) {
	s := t.screen
	top := paramInt(p, 0, 1)
	bottom := paramInt(p, 1, s.rows)
	if bottom <= 0 || bottom > s.rows {
		bottom = s.rows
	}
	if top < 1 {
		top = 1
	}
	if top >= bottom {
		return
	}
	if s.setMargins(top-1, bottom-1) {
		if t.decMode(6) {
			s.setCursor(s.left, s.top)
		} else {
			s.setCursor(0, 0)
		}
	}
}

func (t *Terminal) setLeftRightMargins(p *CSIParams) {
	s := t.screen
	left := paramInt(p, 0, 1)
	right := paramInt(p, 1, s.cols)
	if left < 1 || right > s.cols || left >= right {
		return
	}
	if s.setLeftRightMargins(left-1, right-1) {
		s.setCursor(s.left, s.top)
	}
}

func (t *Terminal) reportMode(priv byte, mode int) {
	state := 0
	if priv == '?' && mode == 117 {
		t.respond(fmt.Sprintf("\x1b[?%d;4$y", mode))
		return
	}
	if priv != '?' && permanentANSI(mode) {
		t.respond(fmt.Sprintf("\x1b[%d;4$y", mode))
		return
	}
	if priv == '?' {
		if _, ok := t.decModes[mode]; ok {
			if t.decModes[mode] {
				state = 1
			} else {
				state = 2
			}
		}
		t.respond(fmt.Sprintf("\x1b[?%d;%d$y", mode, state))
		return
	}
	if _, ok := t.ansiModes[mode]; ok {
		if t.ansiModes[mode] {
			state = 1
		} else {
			state = 2
		}
	}
	t.respond(fmt.Sprintf("\x1b[%d;%d$y", mode, state))
}

func permanentANSI(mode int) bool {
	switch mode {
	case 1, 5, 7, 10, 11, 13, 14, 15, 16, 17, 18, 19:
		return true
	}
	return false
}

func (t *Terminal) deviceStatusReport(priv byte, n int) {
	s := t.screen
	if priv == '?' {
		switch n {
		case 6:
			t.respond(fmt.Sprintf("\x1b[?%d;%dR", s.cursor.Y+1, s.cursor.X+1))
		case 996:
			t.respond(encodeColorSchemeReport(t.colorScheme))
		case 998:
			v := VisibilityPotentiallyVisible
			if !t.visible {
				v = VisibilityNotVisible
			}
			t.respond(encodeVisibilityReport(v))
		}
		return
	}
	switch n {
	case 5:
		t.respond("\x1b[0n")
	case 6:
		t.respond(fmt.Sprintf("\x1b[%d;%dR", s.cursor.Y+1, s.cursor.X+1))
	}
}

func (t *Terminal) setCursorStyle(n int) {
	s := t.screen
	switch n {
	case 0:
		s.cursor.Style, s.cursor.Blink = s.defaultCursorStyle, s.defaultCursorBlink
		s.cursorDefault = true
	case 1:
		s.cursor.Style, s.cursor.Blink = CursorBlock, true
	case 2:
		s.cursorDefault = false
		s.cursor.Style, s.cursor.Blink = CursorBlock, false
	case 3:
		s.cursorDefault = false
		s.cursor.Style, s.cursor.Blink = CursorUnderline, true
	case 4:
		s.cursorDefault = false
		s.cursor.Style, s.cursor.Blink = CursorUnderline, false
	case 5:
		s.cursorDefault = false
		s.cursor.Style, s.cursor.Blink = CursorBar, true
	case 6:
		s.cursorDefault = false
		s.cursor.Style, s.cursor.Blink = CursorBar, false
	}
}

func (t *Terminal) tabClear(mode int) {
	switch mode {
	case 0:
		t.tabs.Unset(t.screen.cursor.X)
	case 3:
		t.tabs.Clear()
	}
}

func (t *Terminal) repeatLast(n int) {
	if t.screen.lastRune == 0 || n < 1 {
		return
	}
	opt := printOptions{
		autowrap: t.decMode(7),
		insert:   t.ansiMode(4),
		link:     t.activeLink,
		grapheme: t.decMode(2027),
	}
	for i := 0; i < n && i < 65535; i++ {
		t.screen.print(t.screen.lastRune, opt)
	}
}

func (t *Terminal) windowOp(p *CSIParams) {
	op := paramInt(p, 0, 0)
	switch op {
	case 11:
		t.respond("\x1b[1t")
	case 18:
		t.respond(fmt.Sprintf("\x1b[8;%d;%dt", t.rows, t.cols))
	case 19:
		t.respond(fmt.Sprintf("\x1b[9;%d;%dt", t.rows, t.cols))
	case 22:
		t.titleStack = append(t.titleStack, t.title)
	case 23:
		if n := len(t.titleStack); n > 0 {
			t.setTitle(t.titleStack[n-1])
			t.titleStack = t.titleStack[:n-1]
		}
	}
}
