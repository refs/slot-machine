package main

import (
	"fmt"
	"log"
	"time"

	"conroo-tour-poc/tour"
)

var slot = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

func at(min int) time.Time { return slot.Add(time.Duration(min) * time.Minute) }

func main() {
	cfgs, err := tour.LoadFacilities("facilities.json")
	if err != nil {
		log.Fatal(err)
	}
	engine, err := tour.NewEngine(tour.Base(), cfgs)
	if err != nil {
		log.Fatal(err)
	}

	for _, c := range cfgs {
		fmt.Printf("=== Flow for %s (%s)\n%s\n", c.Name, c.ID, engine.Definition(c.ID).Describe())
	}

	booking := tour.Event{Type: tour.SlotBooked, At: at(-24 * 60), Data: map[string]string{"slotStart": slot.Format(time.RFC3339)}}

	// Same events, two facilities: the truck is 45 minutes late.
	late := []tour.Event{
		booking,
		{Type: tour.TruckArrived, At: at(45)},
		{Type: tour.GateIn, At: at(50)},
		{Type: tour.GateOut, At: at(80)},
	}
	run(engine, "Late truck at the terminal", "terminal-hh", late)
	run(engine, "Late truck at the depot", "depot-br", late)

	// At the terminal, GateIn before the pre-gate check is refused, then the proper order works.
	run(engine, "On-time truck at the terminal", "terminal-hh", []tour.Event{
		booking,
		{Type: tour.TruckArrived, At: at(10)},
		{Type: tour.GateIn, At: at(12)},
		{Type: tour.PreGateCheckPassed, At: at(15)},
		{Type: tour.GateIn, At: at(18)},
		{Type: tour.GateOut, At: at(60)},
	})

	// Cancellation 1h before the slot: the depot needs 2h notice.
	run(engine, "Late cancellation at the depot", "depot-br", []tour.Event{
		booking,
		{Type: tour.TourCancelled, At: at(-60)},
	})
}

func run(engine *tour.Engine, title, facility string, events []tour.Event) {
	fmt.Printf("=== %s\n", title)
	t := tour.Tour{ID: "T-1", FacilityID: facility, Phase: tour.Planned}
	start := t
	for _, e := range events {
		next, cmds, err := engine.Dispatch(t, e)
		if err != nil {
			fmt.Printf("  x %-19s %v\n", e.Type, err)
			continue
		}
		t = next
		fmt.Printf("  ✓ %-19s -> %s\n", e.Type, t.Phase)
		for _, c := range cmds {
			fmt.Printf("      command: %s (%s)\n", c.Type, c.Info)
		}
	}

	// Event sourcing: the stored history alone rebuilds the same state.
	replayed, err := engine.Definition(facility).Replay(start, t.History)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("  final %s (v%d), replayed from %d events: %s\n\n", t.Phase, t.Version, len(t.History), replayed.Phase)
}
