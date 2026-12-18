package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders wasted upward lumens per fixture, deterministic byte-for-byte.
func ChartSVG(fixtures []Fixture) string {
	s, _ := Audit(fixtures)
	rs := append([]FixtureReport(nil), s.Reports...)
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].WastedLumens > rs[j].WastedLumens })
	colors := map[string]string{"A": "#34d399", "B": "#a3e635", "C": "#fbbf24", "D": "#fb923c", "E": "#ef4444"}
	max := 1.0
	for _, r := range rs {
		if r.WastedLumens > max {
			max = r.WastedLumens
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 500" role="img" aria-label="Wasted upward lumens by fixture">` + "\n")
	b.WriteString(`<rect width="880" height="500" fill="#0b0a14"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#fef3c7">ARA 1492 — wasted upward light (lumens)</text>` + "\n")
	for i, r := range rs {
		y := 78 + i*66
		w := r.WastedLumens / max * 430
		b.WriteString(fmt.Sprintf(`<circle cx="58" cy="%d" r="11" fill="#fbbf24" opacity="%.2f"/>`, y+17, 0.25+r.WastedLumens/max*0.75))
		b.WriteString(fmt.Sprintf(`<text x="82" y="%d" font-family="monospace" font-size="15" fill="#fde68a">%s</text>`, y+22, r.Name))
		b.WriteString(fmt.Sprintf(`<rect x="82" y="%d" width="%.1f" height="16" rx="8" fill="%s"/>`, y+30, w, colors[r.Grade]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.0f lm · %s %.0f</text>`+"\n", 94+w, y+43, r.WastedLumens, r.Grade, r.Score))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
