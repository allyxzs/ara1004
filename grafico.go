package main

import (
	"fmt"
	"strings"
)

// graficoSVG draws the deterministic demo hydrographs (4 rainfall scenarios).
func graficoSVG() string {
	scenarios := Scenarios()
	colors := []string{"#8b7bb8", "#38bdf8", "#a78bfa", "#f472b6"}
	const w, h = 960, 540
	const left, right, top, bottom = 80, 40, 70, 70
	plotW := float64(w - left - right)
	plotH := float64(h - top - bottom)
	maxQ := 0.0
	for _, s := range scenarios {
		if s.PeakDischarge > maxQ {
			maxQ = s.PeakDischarge
		}
	}
	maxQ *= 1.15
	x := func(hour float64) float64 { return float64(left) + hour/24*plotW }
	y := func(q float64) float64 { return float64(top) + plotH - q/maxQ*plotH }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString(`<rect width="960" height="540" fill="#120e24"/>` + "\n")
	b.WriteString(`<text x="80" y="42" font-family="sans-serif" font-size="24" font-weight="700" fill="#ede9fe">ARA 1004 River Lab — demo hydrographs</text>` + "\n")
	b.WriteString(`<text x="80" y="64" font-family="sans-serif" font-size="13" fill="#a79fc7">Violet Creek (fictional) · same river, four rainfall experiments · Q (m3/s) over 24 h</text>` + "\n")
	for i := 0; i <= 4; i++ {
		q := maxQ * float64(i) / 4
		fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#2c2450" stroke-width="1"/>`+"\n", left, y(q), w-right, y(q))
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" font-family="sans-serif" font-size="12" fill="#a79fc7" text-anchor="end">%.0f</text>`+"\n", left-10, y(q)+4, q)
	}
	for hour := 0; hour <= 24; hour += 6 {
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="sans-serif" font-size="12" fill="#a79fc7" text-anchor="middle">%dh</text>`+"\n", x(float64(hour)), h-bottom+24, hour)
	}
	for i, s := range scenarios {
		pts := make([]string, 0, len(s.Hydrograph))
		for _, p := range s.Hydrograph {
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", x(p.Hour), y(p.Q)))
		}
		fmt.Fprintf(&b, `<polyline fill="none" stroke="%s" stroke-width="3" stroke-linejoin="round" points="%s"/>`+"\n", colors[i], strings.Join(pts, " "))
		ly := 96 + i*22
		fmt.Fprintf(&b, `<rect x="700" y="%d" width="18" height="5" fill="%s"/><text x="726" y="%d" font-family="sans-serif" font-size="13" fill="#ede9fe">%s — peak %.1f m3/s</text>`+"\n", ly-4, colors[i], ly, s.Name, s.PeakDischarge)
	}
	b.WriteString(`<text x="80" y="524" font-family="sans-serif" font-size="11" fill="#7c74a3">Simplified educational model (Manning + SCS-style runoff) — not a substitute for official agencies or a hydrological study.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
