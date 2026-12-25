package govt

import (
	"unicode/utf8"
	"unsafe"
)

// State is a state of the DEC ANSI parser.
type State uint8

const (
	StateGround State = iota
	StateEscape
	StateEscapeIntermediate
	StateCSIEntry
	StateCSIParam
	StateCSIIntermediate
	StateCSIIgnore
	StateDCSEntry
	StateDCSParam
	StateDCSIntermediate
	StateDCSPassthrough
	StateDCSIgnore
	StateOSCString
	StateSOSPMAPCString
)

func (s State) String() string {
	switch s {
	case StateGround:
		return "ground"
	case StateEscape:
		return "escape"
	case StateEscapeIntermediate:
		return "escape_intermediate"
	case StateCSIEntry:
		return "csi_entry"
	case StateCSIParam:
		return "csi_param"
	case StateCSIIntermediate:
		return "csi_intermediate"
	case StateCSIIgnore:
		return "csi_ignore"
	case StateDCSEntry:
		return "dcs_entry"
	case StateDCSParam:
		return "dcs_param"
	case StateDCSIntermediate:
		return "dcs_intermediate"
	case StateDCSPassthrough:
		return "dcs_passthrough"
	case StateDCSIgnore:
		return "dcs_ignore"
	case StateOSCString:
		return "osc_string"
	case StateSOSPMAPCString:
		return "sos_pm_apc_string"
	default:
		return "unknown"
	}
}

// Handler receives the actions produced by the parser.
//
// Slice and pointer arguments are only valid for the duration of the call.
// Implementations that need to keep data must copy it.
type Handler interface {
	// Print draws a rune. The parser performs UTF-8 decoding, so r is a
	// complete code point.
	Print(r rune)
	// Execute runs a C0 or C1 control function.
	Execute(b byte)
	// CSI dispatches a control sequence. intermediates contains the
	// collected intermediate bytes (e.g. '?' or '$').
	CSI(params *CSIParams, intermediates []byte, final byte)
	// ESC dispatches an escape sequence.
	ESC(intermediates []byte, final byte)
	// OSC delivers a raw OSC payload (the bytes between OSC and the
	// terminator, excluding the terminator).
	OSC(data []byte)
	// DCS is called when a DCS string begins.
	DCS(params *CSIParams, intermediates []byte, final byte)
	// DCSData delivers one byte of DCS payload.
	DCSData(b byte)
	// DCSEnd is called when a DCS string ends.
	DCSEnd()
	// APCStart, APCData and APCEnd bracket SOS/PM/APC strings.
	APCStart()
	APCData(b byte)
	APCEnd()
}

type parserAction uint8

const (
	actNone parserAction = iota
	actIgnore
	actPrint
	actExecute
	actCollect
	actParam
	actCSIDispatch
	actESCDispatch
	actOSCPut
	actPut
	actAPCPut
)

// Version is the library version reported by XTVERSION.
const Version = "0.8.7"

// BaseHandler is a Handler whose methods do nothing. Embed it to implement
// only the callbacks you care about.
type BaseHandler struct{}

func (BaseHandler) Print(rune)                   {}
func (BaseHandler) Execute(byte)                 {}
func (BaseHandler) CSI(*CSIParams, []byte, byte) {}
func (BaseHandler) ESC([]byte, byte)             {}
func (BaseHandler) OSC([]byte)                   {}
func (BaseHandler) DCS(*CSIParams, []byte, byte) {}
func (BaseHandler) DCSData(byte)                 {}
func (BaseHandler) DCSEnd()                      {}
func (BaseHandler) APCStart()                    {}
func (BaseHandler) APCData(byte)                 {}
func (BaseHandler) APCEnd()                      {}

const maxIntermediates = 4

// maxStringLength bounds OSC/DCS payload buffering so a malicious or buggy
// stream without a terminator cannot grow memory without limit.
const maxStringLength = 1 << 20

