package govt

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// OSC dispatches an OSC payload.
func (t *Terminal) lockedOSC(data []byte) {
	cmd, payload, ok := parseOSCCommand(data)
	if !ok {
		return
	}
	t.dispatchOSC(cmd, payload)
}

func parseOSCCommand(data []byte) (int, string, bool) {
	cmdEnd := 0
	for cmdEnd < len(data) && data[cmdEnd] != ';' {
		cmdEnd++
	}
	cmd := 0
	for i := 0; i < cmdEnd; i++ {
		if data[i] < '0' || data[i] > '9' {
			return 0, "", false
		}
		cmd = cmd*10 + int(data[i]-'0')
		if cmd > 1_000_000 {
			return 0, "", false
		}
	}
	payload := ""
	if cmdEnd < len(data) {
		payload = string(data[cmdEnd+1:])
	}

	return cmd, payload, true
}

func (t *Terminal) dispatchOSC(cmd int, payload string) {
	switch cmd {
	case 0:
		t.setTitle(payload)
		t.setIconTitle(payload)
	case 1:
		t.setIconTitle(payload)
	case 2:
		t.setTitle(payload)
	case 4:
		t.oscSetPalette(payload)
	case 7:
		t.oscSetPwd(payload)
	case 8:
		t.oscHyperlink(payload)
	case 9:
		t.oscNotify9(payload)
	case 10, 11, 12:
		t.oscDynamicColor(cmd, payload)
	case 52:
		t.oscClipboard(payload)
	case 104:
		t.oscResetPalette(payload)
	case 110:
		t.defaultFG = RGBColor(0xe5, 0xe5, 0xe5)
	case 111:
		t.defaultBG = RGBColor(0x00, 0x00, 0x00)
	case 112:
		t.cursorColor = RGBColor(0xe5, 0xe5, 0xe5)
	case 133:
		t.oscPromptMark(payload)
	case 777:
		t.oscNotify777(payload)
	}
}

func (t *Terminal) oscPromptMark(payload string) {
	if len(payload) == 0 {
		return
	}
	mark := payload[0]
	switch mark {
	case 'A', 'B', 'C', 'D':
		t.promptMark = mark
	}
	opts := ""
	if i := strings.IndexByte(payload, ';'); i >= 0 {
		opts = payload[i+1:]
	}
	switch mark {
	case 'A', 'N':
		t.lockedSemanticPromptOptions(SemanticFreshLineNewPrompt, opts)
	case 'B':
		t.lockedSemanticPromptOptions(SemanticEndPromptStartInput, opts)
	case 'C':
		t.lockedSemanticPromptOptions(SemanticEndInputStartOutput, opts)
	}
}

func (t *Terminal) oscNotify9(payload string) {
	if !strings.HasPrefix(payload, "4;") && t.cb.Notification != nil {
		t.cb.Notification("", payload)
	}
}

func (t *Terminal) oscNotify777(payload string) {
	parts := strings.SplitN(payload, ";", 3)
	if len(parts) == 3 && parts[0] == "notify" && t.cb.Notification != nil {
		t.cb.Notification(parts[1], parts[2])
	}
}

func (t *Terminal) setTitle(s string) {
	if t.title == s {
		return
	}
	t.title = s
	if t.cb.Title != nil {
		t.cb.Title(s)
	}
}

func (t *Terminal) setIconTitle(s string) {
	if t.iconTitle == s {
		return
	}
	t.iconTitle = s
	if t.cb.IconTitle != nil {
		t.cb.IconTitle(s)
	}
}

func (t *Terminal) oscSetPwd(payload string) {
	u, err := url.Parse(payload)
	if err == nil && u.Scheme == "file" {
		p := u.Path
		if p == "" {
			p = strings.TrimPrefix(payload, "file://")
		}
		// Strip the leading slash from Windows drive paths.
		if len(p) > 2 && p[0] == '/' && p[2] == ':' {
			p = p[1:]
		}
		if t.pwd == p {
			return
		}
		t.pwd = p
		if t.cb.Pwd != nil {
			t.cb.Pwd(p)
		}
		return
	}
	p := strings.TrimPrefix(payload, "file://")
	if t.pwd == p {
		return
	}
	t.pwd = p
	if t.cb.Pwd != nil {
		t.cb.Pwd(t.pwd)
	}
}

