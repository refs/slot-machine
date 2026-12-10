package tour

import (
	"errors"
	"time"
)

// Base is the default tour lifecycle every facility starts from.
func Base() *Definition {
	return NewDefinition().
		Add(Transition{
			From: Planned, On: SlotBooked, To: Booked,
			Guards: []Guard{validSlot},
			Update: func(t *Tour, e Event) {
				t.SlotStart, _ = time.Parse(time.RFC3339, e.Data["slotStart"])
			},
		}).
		Add(Transition{From: Booked, On: TruckArrived, To: Arrived}).
		Add(Transition{From: Arrived, On: GateIn, To: InProcess}).
		Add(Transition{From: InProcess, On: GateOut, To: Completed}).
		Add(Transition{From: Planned, On: TourCancelled, To: Cancelled}).
		Add(Transition{From: Booked, On: TourCancelled, To: Cancelled})
}

var validSlot = Guard{
	Name: "valid_slot",
	Check: func(_ Tour, e Event) error {
		if _, err := time.Parse(time.RFC3339, e.Data["slotStart"]); err != nil {
			return errors.New("slotStart missing or not RFC3339")
		}
		return nil
	},
}
