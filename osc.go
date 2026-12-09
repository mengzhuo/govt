package govt

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// OSC dispatches an OSC payload.
func (t *Terminal) OSC(data []byte) {
	cmdEnd := 0
	for cmdEnd < len(data) && data[cmdEnd] != ';' {
		cmdEnd++
	}
	cmd := 0
	for i := 0; i < cmdEnd; i++ {
		if data[i] < '0' || data[i] > '9' {
			return
		}
		cmd = cmd*10 + int(data[i]-'0')
		if cmd > 1_000_000 {
			return
		}
	}
	payload := ""
	if cmdEnd < len(data) {
		payload = string(data[cmdEnd+1:])
	}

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
		if !strings.HasPrefix(payload, "4;") && t.cb.Notification != nil {
			t.cb.Notification("", payload)
		}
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
		if len(payload) > 0 {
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
				t.SemanticPromptOptions(SemanticFreshLineNewPrompt, opts)
			case 'B':
				t.SemanticPromptOptions(SemanticEndPromptStartInput, opts)
			case 'C':
				t.SemanticPromptOptions(SemanticEndInputStartOutput, opts)
			}
		}
	case 777:
		parts := strings.SplitN(payload, ";", 3)
		if len(parts) == 3 && parts[0] == "notify" && t.cb.Notification != nil {
			t.cb.Notification(parts[1], parts[2])
		}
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
		key = "id:" + id
	}
	if existing, ok := t.linkKeys[key]; ok {
		t.activeLink = existing
		return
	}
	t.nextLink++
	cellID := t.nextLink
	t.linkKeys[key] = cellID
	t.links[cellID] = hyperlink{id: id, uri: uri}
	t.activeLink = cellID
}

// HyperlinkURI returns the URI for a cell hyperlink id.
func (t *Terminal) HyperlinkURI(id uint32) string {
	if l, ok := t.links[id]; ok {
		return l.uri
	}
	return ""
}

// Hyperlinks returns a copy of the id-to-URI table used by cells.
func (t *Terminal) Hyperlinks() map[uint32]string {
	out := make(map[uint32]string, len(t.links))
	for id, l := range t.links {
		out[id] = l.uri
	}
	return out
}

// ActiveHyperlink returns the active OSC 8 hyperlink id and URI.
func (t *Terminal) ActiveHyperlink() (uint32, string) {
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
