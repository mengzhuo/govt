package keybind

import (
	"errors"
	"strings"
)

// Set stores parsed bindings.
type Set struct {
	bindings    map[Trigger]Binding
	reverse     map[string]Trigger
	chainParent *Trigger
	leaders     map[Trigger]*Set
	chain       map[Trigger][]Action
	chainSet    *Set
}

// NewSet creates an empty set.
func NewSet() *Set {
	return &Set{bindings: map[Trigger]Binding{}, reverse: map[string]Trigger{}, leaders: map[Trigger]*Set{}, chain: map[Trigger][]Action{}}
}

// GetLeader returns the child set for a sequence leader.
func (s *Set) GetLeader(t Trigger) *Set { return s.leaders[t] }

// Remove removes a direct binding.
func (s *Set) Remove(t Trigger) {
	if old, ok := s.bindings[t]; ok {
		delete(s.reverse, old.Action.Name)
	}
	delete(s.bindings, t)
	s.chainParent = nil
}

// Get returns the binding for a trigger.
func (s *Set) Get(t Trigger) *Binding {
	if s == nil || s.bindings == nil {
		return nil
	}
	b, ok := s.bindings[t]
	if !ok {
		return nil
	}
	b.Chain = append([]Action{b.Action}, s.chain[t]...)
	return &b
}

// GetTrigger returns the trigger for an action.
func (s *Set) GetTrigger(action string) (Trigger, bool) {
	if s == nil || s.reverse == nil {
		return Trigger{}, false
	}
	t, ok := s.reverse[action]
	return t, ok
}

// Clone returns a deep copy with no chain parent.
func (s *Set) Clone() *Set {
	if s == nil {
		return nil
	}
	c := NewSet()
	for t, b := range s.bindings {
		c.bindings[t] = b
	}
	for name, t := range s.reverse {
		c.reverse[name] = t
	}
	for t, child := range s.leaders {
		c.leaders[t] = child.Clone()
	}
	for t, a := range s.chain {
		c.chain[t] = append([]Action(nil), a...)
	}
	return c
}

// Event is a key event to match against bindings.
type Event struct {
	Physical string
	UTF8     string
	Unicode  rune
	Mods     Mods
}

// GetEvent returns the best matching binding.
func (s *Set) GetEvent(ev Event) *Binding {
	if s == nil {
		return nil
	}
	var fallback *Binding
	for t, b := range s.bindings {
		if t.Mods != ev.Mods {
			continue
		}
		if t.Key.CatchAll {
			bb := b
			fallback = &bb
			continue
		}
		if t.Key.Physical != "" {
			if t.Key.Physical == ev.Physical {
				bb := b
				return &bb
			}
			continue
		}
		if t.Key.Unicode != 0 {
			u := ev.Unicode
			if u == 0 && ev.UTF8 != "" {
				for _, r := range ev.UTF8 {
					u = r
					break
				}
			}
			if u != 0 && strings.EqualFold(string(t.Key.Unicode), string(u)) {
				bb := b
				return &bb
			}
		}
	}
	if fallback != nil {
		return fallback
	}
	if ev.Mods != 0 {
		noMods := Event{Physical: ev.Physical, Unicode: ev.Unicode, UTF8: ev.UTF8}
		return s.GetEvent(noMods)
	}
	return nil
}

// ErrNoChainParent reports a chain append without a prior binding.
var ErrNoChainParent = errors.New("no chain parent")

// AppendChain appends an action to the current chain parent.
func (s *Set) AppendChain(a Action) error {
	if s.chainParent == nil || s.chainSet == nil {
		return ErrNoChainParent
	}
	if a.Name == "unbind" {
		return ErrInvalidFormat
	}
	t := *s.chainParent
	if s.chainSet.chain == nil {
		s.chainSet.chain = map[Trigger][]Action{}
	}
	s.chainSet.chain[t] = append(s.chainSet.chain[t], a)
	if old, ok := s.chainSet.bindings[t]; ok {
		delete(s.chainSet.reverse, old.Action.Name)
		for t2, b2 := range s.chainSet.bindings {
			if t2 != t && b2.Action.Name == old.Action.Name && !b2.Flags.Performable {
				s.chainSet.reverse[old.Action.Name] = t2
				break
			}
		}
	}
	return nil
}

