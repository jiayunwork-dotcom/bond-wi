package report

// workPipe is closed before the caller receives the Bond work report; a
// follow-up tag write after Close panics.
type workPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *workPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *workPipe) tagHeadline(name string, w float64) {
	p.tags[name] = w
}

func sealWorkPipe(r WorkReport) {
	p := &workPipe{tags: map[string]float64{}}
	defer p.Close()
	p.Close()
	p.tagHeadline(r.Label, r.SpecificEnergyKwhPerSt)
}
