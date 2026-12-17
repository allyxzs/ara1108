package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the demo plan's step minutes as coral bars,
// deterministic byte-for-byte.
func ChartSVG(p Plan) string {
	labels := map[string]string{
		"pause_breathe": "Pause & breathe", "observe": "Observe",
		"first_bites": "First bites", "midpoint_check": "Mid-meal check",
		"gratitude_close": "Gratitude close",
	}
	colors := []string{"#fda4af", "#fb7185", "#f43f5e", "#e11d48", "#9f1239"}
	maxSec := 1
	for _, s := range p.Steps {
		if s.Seconds > maxSec {
			maxSec = s.Seconds
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Mindful eating steps by minutes">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#1c0a12"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#fff1f2">ARA 1108 — Demo plan steps (20 min)</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="40" y="76" font-family="monospace" font-size="15" fill="#fda4af">readiness %d/100 · hunger %d/10 · stress %d/5 · distractions: %s</text>`+"\n",
		p.Readiness, p.Session.Hunger, p.Session.Stress, strings.Join(p.Session.Distractions, ", ")))
	for i, s := range p.Steps {
		y := 104 + i*66
		w := float64(s.Seconds) / float64(maxSec) * 470
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#ffe4e6">%s</text>`, y+23, labels[s.ID]))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="%.1f" height="34" rx="17" fill="%s"/>`, y, w, colors[i%len(colors)]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%s</text>`+"\n",
			262+w, y+23, mmss(s.Seconds)))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
