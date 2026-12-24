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
	key := "uri:" + uri
	if id != "" {
		// An id only deduplicates links that carry the same URI. Re-using an
		// id for a different URI must create a new link so old cells keep
		// resolving to the URI they were written with.
		key = "id:" + id + "\x00" + uri
	}
	if existing, ok := t.linkKeys[key]; ok {
		t.activeLink = existing
		return
	}
	t.nextLink++
	cellID := t.nextLink
	t.linkKeys[key] = cellID
	t.links[cellID] = hyperlink{id: id, uri: uri}
	t.publishLink(cellID, uri)
	t.activeLink = cellID
	if t.nextLink%hyperlinkSweepInterval == 0 {
		t.pruneLinks()
	}
}

// hyperlinkSweepInterval bounds how often unreferenced hyperlinks are swept.
// The sweep is O(screen cells + scrollback cells + live links) and runs once
// per interval new links, so the table stays proportional to cells in use.
const hyperlinkSweepInterval = 1024

func (t *Terminal) pruneLinks() {
	live := make(map[uint32]struct{}, len(t.links))
	collect := func(s *Screen) {
		for i := range s.lines {
			for _, c := range s.lines[i].Cells {
				if c.Link != 0 {
					live[c.Link] = struct{}{}
				}
			}
		}
		for i := 0; i < s.scrollback.Len(); i++ {
			for _, span := range s.scrollback.log.LineSpans(i) {
				if span.Link != 0 {
					live[span.Link] = struct{}{}
				}
			}
		}
	}
	collect(t.primary)
	collect(t.alt)
	if t.activeLink != 0 {
		if _, ok := t.links[t.activeLink]; ok {
			live[t.activeLink] = struct{}{}
		}
	}
	removed := false
	for id := range t.links {
		if _, ok := live[id]; !ok {
			delete(t.links, id)
			removed = true
		}
	}
	if !removed {
		return
	}
	keys := make(map[string]uint32, len(t.links))
	links := make(map[uint32]string, len(t.links))
	for id, l := range t.links {
		key := "uri:" + l.uri
		if l.id != "" {
			key = "id:" + l.id + "\x00" + l.uri
		}
		keys[key] = id
		links[id] = l.uri
	}
	t.linkKeys = keys
	t.hyperlinks = links
}

// publishLink adds one link to the immutable snapshot handed to render
// frames. Terminal is not safe for concurrent use, so writers copy-on-write:
// Hyperlinks stays a pure read, and a snapshot shared with an earlier frame
// is never mutated in place.
func (t *Terminal) publishLink(id uint32, uri string) {
	if t.hyperlinks[id] == uri {
		return
	}
	next := make(map[uint32]string, len(t.hyperlinks)+1)
	for k, v := range t.hyperlinks {
		next[k] = v
	}
	next[id] = uri
	t.hyperlinks = next
}

// HyperlinkURI returns the URI for a cell hyperlink id.
func (t *Terminal) lockedHyperlinkURI(id uint32) string {
	if l, ok := t.links[id]; ok {
		return l.uri
	}
	return ""
}

// Hyperlinks returns the immutable id-to-URI table used by cells. The table
// is shared by render frames and must not be modified; copy it first if a
// mutable view is needed. It returns nil when there are no links.
func (t *Terminal) lockedHyperlinks() map[uint32]string {
	if len(t.links) == 0 {
		return nil
	}
	return t.hyperlinks
}

// ActiveHyperlink returns the active OSC 8 hyperlink id and URI.
func (t *Terminal) lockedActiveHyperlink() (uint32, string) {
	if t.activeLink == 0 {
		return 0, ""
	}
	return t.activeLink, t.links[t.activeLink].uri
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
