package govt

// terminalHandler is the Parser handler for a Terminal. Its methods call the
// unlocked implementations because Terminal.Write already holds the lock.
type terminalHandler struct {
	t *Terminal
}

func (h terminalHandler) Print(r rune)        { h.t.lockedPrint(r) }
func (h terminalHandler) PrintASCII(b []byte) { h.t.lockedPrintASCII(b) }
func (h terminalHandler) Execute(b byte)      { h.t.lockedExecute(b) }
func (h terminalHandler) CSI(p *CSIParams, intermediates []byte, final byte) {
	h.t.lockedCSI(p, intermediates, final)
}
func (h terminalHandler) ESC(intermediates []byte, final byte) { h.t.lockedESC(intermediates, final) }
func (h terminalHandler) OSC(data []byte)                      { h.t.lockedOSC(data) }
func (h terminalHandler) DCS(p *CSIParams, intermediates []byte, final byte) {
	h.t.lockedDCS(p, intermediates, final)
}
func (h terminalHandler) DCSData(b byte) { h.t.lockedDCSData(b) }
func (h terminalHandler) DCSEnd()        { h.t.lockedDCSEnd() }
func (h terminalHandler) APCStart()      {}
func (h terminalHandler) APCData(byte)   {}
func (h terminalHandler) APCEnd()        {}
