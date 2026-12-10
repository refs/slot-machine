# Tour lifecycle PoC: event-sourced state machine with facility policies

Run: `go run .`

## The idea in four parts

1. **Events** (`tour/types.go`): the only way a tour changes. Past-tense facts such as `TruckArrived` or `GateIn`.
2. **State table** (`tour/machine.go`, `tour/base.go`): rows of `From --Event--> To`, each with optional guards, a data update and effects. `Apply(tour, event)` is the reducer. Unlike a plain Redux reducer, it rejects events that are not allowed in the current phase.
3. **Policies** (`tour/policies.go`): small functions that change a copy of the base table for one facility. They can add a guard, add an effect, or change the flow's shape (`pre_gate_check` adds a phase).
4. **Facility config** (`facilities.json`): a list of policies with parameters per facility. `Build` applies them in order.

Effects return `Command`s and never call anything themselves, so `Apply` stays pure and testable. Each tour keeps its event history, so `Replay` rebuilds it and gives you an audit trail.

## Adding a facility rule

Write a `Factory`, `Register("my_rule", ...)` it, and reference it in `facilities.json`. Nothing in the core changes.

`Describe()` and `Mermaid()` print each facility's resolved flow, which is useful for checking a config with ops or the facility.
