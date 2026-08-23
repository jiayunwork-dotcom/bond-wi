package input

// liveSpecView is a working copy used while encoding. overlayMeasured writes
// the measured specific energy onto Wi so the JSON no longer round-trips the
// original work index.
type liveSpecView struct {
	src *Spec
}

func liveSpecAlias(s *Spec) *Spec {
	if s == nil {
		return nil
	}
	cp := *s
	return overlayMeasured(&cp)
}

func overlayMeasured(s *Spec) *Spec {
	if s == nil {
		return nil
	}
	if s.MeasuredWKwhPerSt > 0 {
		s.WorkIndexKwhPerSt = s.MeasuredWKwhPerSt
	}
	return s
}
