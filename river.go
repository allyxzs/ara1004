package main

import (
	"fmt"
	"math"
)

// River Lab core: a simplified, educational, deterministic model.
//
// Formulas (documented, standard textbook forms):
//   - Manning (SI): V = (1/n) * R^(2/3) * S^(1/2), Q = V * A,
//     with A = width*depth, wetted perimeter P = width + 2*depth, R = A/P.
//   - Froude number: Fr = V / sqrt(g * depth).
//   - Bed shear stress: tau = rho * g * R * S.
//   - Meyer-Peter & Muller bedload capacity (simplified):
//     theta = tau / ((rho_s - rho) * g * d50),
//     q_b = 8 * sqrt((s-1) * g * d50^3) * max(0, theta - 0.047)^1.5  [m2/s]
//   - Runoff peak (SCS metric form): Qp = 0.208 * catchment_km2 * excess_mm / tp_h,
//     excess_mm = rainfall_mm * runoff_coefficient, tp = 0.6*duration_h + 1.
//   - Hydrograph shape: simplified gamma curve q(t) = Qp * x^2 * e^(2(1-x)),
//     x = t/tp, added to the base discharge.
//   - Peak depth: Manning inverted by bisection for the peak discharge,
//     holding width, slope and roughness fixed.
//
// Limits: rectangular channel, steady uniform flow, no tributaries, no
// infiltration dynamics, no calibration. This is an educational simulator;
// it does not replace official agencies or a hydrological study.

const (
	gravity      = 9.81
	waterDensity = 1000.0
	sedDensity   = 2650.0
)

type Input struct {
	Name              string  `json:"name,omitempty"`
	WidthM            float64 `json:"width_m"`
	DepthM            float64 `json:"depth_m"`
	Slope             float64 `json:"slope"` // m/m
	ManningN          float64 `json:"manning_n"`
	RainfallMM        float64 `json:"rainfall_mm"`
	DurationH         float64 `json:"duration_h"`
	CatchmentKm2      float64 `json:"catchment_km2"`
	RunoffCoefficient float64 `json:"runoff_coefficient"`
	BankfullDepthM    float64 `json:"bankfull_depth_m"`
	D50MM             float64 `json:"d50_mm"`
}

type Point struct {
	Hour float64 `json:"hour"`
	Q    float64 `json:"q_m3s"`
}

type Result struct {
	Name            string  `json:"name,omitempty"`
	AreaM2          float64 `json:"area_m2"`
	HydraulicRadius float64 `json:"hydraulic_radius_m"`
	VelocityMS      float64 `json:"velocity_ms"`
	DischargeM3S    float64 `json:"discharge_m3s"`
	Froude          float64 `json:"froude"`
	Regime          string  `json:"regime"` // subcritical | critical | supercritical
	ShearPa         float64 `json:"shear_pa"`
	ShieldsTheta    float64 `json:"shields_theta"`
	BedloadKgS      float64 `json:"bedload_kg_s"`
	RunoffPeakM3S   float64 `json:"runoff_peak_m3s"`
	TimeToPeakH     float64 `json:"time_to_peak_h"`
	PeakDischarge   float64 `json:"peak_discharge_m3s"`
	PeakDepthM      float64 `json:"peak_depth_m"`
	BankfullRatio   float64 `json:"bankfull_ratio"`
	FloodRisk       string  `json:"flood_risk"` // low | moderate | high | overtopping
	Hydrograph      []Point `json:"hydrograph"`
}

func (in Input) Validate() error {
	checks := []struct {
		name string
		v    float64
		lo   float64
		hi   float64
	}{
		{"width_m", in.WidthM, 0.1, 5000},
		{"depth_m", in.DepthM, 0.01, 100},
		{"slope", in.Slope, 0.000001, 0.5},
		{"manning_n", in.ManningN, 0.01, 0.3},
		{"rainfall_mm", in.RainfallMM, 0, 1000},
		{"duration_h", in.DurationH, 0.1, 168},
		{"catchment_km2", in.CatchmentKm2, 0.01, 100000},
		{"runoff_coefficient", in.RunoffCoefficient, 0, 1},
		{"bankfull_depth_m", in.BankfullDepthM, 0.05, 200},
		{"d50_mm", in.D50MM, 0.05, 1000},
	}
	for _, c := range checks {
		if math.IsNaN(c.v) || math.IsInf(c.v, 0) || c.v < c.lo || c.v > c.hi {
			return fmt.Errorf("%s must be between %g and %g (got %g)", c.name, c.lo, c.hi, c.v)
		}
	}
	return nil
}