// FormatEntries renders all direct bindings in config syntax.
func (s *Set) FormatEntries() string {
	var b strings.Builder
	for t, bind := range s.bindings {
		chain := append([]Action{bind.Action}, s.chain[t]...)
		b.WriteString("keybind = " + t.String() + "=" + chain[0].String() + "\n")
		for _, a := range chain[1:] {
			b.WriteString("keybind = chain=" + a.String() + "\n")
		}
	}
	return b.String()
}

// ChainParent returns the last inserted trigger.
func (s *Set) ChainParent() *Trigger { return s.chainParent }

// Put inserts a binding with default flags.
func (s *Set) Put(t Trigger, action string) {
	s.PutFlags(t, action, Flags{Consumed: true})
}

// PutFlags inserts a binding with explicit flags.
func (s *Set) PutFlags(t Trigger, action string, flags Flags) {
	if s.bindings == nil {
		s.bindings = map[Trigger]Binding{}
		s.reverse = map[string]Trigger{}
		s.leaders = map[Trigger]*Set{}
		s.chain = map[Trigger][]Action{}
	}
	if old, ok := s.bindings[t]; ok {
		delete(s.reverse, old.Action.Name)
	}
	delete(s.leaders, t)
	b := Binding{Trigger: t, Action: Action{Name: action}, Flags: flags}
	s.bindings[t] = b
	delete(s.chain, t)
	if !flags.Performable {
		s.reverse[action] = t
	}
	s.chainParent = &t
	s.chainSet = s
}

// ParseAndPut parses and inserts one binding.
func (s *Set) ParseAndPut(str string) error {
	if s.bindings == nil {
		s.bindings = map[Trigger]Binding{}
		s.reverse = map[string]Trigger{}
		s.leaders = map[Trigger]*Set{}
		s.chain = map[Trigger][]Action{}
	}
	p, err := NewParser(str)
	if err != nil {
		return err
	}
	cur := s
	leaderPath := make([]Trigger, 0, 8)
	for {
		e, err := p.Next()
		if err != nil {
			return err
		}
		if e == nil {
			break
		}
		switch e.Kind {
		case ElemBinding:
			if e.Binding.Action.Name == "unbind" {
				if old, ok := cur.bindings[e.Binding.Trigger]; ok {
					delete(cur.reverse, old.Action.Name)
				}
				delete(cur.bindings, e.Binding.Trigger)
				s.chainParent = nil
				if len(leaderPath) == 1 && cur != s && len(cur.bindings) == 0 {
					delete(s.leaders, leaderPath[0])
				}
				leaderPath = nil
				cur = s
				continue
			}
			if old, ok := cur.bindings[e.Binding.Trigger]; ok {
				delete(cur.reverse, old.Action.Name)
			}
			delete(cur.leaders, e.Binding.Trigger)
			cur.bindings[e.Binding.Trigger] = e.Binding
			if !e.Binding.Flags.Performable {
				cur.reverse[e.Binding.Action.Name] = e.Binding.Trigger
			}
			t := e.Binding.Trigger
			s.chainParent = &t
			s.chainSet = cur
			delete(cur.chain, t)
			cur = s
		case ElemChain:
			if s.chainParent == nil || s.chainSet == nil || e.Chain.Name == "unbind" {
				return ErrInvalidFormat
			}
			t := *s.chainParent
			s.chainSet.chain[t] = append(s.chainSet.chain[t], e.Chain)
			if old, ok := s.chainSet.bindings[t]; ok {
				delete(s.chainSet.reverse, old.Action.Name)
			}
		case ElemLeader:
			t := e.Leader
			s.chainParent = &t
			if old, ok := cur.bindings[t]; ok {
				delete(cur.reverse, old.Action.Name)
				delete(cur.bindings, t)
			}
			child := cur.leaders[t]
			if child == nil {
				child = NewSet()
				cur.leaders[t] = child
			}
			leaderPath = append(leaderPath, t)
			cur = child
		}
	}
	return nil
}
