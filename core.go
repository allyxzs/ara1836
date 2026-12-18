package main

import (
	"fmt"
	"math"
	"sort"
)

type Checkin struct {
	Place   string `json:"place"`
	Planned string `json:"planned"`
	Done    bool   `json:"done"`
	Contact string `json:"contact"`
}
type Document struct {
	Name     string `json:"name"`
	BackedUp bool   `json:"backed_up"`
}
type Input struct {
	Traveler       string     `json:"traveler"`
	Reference      string     `json:"reference"`
	HoursSinceLast float64    `json:"hours_since_last"`
	Checkins       []Checkin  `json:"checkins"`
	Contacts       []string   `json:"contacts"`
	Documents      []Document `json:"documents"`
}
type Card struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Result struct {
	Score      int      `json:"score"`
	Band       string   `json:"band"`
	Done       int      `json:"done"`
	Total      int      `json:"total"`
	Overdue    int      `json:"overdue"`
	Contacts   int      `json:"contacts"`
	BackupPct  float64  `json:"backup_pct"`
	NextAction string   `json:"next_action"`
	Cards      []Card   `json:"cards"`
	Items      []string `json:"items"`
	Alerts     []string `json:"alerts"`
}

func DemoInput() Input {
	return Input{Traveler: "Solo traveler (fictional)", Reference: "2026-12-18T18:00", HoursSinceLast: 9,
		Checkins: []Checkin{
			{"Arrival hostel", "2026-12-15T20:00", true, "Marta"},
			{"Old town walk", "2026-12-16T18:00", true, "Marta"},
			{"Night train", "2026-12-17T08:00", true, "Leo"},
			{"Mountain village", "2026-12-18T09:00", true, "Marta"},
			{"Lake ferry", "2026-12-18T12:00", false, "Leo"},
			{"Next city arrival", "2026-12-19T20:00", false, "Marta"},
		},
		Contacts: []string{"Marta (sister)", "Leo (friend)"},
		Documents: []Document{{"Passport", true}, {"Insurance", true}, {"Cards", true}, {"Bookings", true}, {"Driver license", false}}}
}

func Analyze(in Input) Result {
	r := Result{Total: len(in.Checkins), Contacts: len(in.Contacts)}
	backed := 0
	for _, d := range in.Documents {
		if d.BackedUp {
			backed++
		}
	}
	if len(in.Documents) > 0 {
		r.BackupPct = 100 * float64(backed) / float64(len(in.Documents))
	}
	items := []string{}
	sorted := append([]Checkin{}, in.Checkins...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Planned < sorted[j].Planned })
	for _, c := range sorted {
		status := "planned"
		if c.Done {
			status = "done"
			r.Done++
		} else if in.Reference != "" && c.Planned < in.Reference {
			status = "OVERDUE"
			r.Overdue++
		}
		items = append(items, fmt.Sprintf("%s · %s · %s · notify %s", c.Planned, c.Place, status, c.Contact))
	}
	completion := 0.0
	if r.Total > 0 {
		completion = 35 * float64(r.Done) / float64(r.Total)
	}
	contactPts := 20 * math.Min(float64(r.Contacts), 2) / 2
	recency := 0.0
	switch {
	case in.HoursSinceLast <= 6:
		recency = 20
	case in.HoursSinceLast <= 12:
		recency = 15
	case in.HoursSinceLast <= 24:
		recency = 8
	}
	score := completion + contactPts + 25*r.BackupPct/100 + recency - 5*float64(r.Overdue)
	r.Score = int(math.Round(math.Max(0, math.Min(100, score))))
	switch {
	case r.Score >= 80:
		r.Band = "ready"
	case r.Score >= 55:
		r.Band = "steady"
	default:
		r.Band = "attention"
	}
	alerts := []string{}
	if r.Overdue > 0 {
		alerts = append(alerts, "alert_overdue")
	}
	if in.HoursSinceLast > 24 {
		alerts = append(alerts, "alert_silence")
	}
	if r.Contacts < 2 {
		alerts = append(alerts, "alert_contacts")
	}
	if r.BackupPct < 100 {
		alerts = append(alerts, "alert_docs")
	}
	switch {
	case r.Overdue > 0:
		r.NextAction = "contact_now"
	case r.Contacts < 2:
		r.NextAction = "add_contact"
	case r.BackupPct < 100:
		r.NextAction = "backup_docs"
	default:
		r.NextAction = "keep_rhythm"
	}
	r.Items, r.Alerts = items, alerts
	r.Cards = []Card{{"score", fmt.Sprint(r.Score)}, {"band", "@" + r.Band},
		{"done", fmt.Sprintf("%d/%d", r.Done, r.Total)}, {"overdue", fmt.Sprint(r.Overdue)},
		{"contacts", fmt.Sprint(r.Contacts)}, {"backup", fmt.Sprintf("%.0f%%", r.BackupPct)},
		{"next", "@" + r.NextAction}}
	return r
}

func Report(r Result) string {
	s := fmt.Sprintf("ARA 1836 — Solo Travel Safety Notebook (demo, 2026-12-18)\n")
	for _, it := range r.Items {
		s += "- " + it + "\n"
	}
	s += fmt.Sprintf("score %d (%s) · check-ins %d/%d · overdue %d · contacts %d · document backup %.0f%% · next: %s\n",
		r.Score, r.Band, r.Done, r.Total, r.Overdue, r.Contacts, r.BackupPct, r.NextAction)
	return s
}