// manningQ returns discharge for a rectangular channel at a given depth.
func manningQ(width, depth, slope, n float64) float64 {
	a := width * depth
	p := width + 2*depth
	r := a / p
	v := (1 / n) * math.Pow(r, 2.0/3.0) * math.Sqrt(slope)
	return v * a
}

// depthForQ inverts Manning by bisection (monotonic in depth).
func depthForQ(width, slope, n, q float64) float64 {
	lo, hi := 0.0, 1.0
	for manningQ(width, hi, slope, n) < q && hi < 10000 {
		hi *= 2
	}
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if manningQ(width, mid, slope, n) < q {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

func Simulate(in Input) (Result, error) {
	if err := in.Validate(); err != nil {
		return Result{}, err
	}
	a := in.WidthM * in.DepthM
	p := in.WidthM + 2*in.DepthM
	r := a / p
	v := (1 / in.ManningN) * math.Pow(r, 2.0/3.0) * math.Sqrt(in.Slope)
	q := v * a
	fr := v / math.Sqrt(gravity*in.DepthM)
	regime := "subcritical"
	if fr > 1.05 {
		regime = "supercritical"
	} else if fr >= 0.95 {
		regime = "critical"
	}
	tau := waterDensity * gravity * r * in.Slope
	d50 := in.D50MM / 1000
	theta := tau / ((sedDensity - waterDensity) * gravity * d50)
	bedload := 0.0
	if theta > 0.047 {
		s := sedDensity / waterDensity
		qb := 8 * math.Sqrt((s-1)*gravity*math.Pow(d50, 3)) * math.Pow(theta-0.047, 1.5)
		bedload = qb * in.WidthM * sedDensity
	}
	tp := 0.6*in.DurationH + 1
	excess := in.RainfallMM * in.RunoffCoefficient
	qp := 0.208 * in.CatchmentKm2 * excess / tp

	hydro := make([]Point, 0, 25)
	peak := q
	for h := 0; h <= 24; h++ {
		t := float64(h)
		runoff := 0.0
		if qp > 0 && t > 0 {
			x := t / tp
			runoff = qp * x * x * math.Exp(2*(1-x))
		}
		total := q + runoff
		if total > peak {
			peak = total
		}
		hydro = append(hydro, Point{Hour: t, Q: round3(total)})
	}
	peakDepth := depthForQ(in.WidthM, in.Slope, in.ManningN, peak)
	ratio := peakDepth / in.BankfullDepthM
	risk := "low"
	switch {
	case ratio >= 1:
		risk = "overtopping"
	case ratio >= 0.85:
		risk = "high"
	case ratio >= 0.65:
		risk = "moderate"
	}
	return Result{
		Name: in.Name, AreaM2: round3(a), HydraulicRadius: round3(r),
		VelocityMS: round3(v), DischargeM3S: round3(q), Froude: round3(fr),
		Regime: regime, ShearPa: round3(tau), ShieldsTheta: round4(theta),
		BedloadKgS: round3(bedload), RunoffPeakM3S: round3(qp),
		TimeToPeakH: round3(tp), PeakDischarge: round3(peak),
		PeakDepthM: round3(peakDepth), BankfullRatio: round3(ratio),
		FloodRisk: risk, Hydrograph: hydro,
	}, nil
}

func round3(x float64) float64 { return math.Round(x*1000) / 1000 }
func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

// DemoInput is the fixed, fictional reference river (deterministic demo).
func DemoInput() Input {
	return Input{
		Name: "Violet Creek (fictional)", WidthM: 12, DepthM: 1.8,
		Slope: 0.0015, ManningN: 0.035, RainfallMM: 45, DurationH: 6,
		CatchmentKm2: 18, RunoffCoefficient: 0.35, BankfullDepthM: 2.6, D50MM: 25,
	}
}

// Scenarios runs the same river under four rainfall experiments.
func Scenarios() []Result {
	base := DemoInput()
	names := []string{"dry", "light rain", "storm", "extreme storm"}
	rains := []float64{0, 15, 45, 110}
	out := make([]Result, 0, len(rains))
	for i, rain := range rains {
		in := base
		in.Name = names[i]
		in.RainfallMM = rain
		res, err := Simulate(in)
		if err == nil {
			out = append(out, res)
		}
	}
	return out
}
