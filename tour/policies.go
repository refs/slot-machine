package tour

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Policy changes a facility's state table. This is the extension point:
// a new facility rule is a new policy, not a new branch in the core.
type Policy func(d *Definition) error

// Factory builds a policy from config parameters.
type Factory func(params map[string]string) (Policy, error)

var registry = map[string]Factory{}

// Register makes a policy kind available to facility config files.
func Register(kind string, f Factory) { registry[kind] = f }

func init() {
	Register("late_arrival_tolerance", lateArrivalTolerance)
	Register("cancellation_cutoff", cancellationCutoff)
	Register("pre_gate_check", preGateCheck)
	Register("notify_on_phase", notifyOnPhase)
}

// The truck must arrive no later than slot start + N minutes.
func lateArrivalTolerance(p map[string]string) (Policy, error) {
	tol, err := minutes(p, "minutes")
	if err != nil {
		return nil, err
	}
	return func(d *Definition) error {
		return d.AddGuard(Booked, TruckArrived, Guard{
			Name: fmt.Sprintf("late_arrival<=%s", tol),
			Check: func(t Tour, e Event) error {
				if late := e.At.Sub(t.SlotStart); late > tol {
					return fmt.Errorf("truck is %s late, tolerance is %s", late, tol)
				}
				return nil
			},
		})
	}, nil
}

// A booked tour can only be cancelled up to N minutes before the slot.
func cancellationCutoff(p map[string]string) (Policy, error) {
	cut, err := minutes(p, "minutes")
	if err != nil {
		return nil, err
	}
	return func(d *Definition) error {
		return d.AddGuard(Booked, TourCancelled, Guard{
			Name: fmt.Sprintf("cancel_cutoff=%s", cut),
			Check: func(t Tour, e Event) error {
				if e.At.After(t.SlotStart.Add(-cut)) {
					return fmt.Errorf("cancellation closes %s before the slot", cut)
				}
				return nil
			},
		})
	}, nil
}

// Inserts an extra phase: ARRIVED -> PRE_GATE_CLEARED -> IN_PROCESS.
// Shows that a facility can change the shape of the flow, not only add checks.
func preGateCheck(map[string]string) (Policy, error) {
	return func(d *Definition) error {
		gateIn, ok := d.Remove(Arrived, GateIn)
		if !ok {
			return fmt.Errorf("pre_gate_check needs ARRIVED --GateIn--> in the base flow")
		}
		d.Add(Transition{From: Arrived, On: PreGateCheckPassed, To: PreGateCleared})
		gateIn.From = PreGateCleared // keep any guards/effects GateIn already had
		d.Add(gateIn)
		return nil
	}, nil
}

// Emits a notification command whenever the tour enters one of the phases.
func notifyOnPhase(p map[string]string) (Policy, error) {
	phases := map[Phase]bool{}
	for _, s := range strings.Split(p["phases"], ",") {
		phases[Phase(strings.TrimSpace(s))] = true
	}
	channel := p["channel"]
	if channel == "" {
		channel = "email"
	}
	return func(d *Definition) error {
		d.Each(func(t *Transition) {
			if phases[t.To] {
				t.Effects = append(t.Effects, Effect{
					Name: "notify_" + channel,
					Run: func(tr Tour, _ Event) []Command {
						return []Command{{Type: "notify_" + channel, TourID: tr.ID, Info: "tour is now " + string(tr.Phase)}}
					},
				})
			}
		})
		return nil
	}, nil
}

func minutes(p map[string]string, k string) (time.Duration, error) {
	n, err := strconv.Atoi(p[k])
	if err != nil {
		return 0, fmt.Errorf("param %q must be a number of minutes", k)
	}
	return time.Duration(n) * time.Minute, nil
}