func hyperlinkKey(id, uri string) string {
	if id != "" {
		return "id:" + id + "\x00" + uri
	}
	return "uri:" + uri
}

func (t *Terminal) linkAt(id uint32) (hyperlink, bool) {
	if id == 0 || int(id) >= len(t.links) {
		return hyperlink{}, false
	}
	l := t.links[id]
	if l.uri == "" {
		return hyperlink{}, false
	}
	return l, true
}

// setLink installs a link in a slot. Link ids are direct indexes into the
// slice; the zero hyperlink marks a free slot. It also invalidates the lazily
// built immutable snapshot without touching any snapshot already handed out.
func (t *Terminal) setLink(id uint32, link hyperlink) {
	if id == 0 || link.uri == "" {
		return
	}
	if int(id) >= len(t.links) {
		grown := make([]hyperlink, int(id)+1)
		copy(grown, t.links)
		t.links = grown
	}
	old := t.links[id]
	if old.id == link.id && old.uri == link.uri {
		return
	}
	if old.uri != "" {
		oldKey := hyperlinkKey(old.id, old.uri)
		if t.linkKeys[oldKey] == id {
			delete(t.linkKeys, oldKey)
		}
	} else {
		t.linkCount++
	}
	t.links[id] = link
	t.hyperlinks = nil
}

// allocLinkID reuses slots released by pruneLinks so the id-indexed slice stays
// bounded by the high-water mark of live links.
func (t *Terminal) allocLinkID() uint32 {
	for len(t.linkFree) > 0 {
		last := len(t.linkFree) - 1
		id := t.linkFree[last]
		t.linkFree = t.linkFree[:last]
		if int(id) < len(t.links) && t.links[id].uri == "" {
			return id
		}
	}
	if len(t.links) == 0 {
		t.links = append(t.links, hyperlink{})
	}
	id := uint32(len(t.links))
	t.links = append(t.links, hyperlink{})
	return id
}

func (t *Terminal) oscHyperlink(payload string) {
	semi := strings.IndexByte(payload, ';')
	if semi < 0 {
		return
	}
	params, uri := payload[:semi], payload[semi+1:]
	if uri == "" {
		t.activeLink = 0
		return
	}
	id := ""
	for _, kv := range strings.Split(params, ":") {
		if strings.HasPrefix(kv, "id=") {
			id = kv[3:]
		}
	}
	key := hyperlinkKey(id, uri)
	if existing, ok := t.linkKeys[key]; ok {
		if l, still := t.linkAt(existing); still && l.id == id && l.uri == uri {
			t.activeLink = existing
			return
		}
		delete(t.linkKeys, key)
	}
	cellID := t.allocLinkID()
	t.linkKeys[key] = cellID
	t.setLink(cellID, hyperlink{id: id, uri: uri})
	t.activeLink = cellID
	t.linksSinceSweep++
	if t.linksSinceSweep >= hyperlinkSweepInterval {
		t.linksSinceSweep = 0
		t.pruneLinks()
	}
}

// hyperlinkSweepInterval bounds how often unreferenced hyperlinks are swept.
// The sweep scans screen cells and scrollback link spans and reuses a bool
// marks slice instead of allocating a live map on every sweep.
const hyperlinkSweepInterval = 1024

func markScreenLinkIDs(live []bool, s *Screen) {
	mark := func(id uint32) {
		if id != 0 && int(id) < len(live) {
			live[id] = true
		}
	}
	for i := range s.lines {
		for _, c := range s.lines[i].Cells {
			mark(c.Link)
		}
	}
	for i := 0; i < s.scrollback.Len(); i++ {
		for _, span := range s.scrollback.log.LineSpans(i) {
			mark(span.Link)
		}
	}
}

func (t *Terminal) pruneLinks() {
	live := t.linkLive
	if cap(live) < len(t.links) {
		live = make([]bool, len(t.links))
	} else {
		live = live[:len(t.links)]
		clear(live)
	}
	t.linkLive = live
	markScreenLinkIDs(live, t.primary)
	markScreenLinkIDs(live, t.alt)
	if t.activeLink != 0 && int(t.activeLink) < len(live) {
		live[t.activeLink] = true
	}
	removed := false
	for id := 1; id < len(t.links); id++ {
		l := t.links[id]
		if l.uri == "" || live[id] {
			continue
		}
		if key := hyperlinkKey(l.id, l.uri); t.linkKeys[key] == uint32(id) {
			delete(t.linkKeys, key)
		}
		t.links[id] = hyperlink{}
		t.linkFree = append(t.linkFree, uint32(id))
		t.linkCount--
		removed = true
	}
	if removed {
		t.hyperlinks = nil
	}
}

