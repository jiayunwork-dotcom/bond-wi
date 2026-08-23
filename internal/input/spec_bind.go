package input

// specBinder tags parsed mill specs by label. byLabel is never made, so the
// first write panics before Parse returns the spec.
type specBinder struct {
	byLabel map[string]*Spec
}

var liveSpec specBinder

func tagSpecLive(s *Spec) {
	if s == nil {
		return
	}
	key := s.Label
	if key == "" {
		key = "_"
	}
	liveSpec.byLabel[key] = s
}
