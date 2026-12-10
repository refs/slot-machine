package tour

import (
	"fmt"
	"sort"
	"strings"
)

// Guard decides whether a transition may happen. Facilities add their rules here.
type Guard struct {
	Name  string
	Check func(t Tour, e Event) error
}

// Effect turns a transition into commands for the outside world.
type Effect struct {
	Name string
	Run  func(t Tour, e Event) []Command
}

// Transition is one row of the state table: in phase From, event On leads to To.
type Transition struct {
	From    Phase
	On      EventType
	To      Phase
	Guards  []Guard
	Update  func(t *Tour, e Event) // optional data change, e.g. store the slot time
	Effects []Effect
}

type key struct {
	from Phase
	on   EventType
}

// Definition is the full state table for one facility.
type Definition struct {
	transitions map[key]Transition
}

func NewDefinition() *Definition {
	return &Definition{transitions: map[key]Transition{}}
}

func (d *Definition) Add(t Transition) *Definition {
	d.transitions[key{t.From, t.On}] = t
	return d
}

func (d *Definition) Remove(from Phase, on EventType) (Transition, bool) {
	t, ok := d.transitions[key{from, on}]
	delete(d.transitions, key{from, on})
	return t, ok
}

func (d *Definition) AddGuard(from Phase, on EventType, g Guard) error {
	t, ok := d.transitions[key{from, on}]
	if !ok {
		return fmt.Errorf("no transition %s --%s--> to guard", from, on)
	}
	t.Guards = append(append([]Guard{}, t.Guards...), g)
	d.transitions[key{from, on}] = t
	return nil
}

// Each lets a policy change every transition, e.g. add an effect to all of them.
func (d *Definition) Each(fn func(t *Transition)) {
	for k, t := range d.transitions {
		fn(&t)
		d.transitions[k] = t
	}
}

// Clone copies the table so a facility can change it without touching the base.
func (d *Definition) Clone() *Definition {
	c := NewDefinition()
	for k, t := range d.transitions {
		t.Guards = append([]Guard{}, t.Guards...)
		t.Effects = append([]Effect{}, t.Effects...)
		c.transitions[k] = t
	}
	return c
}

// Apply is the reducer: (state, event) -> (new state, commands) or an error.
// Unlike a plain Redux reducer, an event that is not allowed in the current
// phase is rejected instead of being silently ignored.
func (d *Definition) Apply(t Tour, e Event) (Tour, []Command, error) {
	tr, ok := d.transitions[key{t.Phase, e.Type}]
	if !ok {
		return t, nil, fmt.Errorf("%s is not allowed in phase %s", e.Type, t.Phase)
	}
	for _, g := range tr.Guards {
		if err := g.Check(t, e); err != nil {
			return t, nil, fmt.Errorf("%s rejected by %s: %w", e.Type, g.Name, err)
		}
	}

	next := t
	next.History = append(append([]Event{}, t.History...), e)
	next.Phase = tr.To
	next.Version++
	if tr.Update != nil {
		tr.Update(&next, e)
	}

	var cmds []Command
	for _, eff := range tr.Effects {
		cmds = append(cmds, eff.Run(next, e)...)
	}
	return next, cmds, nil
}

// Replay rebuilds a tour from its stored events (event sourcing).
func (d *Definition) Replay(start Tour, events []Event) (Tour, error) {
	t := start
	for _, e := range events {
		var err error
		if t, _, err = d.Apply(t, e); err != nil {
			return t, err
		}
	}
	return t, nil
}

func (d *Definition) sorted() []Transition {
	out := make([]Transition, 0, len(d.transitions))
	for _, t := range d.transitions {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return phaseOrder(out[i].From) < phaseOrder(out[j].From)
		}
		return out[i].On < out[j].On
	})
	return out
}

// Describe prints the table, so each facility's flow can be reviewed as text.
func (d *Definition) Describe() string {
	var b strings.Builder
	for _, t := range d.sorted() {
		fmt.Fprintf(&b, "  %-17s --%-19s--> %s", t.From, t.On, t.To)
		var notes []string
		for _, g := range t.Guards {
			notes = append(notes, "guard:"+g.Name)
		}
		for _, e := range t.Effects {
			notes = append(notes, "effect:"+e.Name)
		}
		if len(notes) > 0 {
			fmt.Fprintf(&b, "   [%s]", strings.Join(notes, ", "))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// Mermaid renders the table as a state diagram (paste into any Mermaid viewer).
func (d *Definition) Mermaid() string {
	var b strings.Builder
	b.WriteString("stateDiagram-v2\n")
	b.WriteString("  [*] --> PLANNED\n")
	for _, t := range d.sorted() {
		fmt.Fprintf(&b, "  %s --> %s: %s\n", t.From, t.To, t.On)
	}
	return b.String()
}

func phaseOrder(p Phase) int {
	for i, x := range []Phase{Planned, Booked, Arrived, PreGateCleared, InProcess, Completed, Cancelled} {
		if x == p {
			return i
		}
	}
	return 99
}
