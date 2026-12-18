package main

import (
	"fmt"
	"strings"
)

// Deterministic SVG chart: harvest bars per demo system (shelf rows).
func chartSVG() string {
	sum, _ := assess(demoSystems())
	maxKg := 0.0
	for _, a := range sum.Ranking {
		if a.AnnualKg > maxKg {
			maxKg = a.AnnualKg
		}
	}
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 960 460\" font-family=\"system-ui,sans-serif\">\n")
	b.WriteString("<rect width=\"960\" height=\"460\" fill=\"#02141c\"/>\n")
	b.WriteString("<text x=\"40\" y=\"48\" font-size=\"26\" font-weight=\"700\" fill=\"#f8fafc\">ARA 2060 — Food futures shelves (kg/yr)</text>\n")
	for i, a := range sum.Ranking {
		y := 84 + i*68
		w := a.AnnualKg / maxKg * 820
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"16\" fill=\"#e2e8f0\">%s · score %.1f · protein %.0f kg</text>\n",
			y, a.Name, a.Score, a.ProteinKg)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"880\" height=\"24\" rx=\"8\" fill=\"rgba(255,255,255,0.08)\"/>\n", y+10)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"%.1f\" height=\"24\" rx=\"8\" fill=\"#22d3ee\"/>\n", y+10, w)
		for k := 0; k < a.Layers && k < 12; k++ {
			fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"%d\" r=\"7\" fill=\"#4ade80\"/>\n", 64+k*26, y+22)
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