// ASCIIHandler is an optional extension for Handler implementations that can
// consume a run of printable ASCII bytes at once. The parser batches printable
// ASCII runs and calls PrintASCII instead of one Print per byte.
type ASCIIHandler interface {
	PrintASCII(b []byte)
}

// Parser is a byte-oriented VT parser implementing the DEC ANSI state
// machine (https://vt100.net/emu/dec_ansi_parser) with UTF-8 input.
//
// Feed it with Write and receive callbacks through a Handler.
type Parser struct {
	h           Handler
	oscBuf      []byte
	params      CSIParams
	accN        int
	intermN     int
	maxOSC      int
	utf8N       int
	acc         uint16
	interm      [maxIntermediates]byte
	utf8Buf     [4]byte
	overflow    bool
	state       State
	oscOverflow bool
}

// NewParser returns a parser in the ground state delivering to h.
func NewParser(h Handler) *Parser {
	return &Parser{h: h, state: StateGround, maxOSC: maxStringLength}
}

// SetMaxOSC bounds the OSC payload retained by the parser. A payload over the
// limit is consumed but not dispatched.
func (p *Parser) SetMaxOSC(n int) {
	if n < 0 {
		n = 0
	}
	p.maxOSC = n
}

// State returns the current parser state.
func (p *Parser) State() State { return p.state }

// Reset returns the parser to its initial state.
func (p *Parser) Reset() {
	p.state = StateGround
	p.intermN = 0
	p.params.clear()
	p.acc = 0
	p.accN = 0
	p.overflow = false
	p.oscBuf = p.oscBuf[:0]
	p.oscOverflow = false
	p.utf8N = 0
}

// Write feeds bytes to the parser.
func (p *Parser) Write(data []byte) {
	for i := 0; i < len(data); {
		if p.state == StateGround && p.utf8N == 0 {
			if n := scanASCII(&data[i], len(data)-i); n > 0 {
				p.printASCII(data[i : i+n])
				i += n
				continue
			}
		}
		b := data[i]
		i++
		if p.utf8N > 0 {
			p.feedUTF8(b)
			continue
		}
		if p.state == StateGround && b >= 0x80 {
			p.feedUTF8(b)
			continue
		}
		p.next(b)
	}
}

func (p *Parser) printASCII(run []byte) {
	if h, ok := p.h.(ASCIIHandler); ok {
		h.PrintASCII(run)
		return
	}
	for _, b := range run {
		p.h.Print(rune(b))
	}
}

// WriteString is a convenience wrapper around Write.
func (p *Parser) WriteString(s string) {
	if len(s) == 0 {
		return
	}
	p.Write(unsafe.Slice(unsafe.StringData(s), len(s)))
}

// feedUTF8 accumulates a UTF-8 sequence in the ground state. A byte that
// cannot continue the sequence flushes the buffered bytes through the byte
// state machine, so C1 controls and stray bytes keep their DEC meaning.
func (p *Parser) feedUTF8(b byte) {
	if p.utf8N == 0 {
		if b < 0x80 {
			p.next(b)
			return
		}
		n := utf8SeqLen(b)
		if n == 0 {
			p.next(b)
			return
		}
		p.utf8Buf[0] = b
		p.utf8N = 1
		return
	}

	if b < 0x80 || b > 0xbf {
		p.flushUTF8()
		p.feedUTF8(b)
		return
	}

	p.utf8Buf[p.utf8N] = b
	p.utf8N++
	if p.utf8N < utf8SeqLen(p.utf8Buf[0]) {
		return
	}

	r, size := utf8.DecodeRune(p.utf8Buf[:p.utf8N])
	if r == utf8.RuneError && size <= 1 {
		p.flushUTF8()
		return
	}
	p.utf8N = 0
	p.h.Print(r)
}

