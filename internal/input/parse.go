package input

import (
	"encoding/json"
	"fmt"
)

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
	return &s, nil
}

func MustParse(data []byte) *Spec {
	s, err := Parse(data)
	if err != nil {
		panic(err)
	}
	return s
}

func ParseObject(v any) (*Spec, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode spec object: %w", err)
	}
	return Parse(raw)
}
