package govt

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// DCS implements Handler, starting a DCS string.
func (t *Terminal) lockedDCS(p *CSIParams, intermediates []byte, final byte) {
	t.dcsParams = *p
	t.dcsInterm = append(t.dcsInterm[:0], intermediates...)
	t.dcsFinal = final
	t.dcsBuf = t.dcsBuf[:0]
}

// DCSData collects DCS payload bytes.
func (t *Terminal) lockedDCSData(b byte) {
	if len(t.dcsBuf) < maxStringLength {
		t.dcsBuf = append(t.dcsBuf, b)
	}
}

// DCSEnd handles a completed DCS string.
func (t *Terminal) lockedDCSEnd() {
	if len(t.dcsInterm) == 1 {
		switch t.dcsInterm[0] {
		case '$':
			if t.dcsFinal == 'q' {
				t.decrqss(string(t.dcsBuf))
			}
		case '+':
			if t.dcsFinal == 'q' {
				t.xtgettcap(string(t.dcsBuf))
			}
		}
	}
	t.dcsBuf = t.dcsBuf[:0]
}

func (t *Terminal) decrqss(request string) {
	s := t.screen
	var reply string
	switch request {
	case "m":
		reply = sgrString(s.pen)
	case "r":
		reply = fmt.Sprintf("%d;%dr", s.top+1, s.bottom+1)
	case " q":
		n := 1
		switch s.cursor.Style {
		case CursorBlock:
			if s.cursor.Blink {
				n = 1
			} else {
				n = 2
			}
		case CursorUnderline:
			if s.cursor.Blink {
				n = 3
			} else {
				n = 4
			}
		case CursorBar:
			if s.cursor.Blink {
				n = 5
			} else {
				n = 6
			}
		}
		reply = fmt.Sprintf("%d q", n)
	case "s":
		if !t.decMode(69) {
			t.respond("\x1bP0$r\x1b\\")
			return
		}
		reply = fmt.Sprintf("%d;%ds", s.left+1, s.right+1)
	default:
		t.respond("\x1bP0$r\x1b\\")
		return
	}
	t.respond("\x1bP1$r" + reply + "\x1b\\")
}

func xtgettcapValue(name string) (string, bool) {
	switch name {
	case "TN":
		return "govt", true
	case "Co":
		return "256", true
	case "RGB":
		return "8/8/8", true
	case "Smulx":
		return "1", true
	case "Setulc":
		return "1", true
	case "Su":
		return "1", true
	case "Tc":
		return "1", true
	}
	return "", false
}

func (t *Terminal) xtgettcap(payload string) {
	if payload == "" {
		return
	}
	for _, nameHex := range strings.Split(payload, ";") {
		nameHex = strings.ToUpper(nameHex)
		raw, err := hex.DecodeString(nameHex)
		if err != nil {
			t.respond("\x1bP0+r" + nameHex + "\x1b\\")
			continue
		}
		name := string(raw)
		if val, ok := xtgettcapValue(name); ok {
			t.respond("\x1bP1+r" + nameHex + "=" + strings.ToUpper(hex.EncodeToString([]byte(val))) + "\x1b\\")
		} else {
			t.respond("\x1bP0+r" + nameHex + "\x1b\\")
		}
	}
}
