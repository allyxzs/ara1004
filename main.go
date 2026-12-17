package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const version = "1.0.0"
const port = 10040

const helpText = `ARA 1004 — River Lab
A fluvial laboratory bench: run river scenarios and experiments locally.

Usage:
  ara1004 demo [--lang en|pt|es]       deterministic offline demo (4 rainfall scenarios)
  ara1004 simulate <file.json>         simulate a river described in JSON
  ara1004 grafico [file]               hydrograph SVG of the demo (default assets/grafico.svg)
  ara1004 serve [port]                 web lab at http://127.0.0.1:10040
  ara1004 --version                    show version
  ara1004 help                         this help

Simplified educational model (Manning + SCS-style runoff peak). It does not
replace official agencies or a hydrological study. Everything runs locally;
no data leaves your machine.
`

var labels = map[string]map[string]string{
	"en": {"title": "River Lab — rainfall experiments on Violet Creek (fictional)", "scenario": "scenario", "rain": "rain mm", "base": "base Q m3/s", "peak": "peak Q m3/s", "depth": "peak depth m", "risk": "flood risk", "velocity": "velocity m/s", "regime": "regime", "bedload": "bedload kg/s", "note": "Educational simplified model — not a substitute for official agencies or a hydrological study."},
	"pt": {"title": "Laboratório de Rios — experimentos de chuva no Córrego Violeta (fictício)", "scenario": "cenário", "rain": "chuva mm", "base": "Q base m3/s", "peak": "Q de pico m3/s", "depth": "profundidade de pico m", "risk": "risco de cheia", "velocity": "velocidade m/s", "regime": "regime", "bedload": "carga de fundo kg/s", "note": "Modelo educacional simplificado — não substitui órgãos oficiais nem estudo hidrológico."},
	"es": {"title": "Laboratorio de Ríos — experimentos de lluvia en el Arroyo Violeta (ficticio)", "scenario": "escenario", "rain": "lluvia mm", "base": "Q base m3/s", "peak": "Q pico m3/s", "depth": "profundidad pico m", "risk": "riesgo de crecida", "velocity": "velocidad m/s", "regime": "régimen", "bedload": "carga de fondo kg/s", "note": "Modelo educativo simplificado — no sustituye a organismos oficiales ni a un estudio hidrológico."},
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if _, ok := labels[args[i+1]]; ok {
				return args[i+1]
			}
		}
		if strings.HasPrefix(a, "--lang=") {
			l := strings.TrimPrefix(a, "--lang=")
			if _, ok := labels[l]; ok {
				return l
			}
		}
	}
	return "en"
}

func runDemo(lang string) string {
	l := labels[lang]
	rains := []float64{0, 15, 45, 110}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\n", l["title"])
	fmt.Fprintf(&b, "%-16s %8s %12s %12s %16s  %s\n", l["scenario"], l["rain"], l["base"], l["peak"], l["depth"], l["risk"])
	for i, r := range Scenarios() {
		fmt.Fprintf(&b, "%-16s %8.0f %12.2f %12.2f %16.2f  %s\n", r.Name, rains[i], r.DischargeM3S, r.PeakDischarge, r.PeakDepthM, r.FloodRisk)
	}
	base, _ := Simulate(DemoInput())
	fmt.Fprintf(&b, "\n%s: %.2f | %s: %s (Fr %.2f) | %s: %.3f\n", l["velocity"], base.VelocityMS, l["regime"], base.Regime, base.Froude, l["bedload"], base.BedloadKgS)
	fmt.Fprintf(&b, "%s\n", l["note"])
	return b.String()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, helpText)
		return
	}
	switch args[0] {
	case "help", "-h", "--help":
		io.WriteString(os.Stdout, helpText)
	case "--version", "-v", "version":
		fmt.Printf("ARA 1004 River Lab %s\n", version)
	case "demo":
		fmt.Print(runDemo(langArg(args[1:])))
	case "simulate":
		if len(args) < 2 {
			fail(fmt.Errorf("usage: ara1004 simulate <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fail(fmt.Errorf("invalid JSON: %w", err))
		}
		res, err := Simulate(in)
		if err != nil {
			fail(err)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		dest := "assets/grafico.svg"
		if len(args) > 1 {
			dest = args[1]
		}
		if err := os.WriteFile(dest, []byte(graficoSVG()), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", dest)
	case "serve":
		p := port
		if len(args) > 1 {
			var parsed int
			if _, err := fmt.Sscanf(args[1], "%d", &parsed); err == nil && parsed > 0 {
				p = parsed
			}
		}
		if err := serve(p); err != nil {
			fail(err)
		}
	default:
		fail(fmt.Errorf("unknown command %q (try: ara1004 help)", args[0]))
	}
}
