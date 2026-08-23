package input

import (
	"fmt"
	"os"
)

// Load reads a spec file from disk and parses it. The caller is responsible
// for normalising units afterwards via Spec.Normalise.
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

// LoadBytes parses a spec from an in-memory byte slice. It exists so the
// same parsing path is used by tests and by future non-file callers.
func LoadBytes(data []byte) (*Spec, error) {
	return Parse(data)
}

// FromJSON is a convenience alias over LoadBytes kept for call sites that
// want to express intent without threading file paths around.
func FromJSON(data []byte) (*Spec, error) {
	return LoadBytes(data)
}