// lockedHyperlinks returns the immutable id-to-URI snapshot used by render
// frames. It is built only when requested (writers just drop the cached
// snapshot) and is never mutated after being returned.
func (t *Terminal) lockedHyperlinks() map[uint32]string {
	if t.linkCount == 0 {
		return nil
	}
	t.linkSnapMu.Lock()
	defer t.linkSnapMu.Unlock()
	if t.hyperlinks != nil {
		return t.hyperlinks
	}
	next := make(map[uint32]string, t.linkCount)
	for id := 1; id < len(t.links); id++ {
		if l := t.links[id]; l.uri != "" {
			next[uint32(id)] = l.uri
		}
	}
	t.hyperlinks = next
	return next
}

// HyperlinkURI returns the URI for a cell hyperlink id.
func (t *Terminal) lockedHyperlinkURI(id uint32) string {
	if l, ok := t.linkAt(id); ok {
		return l.uri
	}
	return ""
}

// ActiveHyperlink returns the active OSC 8 hyperlink id and URI.
func (t *Terminal) lockedActiveHyperlink() (uint32, string) {
	if l, ok := t.linkAt(t.activeLink); ok {
		return t.activeLink, l.uri
	}
	return 0, ""
}

func (t *Terminal) oscSetPalette(payload string) {
	p := *t.palette
	t.palette = &p
	parts := strings.Split(payload, ";")
	for i := 0; i+1 < len(parts); i += 2 {
		idx, err := strconv.Atoi(parts[i])
		if err != nil || idx < 0 || idx > 255 {
			continue
		}
		spec := parts[i+1]
		if spec == "?" {
			t.respond(fmt.Sprintf("\x1b]4;%d;%s\x1b\\", idx, formatColor(t.palette[idx])))
			continue
		}
		if c, ok := parseColorSpec(spec); ok {
			t.palette[idx] = c
		}
	}
}

func (t *Terminal) oscResetPalette(payload string) {
	def := DefaultPalette()
	if payload == "" {
		t.palette = &defaultPaletteValue
		return
	}
	p := *t.palette
	t.palette = &p
	for _, s := range strings.Split(payload, ";") {
		idx, err := strconv.Atoi(s)
		if err == nil && idx >= 0 && idx <= 255 {
			t.palette[idx] = def[idx]
		}
	}
}

func (t *Terminal) oscDynamicColor(cmd int, payload string) {
	var cur Color
	switch cmd {
	case 10:
		cur = t.defaultFG
	case 11:
		cur = t.defaultBG
	case 12:
		cur = t.cursorColor
	}
	if payload == "?" {
		t.respond(fmt.Sprintf("\x1b]%d;%s\x1b\\", cmd, formatColor(cur)))
		return
	}
	c, ok := parseColorSpec(payload)
	if !ok {
		return
	}
	switch cmd {
	case 10:
		t.defaultFG = c
	case 11:
		t.defaultBG = c
	case 12:
		t.cursorColor = c
	}
}

func (t *Terminal) oscClipboard(payload string) {
	semi := strings.IndexByte(payload, ';')
	if semi < 0 {
		return
	}
	sel := payload[:semi]
	if sel == "" {
		sel = "c"
	}
	if len(sel) != 1 || !strings.ContainsRune("cps01234567", rune(sel[0])) {
		return
	}
	body := payload[semi+1:]
	if body == "?" {
		if t.cb.ClipboardQuery != nil {
			if data, ok := t.cb.ClipboardQuery(sel); ok {
				enc := base64.StdEncoding.EncodeToString(data)
				t.respond(fmt.Sprintf("\x1b]52;%s;%s\x1b\\", sel, enc))
			}
		}
		return
	}
	data, err := base64.StdEncoding.DecodeString(body)
	if err != nil {
		return
	}
	if t.cb.Clipboard != nil {
		t.cb.Clipboard(sel, data)
	}
}
