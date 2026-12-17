package main

import (
	"math"
	"strings"
	"testing"
)

func TestManningKnownValues(t *testing.T) {
	// width 10, depth 2, slope 0.001, n 0.03: A=20, P=14, R=1.4286,
	// V = (1/0.03)*R^(2/3)*sqrt(0.001) ~= 1.33 m/s, Q ~= 26.6 m3/s.
	in := DemoInput()
	in.WidthM, in.DepthM, in.Slope, in.ManningN, in.RainfallMM = 10, 2, 0.001, 0.03, 0
	in.BankfullDepthM = 4
	res, err := Simulate(in)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.VelocityMS-1.33) > 0.02 || math.Abs(res.DischargeM3S-26.6) > 0.4 {
		t.Fatalf("velocity %.3f discharge %.3f", res.VelocityMS, res.DischargeM3S)
	}
	if res.Regime != "subcritical" || res.FloodRisk != "low" {
		t.Fatalf("regime %s risk %s", res.Regime, res.FloodRisk)
	}
}

func TestRainRaisesPeakAndRisk(t *testing.T) {
	dry := DemoInput()
	dry.RainfallMM = 0
	storm := DemoInput()
	storm.RainfallMM = 160
	d, _ := Simulate(dry)
	s, _ := Simulate(storm)
	if !(s.PeakDischarge > d.PeakDischarge && s.PeakDepthM > d.PeakDepthM) {
		t.Fatalf("peak did not rise: dry %.2f storm %.2f", d.PeakDischarge, s.PeakDischarge)
	}
	if s.FloodRisk != "overtopping" {
		t.Fatalf("expected overtopping, got %s (ratio %.2f)", s.FloodRisk, s.BankfullRatio)
	}
	if len(s.Hydrograph) != 25 || s.Hydrograph[0].Q != s.DischargeM3S {
		t.Fatalf("hydrograph shape wrong: %d points", len(s.Hydrograph))
	}
}

func TestDepthInversionRoundTrip(t *testing.T) {
	q := manningQ(12, 2.3, 0.0015, 0.035)
	if got := depthForQ(12, 0.0015, 0.035, q); math.Abs(got-2.3) > 0.001 {
		t.Fatalf("depthForQ = %.4f, want 2.3", got)
	}
}

func TestSedimentThreshold(t *testing.T) {
	calm := DemoInput()
	calm.Slope = 0.00005 // shear below Shields critical -> no bedload
	res, err := Simulate(calm)
	if err != nil {
		t.Fatal(err)
	}
	if res.BedloadKgS != 0 {
		t.Fatalf("expected zero bedload, got %v", res.BedloadKgS)
	}
	steep := DemoInput()
	steep.Slope = 0.02
	res2, _ := Simulate(steep)
	if res2.BedloadKgS <= 0 || res2.Regime != "supercritical" {
		t.Fatalf("steep: bedload %v regime %s", res2.BedloadKgS, res2.Regime)
	}
}

func TestValidationRejectsBadInput(t *testing.T) {
	for _, mutate := range []func(*Input){
		func(in *Input) { in.WidthM = 0 },
		func(in *Input) { in.ManningN = 0 },
		func(in *Input) { in.RunoffCoefficient = 1.5 },
		func(in *Input) { in.Slope = -1 },
		func(in *Input) { in.RainfallMM = math.NaN() },
	} {
		in := DemoInput()
		mutate(&in)
		if _, err := Simulate(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

func TestScenariosOrderedAndDemoTrilingual(t *testing.T) {
	sc := Scenarios()
	if len(sc) != 4 {
		t.Fatalf("want 4 scenarios, got %d", len(sc))
	}
	for i := 1; i < len(sc); i++ {
		if sc[i].PeakDischarge <= sc[i-1].PeakDischarge {
			t.Fatalf("scenario peaks not increasing at %d", i)
		}
	}
	for _, lang := range []string{"en", "pt", "es"} {
		out := runDemo(lang)
		if !strings.Contains(out, labels[lang]["title"]) || !strings.Contains(out, "overtopping") {
			t.Fatalf("demo %s incomplete", lang)
		}
	}
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "River Lab") {
		t.Fatal("grafico not deterministic")
	}
}
