package keybind

import "strings"

// ElemKind is the kind of parser element.
type ElemKind uint8

const (
	ElemBinding ElemKind = iota
	ElemLeader
	ElemChain
)

// Elem is one parsed parser element.
type Elem struct {
	Binding Binding
	Chain   Action
	Leader  Trigger
	Kind    ElemKind
}

// Parser parses a keybinding sequence.
type Parser struct {
	err   error
	elems []Elem
	pos   int
	errAt int
}

// NewParser parses one binding/sequence string.
func NewParser(s string) (*Parser, error) {
	eq := actionSeparator(s)
	if eq < 0 {
		return nil, ErrInvalidFormat
	}
	triggerPart, actionPart := s[:eq], s[eq+1:]
	var b Binding
	if err := parseAction(&b, actionPart); err != nil {
		return nil, err
	}
	if strings.HasPrefix(triggerPart, "global:") || strings.HasPrefix(triggerPart, "all:") {
		if strings.Contains(triggerPart, ">") {
			return nil, ErrInvalidFormat
		}
	}
	if triggerPart == "chain" {
		if strings.HasPrefix(s, "global:") || strings.HasPrefix(s, "all:") {
			return nil, ErrInvalidFormat
		}
		return &Parser{elems: []Elem{{Kind: ElemChain, Chain: b.Action}}}, nil
	}
	if strings.Contains(triggerPart, "chain") {
		parts := strings.Split(triggerPart, ">")
		p := &Parser{errAt: 1, err: ErrInvalidFormat}
		if len(parts) > 0 && parts[0] != "" {
			seg, err := ParseSingle(parts[0] + "=ignore")
			if err != nil {
				return nil, err
			}
			p.elems = append(p.elems, Elem{Kind: ElemLeader, Leader: seg.Trigger})
		}
		return p, nil
	}
	parts := strings.Split(triggerPart, ">")
	if len(parts) > 1 {
		if strings.Contains(triggerPart, ":") {
			return nil, ErrInvalidFormat
		}
	}
	p := &Parser{}
	for i, part := range parts {
		seg, err := ParseSingle(part + "=ignore")
		if err != nil {
			return nil, err
		}
		if i == len(parts)-1 {
			b.Trigger = seg.Trigger
			b.Flags = seg.Flags
			p.elems = append(p.elems, Elem{Kind: ElemBinding, Binding: b})
		} else {
			p.elems = append(p.elems, Elem{Kind: ElemLeader, Leader: seg.Trigger})
		}
	}
	return p, nil
}

// Next returns the next element or nil at EOF.
func (p *Parser) Next() (*Elem, error) {
	if p.err != nil && p.pos >= p.errAt {
		return nil, p.err
	}
	if p.pos >= len(p.elems) {
		return nil, nil
	}
	e := &p.elems[p.pos]
	p.pos++
	return e, nil
}

// SequenceIterator yields triggers from a ">"-separated string.
type SequenceIterator struct {
	parts []string
	pos   int
}

// NewSequenceIterator creates an iterator.
func NewSequenceIterator(s string) *SequenceIterator {
	return &SequenceIterator{parts: strings.Split(s, ">")}
}

// Next returns the next trigger.
func (it *SequenceIterator) Next() (Trigger, error) {
	if it.pos >= len(it.parts) {
		return Trigger{}, ErrInvalidFormat
	}
	part := it.parts[it.pos]
	it.pos++
	if part == "" {
		return Trigger{}, ErrInvalidFormat
	}
	b, err := ParseSingle(part + "=ignore")
	if err != nil {
		return Trigger{}, err
	}
	return b.Trigger, nil
}