func utf8SeqLen(b byte) int {
	switch {
	case b < 0x80:
		return 1
	case b >= 0xc2 && b <= 0xdf:
		return 2
	case b >= 0xe0 && b <= 0xef:
		return 3
	case b >= 0xf0 && b <= 0xf4:
		return 4
	default:
		return 0
	}
}

func (p *Parser) flushUTF8() {
	for i := 0; i < p.utf8N; i++ {
		p.next(p.utf8Buf[i])
	}
	p.utf8N = 0
}

func (p *Parser) next(c byte) {
	next, act := p.transition(c)
	if next != p.state {
		p.leaveState(c)
	}

	switch act {
	case actPrint:
		p.h.Print(rune(c))
	case actExecute:
		p.h.Execute(c)
	case actCollect:
		if p.intermN < maxIntermediates {
			p.interm[p.intermN] = c
			p.intermN++
		}
	case actParam:
		p.param(c)
	case actOSCPut:
		if len(p.oscBuf) >= p.maxOSC {
			p.oscOverflow = true
		} else {
			p.oscBuf = append(p.oscBuf, c)
		}
	case actPut:
		p.h.DCSData(c)
	case actAPCPut:
		p.h.APCData(c)
	case actCSIDispatch:
		p.finalizeParams()
		if p.overflow {
			p.overflow = false
		} else {
			p.h.CSI(&p.params, p.interm[:p.intermN], c)
		}
	case actESCDispatch:
		p.h.ESC(p.interm[:p.intermN], c)
	}

	if next != p.state {
		p.state = next
		p.enterState(c)
	}
}

func (p *Parser) enterState(c byte) {
	switch p.state {
	case StateEscape, StateCSIEntry, StateDCSEntry:
		p.clear()
	case StateOSCString:
		p.oscBuf = p.oscBuf[:0]
		p.oscOverflow = false
	case StateDCSPassthrough:
		p.finalizeParams()
		if p.overflow {
			p.overflow = false
			p.state = StateDCSIgnore
			return
		}
		p.h.DCS(&p.params, p.interm[:p.intermN], c)
	case StateSOSPMAPCString:
		p.h.APCStart()
	}
}

func (p *Parser) leaveState(c byte) {
	switch p.state {
	case StateOSCString:
		// BEL and ESC terminate an OSC. CAN/SUB abort it silently.
		if c == 0x07 || c == 0x1b {
			if !p.oscOverflow {
				p.h.OSC(p.oscBuf)
			}
		}
		p.oscBuf = p.oscBuf[:0]
		p.oscOverflow = false
	case StateDCSPassthrough:
		p.h.DCSEnd()
	case StateSOSPMAPCString:
		p.h.APCEnd()
	}
}

func (p *Parser) clear() {
	p.intermN = 0
	p.params.clear()
	p.acc = 0
	p.accN = 0
	p.overflow = false
}

func (p *Parser) param(c byte) {
	if c == ';' || c == ':' {
		if p.params.N >= MaxParams {
			p.overflow = true
			p.acc = 0
			p.accN = 0
			return
		}
		p.params.V[p.params.N] = p.acc
		if c == ':' {
			p.params.Sep |= 1 << uint(p.params.N)
		}
		p.params.N++
		p.acc = 0
		p.accN = 0
		return
	}
	d := uint16(c - '0')
	if p.acc > 6553 || (p.acc == 6553 && d > 5) {
		p.acc = 65535
	} else {
		p.acc = p.acc*10 + d
	}
	if p.accN < 1<<30 {
		p.accN++
	}
}

func (p *Parser) finalizeParams() {
	if p.accN > 0 {
		if p.params.N >= MaxParams {
			p.overflow = true
		} else {
			p.params.V[p.params.N] = p.acc
			p.params.N++
		}
	}
	p.acc = 0
	p.accN = 0
}

