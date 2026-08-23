package input

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// TestParseDefaultsAndUnits checks that a minimal spec gets the default
// grain unit and basis, and that millimetre sizes normalise to micrometres.
func TestParseDefaultsAndUnits(t *testing.T) {
	data := []byte(`{"work_index_kwh_per_st":11.5,"feed_80_um":2,"product_80_um":0.075,"grain_unit":"mm"}`)
	s, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: unexpected error %v", err)
	}
	if s.GrainUnit != "mm" {
		t.Errorf("GrainUnit = %q, want %q", s.GrainUnit, "mm")
	}
	if s.Basis != "mass" {
		t.Errorf("Basis = %q, want %q (default mass)", s.Basis, "mass")
	}
	feed, product, err := s.Normalise()
	if err != nil {
		t.Fatalf("Normalise: unexpected error %v", err)
	}
	if feed != 2000.0 {
		t.Errorf("feed after normalise = %v, want 2000", feed)
	}
	if product != 75.0 {
		t.Errorf("product after normalise = %v, want 75", product)
	}
}

// TestValidateRejectsBadSpecs is the simple behavioural surface: coarser
// product, zero sizes and a non-positive work index must all be rejected.
func TestValidateRejectsBadSpecs(t *testing.T) {
	cases := []struct {
		name string
		json string
		want error
	}{
		{
			name: "product coarser than feed",
			json: `{"work_index_kwh_per_st":11.5,"feed_80_um":75,"product_80_um":2000}`,
			want: ErrProductCoarser,
		},
		{
			name: "zero product size",
			json: `{"work_index_kwh_per_st":11.5,"feed_80_um":2000,"product_80_um":0}`,
			want: ErrProductNotPositive,
		},
		{
			name: "zero feed size",
			json: `{"work_index_kwh_per_st":11.5,"feed_80_um":0,"product_80_um":75}`,
			want: ErrFeedNotPositive,
		},
		{
			name: "negative work index",
			json: `{"work_index_kwh_per_st":-2,"feed_80_um":2000,"product_80_um":75}`,
			want: ErrWorkIndexNotPositive,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := Parse([]byte(tc.json))
			if err != nil {
				t.Fatalf("Parse: unexpected error %v", err)
			}
			_, _, err = s.Validate()
			if !errors.Is(err, tc.want) {
				t.Errorf("Validate error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestEqualSizesAllowed checks that P == F is accepted as the no-reduction
// boundary instead of being rejected.
func TestEqualSizesAllowed(t *testing.T) {
	s := MustParse([]byte(`{"work_index_kwh_per_st":11.5,"feed_80_um":2000,"product_80_um":2000}`))
	if _, _, err := s.Validate(); err != nil {
		t.Errorf("Validate with P==F: unexpected error %v, want nil", err)
	}
}

// TestVolumeBasisRequiresDensity checks the opt-in volumetric basis rejects
// specs that omit the bulk density.
func TestVolumeBasisRequiresDensity(t *testing.T) {
	s := MustParse([]byte(`{"work_index_kwh_per_st":11.5,"feed_80_um":2000,"product_80_um":75,"basis":"volume"}`))
	_, _, err := s.ValidateWithChecks()
	if !errors.Is(err, ErrDensityRequired) {
		t.Errorf("ValidateWithChecks error = %v, want ErrDensityRequired", err)
	}
	if _, optsErr := s.Options(); optsErr == nil {
		t.Errorf("Options succeeded, want density error")
	}
}

// TestLoadFile parses the shipped example and checks its headline numbers.
func TestLoadFile(t *testing.T) {
	s, err := Load("../../example/ore-ballmill.json")
	if err != nil {
		t.Fatalf("Load example: unexpected error %v", err)
	}
	if s.WorkIndexKwhPerSt != 11.5 {
		t.Errorf("WorkIndexKwhPerSt = %v, want 11.5", s.WorkIndexKwhPerSt)
	}
	if !strings.Contains(s.String(), "ore ball mill") {
		t.Errorf("String() = %q, want label mention", s.String())
	}
}

// TestMarshalRoundTrip checks serialisation then parsing reproduces the same
// fields.
func TestMarshalRoundTrip(t *testing.T) {
	s := DefaultSpec()
	data, err := MarshalJSON(s)
	if err != nil {
		t.Fatalf("MarshalJSON: unexpected error %v", err)
	}
	back, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse(marshalled): unexpected error %v", err)
	}
	if back.WorkIndexKwhPerSt != s.WorkIndexKwhPerSt {
		t.Errorf("WorkIndexKwhPerSt after round trip = %v, want %v", back.WorkIndexKwhPerSt, s.WorkIndexKwhPerSt)
	}
	if back.Feed80Um != s.Feed80Um || back.Product80Um != s.Product80Um {
		t.Errorf("sizes after round trip = %v/%v, want %v/%v", back.Feed80Um, back.Product80Um, s.Feed80Um, s.Product80Um)
	}
}

// TestEffectiveSummary reports the normalised sizes used by the kernel.
func TestEffectiveSummary(t *testing.T) {
	s := DefaultSpec()
	sum := s.EffectiveSummary()
	if !strings.Contains(sum, "F=2000.000 um") {
		t.Errorf("EffectiveSummary = %q, want normalised F=2000", sum)
	}
	if !strings.Contains(sum, "P=75.000 um") {
		t.Errorf("EffectiveSummary = %q, want normalised P=75", sum)
	}
}

// TestUnitConversionHelpers checks the unit helpers used across the tool.
func TestUnitConversionHelpers(t *testing.T) {
	if f := KwhPerShortTonToKwhPerTonne(1.0); math.Abs(f-1.102311310924388) > 1e-12 {
		t.Errorf("kWh/st -> kWh/t factor = %v, want 1.102311310924388", f)
	}
	if v := KwhPerTonneToKwhPerCubicMeter(10.0, 2.65); v != 26.5 {
		t.Errorf("kWh/t -> kWh/m^3 = %v, want 26.5", v)
	}
	if gu, err := ParseGrainUnit("mm"); err != nil || gu != GrainMillimeter {
		t.Errorf("ParseGrainUnit(mm) = %v/%v, want GrainMillimeter", gu, err)
	}
	if gu, err := ParseGrainUnit("um"); err != nil || gu != GrainMicron {
		t.Errorf("ParseGrainUnit(um) = %v/%v, want GrainMicron", gu, err)
	}
}

// TestFieldsListing checks the spec field listing covers the key inputs.
func TestFieldsListing(t *testing.T) {
	fields := DefaultSpec().Fields()
	if len(fields) < 8 {
		t.Fatalf("Fields() returned %d pairs, want >= 8", len(fields))
	}
	if fields[0][0] != "label" {
		t.Errorf("first field = %q, want label", fields[0][0])
	}
}
