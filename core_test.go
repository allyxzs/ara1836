package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoScore(t *testing.T) {
	r := Analyze(DemoInput())
	if r.Done != 4 || r.Total != 6 || r.Overdue != 1 || r.Contacts != 2 {
		t.Fatalf("demo counts wrong: %+v", r)
	}
	if r.BackupPct != 80 || r.NextAction != "contact_now" {
		t.Fatalf("backup/next wrong: %+v", r)
	}
	if r.Score < 60 || r.Score > 90 {
		t.Fatalf("score out of expected band: %d", r.Score)
	}
}
func TestPerfectAndEmpty(t *testing.T) {
	perfect := Analyze(Input{Reference: "2026-12-18T18:00", HoursSinceLast: 2,
		Checkins:  []Checkin{{"A", "2026-12-18T09:00", true, "M"}},
		Contacts:  []string{"M", "L"},
		Documents: []Document{{"Passport", true}}})
	if perfect.Score != 100 || perfect.Band != "ready" || len(perfect.Alerts) != 0 {
		t.Fatalf("perfect wrong: %+v", perfect)
	}
	empty := Analyze(Input{HoursSinceLast: 99})
	if empty.Score != 0 || empty.Band != "attention" {
		t.Fatalf("empty wrong: %+v", empty)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	g1, g2 := GraficoSVG(Analyze(DemoInput())), GraficoSVG(Analyze(DemoInput()))
	if g1 != g2 || !strings.Contains(g1, "ARA 1836") {
		t.Fatal("grafico not deterministic")
	}
}
func TestTrilingual(t *testing.T) {
	for _, s := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	for _, k := range []string{"title", "run", "score", "next", "alert_overdue", "f_total"} {
		if c := strings.Count(paginaHTML, `"`+k+`":`); c != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", k, c)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
