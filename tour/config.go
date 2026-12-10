package tour

import (
	"encoding/json"
	"fmt"
	"os"
)

type PolicySpec struct {
	Kind   string            `json:"kind"`
	Params map[string]string `json:"params"`
}

type FacilityConfig struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Policies []PolicySpec `json:"policies"`
}

func LoadFacilities(path string) ([]FacilityConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfgs []FacilityConfig
	return cfgs, json.Unmarshal(raw, &cfgs)
}

// Build applies a facility's policies, in order, to a copy of the base flow.
func Build(base *Definition, cfg FacilityConfig) (*Definition, error) {
	d := base.Clone()
	for _, spec := range cfg.Policies {
		factory, ok := registry[spec.Kind]
		if !ok {
			return nil, fmt.Errorf("facility %s: unknown policy %q", cfg.ID, spec.Kind)
		}
		p, err := factory(spec.Params)
		if err != nil {
			return nil, fmt.Errorf("facility %s, policy %s: %w", cfg.ID, spec.Kind, err)
		}
		if err := p(d); err != nil {
			return nil, fmt.Errorf("facility %s, policy %s: %w", cfg.ID, spec.Kind, err)
		}
	}
	return d, nil
}

// Engine picks the right state table for a tour based on its facility.
type Engine struct {
	defs map[string]*Definition
}

func NewEngine(base *Definition, cfgs []FacilityConfig) (*Engine, error) {
	e := &Engine{defs: map[string]*Definition{}}
	for _, c := range cfgs {
		d, err := Build(base, c)
		if err != nil {
			return nil, err
		}
		e.defs[c.ID] = d
	}
	return e, nil
}

func (en *Engine) Definition(facilityID string) *Definition { return en.defs[facilityID] }

func (en *Engine) Dispatch(t Tour, e Event) (Tour, []Command, error) {
	d, ok := en.defs[t.FacilityID]
	if !ok {
		return t, nil, fmt.Errorf("unknown facility %s", t.FacilityID)
	}
	return d.Apply(t, e)
}
