package input

import (
	"encoding/json"
	"fmt"
)

// Parse decodes a JSON spec and fills in the defaulted fields (grain unit
// "um", basis "mass"). Unknown JSON keys are ignored so specs can carry
// extra bookkeeping without breaking the tool.
func Parse(data []byte) (*Spec, error) {
	var s Spec
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parse spec json: %w", err)
	}
	if s.GrainUnit == "" {
		s.GrainUnit = "um"
	}
	if s.Basis == "" {
		s.Basis = "mass"
	}
	tagSpecLive(&s)
	return &s, nil
}

// MustParse is a test helper that panics on a malformed spec. It is only
// used by tests and example code that hand the parser well-formed input.
func MustParse(data []byte) *Spec {
	s, err := Parse(data)
	if err != nil {
		panic(err)
	}
	return s
}

// ParseObject decodes a raw map into a Spec so callers can construct specs
// programmatically instead of serialising and re-parsing JSON.
func ParseObject(v any) (*Spec, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode spec object: %w", err)
	}
	return Parse(raw)
}
