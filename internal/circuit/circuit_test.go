package circuit

import (
	"math"
	"testing"
)

func TestSingleStage(t *testing.T) {
	s := SingleStage(12, 5000, 100)
	if s.Work <= 0 {
		t.Fatal("work must be positive")
	}
}

func TestMultiStageTotal(t *testing.T) {
	stages, err := MultiStage(12, 5000, 100, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(stages) != 3 {
		t.Fatalf("expected 3 stages, got %d", len(stages))
	}
	total := TotalWork(stages)
	single := SingleStage(12, 5000, 100)
	if math.Abs(total-single.Work)/single.Work > 0.01 {
		t.Fatalf("multi-stage total should approximate single stage: total=%f single=%f", total, single.Work)
	}
}

func TestMultiStageBadStages(t *testing.T) {
	_, err := MultiStage(12, 5000, 100, 0)
	if err != ErrBadStages {
		t.Fatal("expected ErrBadStages")
	}
}

func TestClosedCircuit(t *testing.T) {
	r, err := ClosedCircuit(12, 5000, 100, 2.5)
	if err != nil {
		t.Fatal(err)
	}
	if r.TotalWork <= 0 {
		t.Fatal("work must be positive")
	}
	if r.EffectiveWi >= 12 {
		t.Fatal("effective Wi should be less than original with circulating load")
	}
}

func TestClosedCircuitBadLoad(t *testing.T) {
	_, err := ClosedCircuit(12, 5000, 100, 0)
	if err != ErrBadCirculatingLoad {
		t.Fatal("expected ErrBadCirculatingLoad")
	}
}

func TestCirculatingLoadFactor(t *testing.T) {
	f := CirculatingLoadFactor(2.5)
	if f <= 1 {
		t.Fatal("factor must be > 1")
	}
}

func TestEfficiency(t *testing.T) {
	eff, err := Efficiency(15, 12)
	if err != nil {
		t.Fatal(err)
	}
	if eff >= 1 || eff <= 0 {
		t.Fatalf("efficiency should be between 0 and 1: got %f", eff)
	}
}

func TestRowlandCorrection(t *testing.T) {
	corrected := RowlandCorrection(12, 50)
	if corrected <= 12 {
		t.Fatal("Rowland correction for fine product should increase Wi")
	}
	noop := RowlandCorrection(12, 100)
	if noop != 12 {
		t.Fatalf("no correction for d80>=70: got %f", noop)
	}
}

func TestSpecificSurfaceIncrease(t *testing.T) {
	inc := SpecificSurfaceIncrease(5000, 100, 2.7)
	if inc <= 0 {
		t.Fatal("surface increase must be positive")
	}
}

func TestCumulativeEnergy(t *testing.T) {
	stages, _ := MultiStage(12, 5000, 100, 3)
	cum := CumulativeEnergy(stages)
	if len(cum) != 3 {
		t.Fatal("wrong length")
	}
	total := TotalWork(stages)
	if math.Abs(cum[2]-total) > 1e-9 {
		t.Fatal("last cumulative should equal total")
	}
}
