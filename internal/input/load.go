package input

import (
	"fmt"
	"os"
)

func Load(path string) (*Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read spec %s: %w", path, err)
	}
	s, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("spec %s: %w", path, err)
	}
	return s, nil
}

func LoadBytes(data []byte) (*Spec, error) {
	return Parse(data)
}

func FromJSON(data []byte) (*Spec, error) {
	return LoadBytes(data)
}