// transition returns the next state and transition action for byte c.
func (p *Parser) transition(c byte) (State, parserAction) {
	switch p.state {
	case StateOSCString:
		return transitionOSC(c)
	case StateDCSPassthrough:
		return transitionDCSPassthrough(c)
	case StateDCSIgnore:
		return transitionDCSIgnore(c)
	case StateSOSPMAPCString:
		if st, act, ok := transitionAPC(c); ok {
			return st, act
		}
	}
	if st, act, ok := transitionC1(c); ok {
		return st, act
	}
	return transitionState(p.state, c)
}

func transitionOSC(c byte) (State, parserAction) {
	switch c {
	case 0x07:
		return StateGround, actNone
	case 0x18, 0x1a:
		return StateGround, actExecute
	case 0x1b:
		return StateEscape, actNone
	}
	if c < 0x20 {
		return StateOSCString, actIgnore
	}
	return StateOSCString, actOSCPut
}

func transitionDCSPassthrough(c byte) (State, parserAction) {
	switch c {
	case 0x18, 0x1a:
		return StateGround, actExecute
	case 0x1b:
		return StateEscape, actNone
	}
	if c == 0x7f {
		return StateDCSPassthrough, actIgnore
	}
	return StateDCSPassthrough, actPut
}

func transitionDCSIgnore(c byte) (State, parserAction) {
	switch c {
	case 0x18, 0x1a:
		return StateGround, actExecute
	case 0x1b:
		return StateEscape, actNone
	}
	if c < 0x20 || c >= 0x80 {
		return StateDCSIgnore, actIgnore
	}
	return StateDCSIgnore, actNone
}

func transitionAPC(c byte) (State, parserAction, bool) {
	switch c {
	case 0x18, 0x1a:
		return StateGround, actExecute, true
	case 0x1b:
		return StateEscape, actNone, true
	}
	if c <= 0x7f {
		return StateSOSPMAPCString, actAPCPut, true
	}
	return 0, actNone, false
}

func transitionC1(c byte) (State, parserAction, bool) {
	switch c {
	case 0x18, 0x1a:
		return StateGround, actExecute, true
	case 0x1b:
		return StateEscape, actNone, true
	case 0x90:
		return StateDCSEntry, actNone, true
	case 0x98, 0x9e, 0x9f:
		return StateSOSPMAPCString, actNone, true
	case 0x9b:
		return StateCSIEntry, actNone, true
	case 0x9c:
		return StateGround, actNone, true
	case 0x9d:
		return StateOSCString, actNone, true
	}
	if c >= 0x80 && c <= 0x9f {
		return StateGround, actExecute, true
	}
	return 0, actNone, false
}

func transitionState(state State, c byte) (State, parserAction) {
	switch state {
	case StateGround:
		return transitionGround(c)
	case StateEscape:
		return transitionEscape(c)
	case StateEscapeIntermediate:
		return transitionEscapeIntermediate(c)
	case StateCSIEntry:
		return transitionCSIEntry(c)
	case StateCSIParam:
		return transitionCSIParam(c)
	case StateCSIIntermediate:
		return transitionCSIIntermediate(c)
	case StateCSIIgnore:
		return transitionCSIIgnore(c)
	case StateDCSEntry:
		return transitionDCSEntry(c)
	case StateDCSParam:
		return transitionDCSParam(c)
	case StateDCSIntermediate:
		return transitionDCSIntermediate(c)
	}
	return state, actNone
}

func transitionGround(c byte) (State, parserAction) {
	switch {
	case c == 0x7f:
		return StateGround, actPrint
	case c < 0x20:
		return StateGround, actExecute
	case c <= 0x7f:
		return StateGround, actPrint
	default:
		return StateGround, actNone
	}
}

func transitionEscape(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateEscape, actExecute
	case c == 0x7f:
		return StateEscape, actIgnore
	case c < 0x30:
		return StateEscapeIntermediate, actCollect
	case c == 0x50:
		return StateDCSEntry, actNone
	case c == 0x58, c == 0x5e, c == 0x5f:
		return StateSOSPMAPCString, actNone
	case c == 0x5b:
		return StateCSIEntry, actNone
	case c == 0x5d:
		return StateOSCString, actNone
	case c <= 0x7e:
		return StateGround, actESCDispatch
	default:
		return StateEscape, actNone
	}
}

