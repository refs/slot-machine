package tour

import "time"

// Phase is a state a tour can be in.
type Phase string

const (
	Planned        Phase = "PLANNED"
	Booked         Phase = "BOOKED"
	Arrived        Phase = "ARRIVED"
	PreGateCleared Phase = "PRE_GATE_CLEARED"
	InProcess      Phase = "IN_PROCESS"
	Completed      Phase = "COMPLETED"
	Cancelled      Phase = "CANCELLED"
)

// EventType is something that happened to a tour (past tense, a fact).
type EventType string

const (
	SlotBooked         EventType = "SlotBooked"
	TruckArrived       EventType = "TruckArrived"
	PreGateCheckPassed EventType = "PreGateCheckPassed"
	GateIn             EventType = "GateIn"
	GateOut            EventType = "GateOut"
	TourCancelled      EventType = "TourCancelled"
)

// Event is the only way a tour changes. Like a Redux action, but it is
// also stored, so the tour can be rebuilt from its history.
type Event struct {
	Type EventType
	At   time.Time
	Data map[string]string
}

// Tour is the state. It is never mutated in place; Apply returns a new one.
type Tour struct {
	ID         string
	FacilityID string
	Phase      Phase
	SlotStart  time.Time
	Version    int
	History    []Event
}

// Command is a side effect the caller should perform (send a notification,
// call a terminal API, ...). The machine only describes it; it never runs it.
type Command struct {
	Type   string
	TourID string
	Info   string
}
