package main

import "fmt"

func GraficoSVG(r Result) string {
	completion := 0.0
	if r.Total > 0 {
		completion = 100 * float64(r.Done) / float64(r.Total)
	}
	bars := []struct {
		Label string
		Value float64
	}{{"Score", float64(r.Score)}, {"Check-ins done %", completion},
		{"Document backup %", r.BackupPct}, {"Contacts (of 2) %", 50 * float64(min(r.Contacts, 2))}}
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420" font-family="system-ui,sans-serif">` + "\n"
	s += `<rect width="760" height="420" rx="24" fill="#070b14"/>` + "\n"
	s += `<text x="36" y="52" fill="#f8fafc" font-size="24" font-weight="700">ARA 1836 — safety readiness</text>` + "\n"
	for i, b := range bars {
		y := 96 + i*76
		w := 560 * b.Value / 100
		s += fmt.Sprintf(`<text x="36" y="%d" fill="#cbd5e1" font-size="16">%s</text>`+"\n", y, b.Label)
		s += fmt.Sprintf(`<rect x="36" y="%d" width="560" height="26" rx="13" fill="#ffffff" opacity="0.12"/>`+"\n", y+10)
		s += fmt.Sprintf(`<rect x="36" y="%d" width="%.1f" height="26" rx="13" fill="#f87171"/>`+"\n", y+10, w)
		s += fmt.Sprintf(`<text x="612" y="%d" fill="#f8fafc" font-size="18" font-weight="700">%.0f</text>`+"\n", y+30, b.Value)
	}
	return s + "</svg>\n"
}