func transitionEscapeIntermediate(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateEscapeIntermediate, actExecute
	case c < 0x30:
		return StateEscapeIntermediate, actCollect
	case c == 0x7f:
		return StateEscapeIntermediate, actIgnore
	case c <= 0x7e:
		return StateGround, actESCDispatch
	default:
		return StateEscapeIntermediate, actNone
	}
}

func transitionCSIEntry(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateCSIEntry, actExecute
	case c == 0x7f:
		return StateCSIEntry, actIgnore
	case c < 0x30:
		return StateCSIIntermediate, actCollect
	case c < 0x3a, c == 0x3b:
		return StateCSIParam, actParam
	case c == 0x3a:
		return StateCSIIgnore, actNone
	case c < 0x40:
		return StateCSIParam, actCollect
	case c <= 0x7e:
		return StateGround, actCSIDispatch
	default:
		return StateCSIEntry, actNone
	}
}

func transitionCSIParam(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateCSIParam, actExecute
	case c == 0x7f:
		return StateCSIParam, actIgnore
	case c < 0x30:
		return StateCSIIntermediate, actCollect
	case c < 0x3a, c == 0x3a, c == 0x3b:
		return StateCSIParam, actParam
	case c < 0x40:
		return StateCSIIgnore, actNone
	case c <= 0x7e:
		return StateGround, actCSIDispatch
	default:
		return StateCSIParam, actNone
	}
}

func transitionCSIIntermediate(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateCSIIntermediate, actExecute
	case c < 0x30:
		return StateCSIIntermediate, actCollect
	case c == 0x7f:
		return StateCSIIntermediate, actIgnore
	case c < 0x40:
		return StateCSIIgnore, actNone
	case c <= 0x7e:
		return StateGround, actCSIDispatch
	default:
		return StateCSIIntermediate, actNone
	}
}

func transitionCSIIgnore(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateCSIIgnore, actExecute
	case c <= 0x3f:
		return StateCSIIgnore, actIgnore
	case c == 0x7f:
		return StateCSIIgnore, actIgnore
	case c <= 0x7e:
		return StateGround, actNone
	default:
		return StateCSIIgnore, actNone
	}
}

func transitionDCSEntry(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateDCSEntry, actIgnore
	case c < 0x30:
		return StateDCSIntermediate, actCollect
	case c < 0x3a, c == 0x3b:
		return StateDCSParam, actParam
	case c == 0x3a:
		return StateDCSIgnore, actNone
	case c < 0x40:
		return StateDCSParam, actCollect
	case c <= 0x7e:
		return StateDCSPassthrough, actNone
	default:
		return StateDCSEntry, actNone
	}
}

func transitionDCSParam(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateDCSParam, actIgnore
	case c < 0x30:
		return StateDCSIntermediate, actCollect
	case c < 0x3a, c == 0x3b:
		return StateDCSParam, actParam
	case c == 0x7f:
		return StateDCSParam, actIgnore
	case c < 0x40:
		return StateDCSIgnore, actNone
	case c <= 0x7e:
		return StateDCSPassthrough, actNone
	default:
		return StateDCSParam, actNone
	}
}

func transitionDCSIntermediate(c byte) (State, parserAction) {
	switch {
	case c < 0x20:
		return StateDCSIntermediate, actIgnore
	case c < 0x30:
		return StateDCSIntermediate, actCollect
	case c == 0x7f:
		return StateDCSIntermediate, actIgnore
	case c < 0x40:
		return StateDCSIgnore, actNone
	case c <= 0x7e:
		return StateDCSPassthrough, actNone
	default:
		return StateDCSIntermediate, actNone
	}
}
