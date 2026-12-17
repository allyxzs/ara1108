package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Session is what the person tells the agent before a mindful meal.
// It is practical support only: no diagnosis, no prescribed diet,
// no calorie targets (see the honest limits in the UI and READMEs).
type Session struct {
	MinutesAvailable int      `json:"minutesAvailable"`
	Hunger           int      `json:"hunger"` // 1 (not hungry) .. 10 (very hungry)
	Stress           int      `json:"stress"` // 1 (calm) .. 5 (very stressed)
	Setting          string   `json:"setting,omitempty"`
	Distractions     []string `json:"distractions"`
}

type Step struct {
	ID       string  `json:"id"` // pause_breathe|observe|first_bites|midpoint_check|gratitude_close
	Seconds  int     `json:"seconds"`
	Minutes  float64 `json:"minutes"`
	StartSec int     `json:"startSecond"`
	EndSec   int     `json:"endSecond"`
}

type Checkpoint struct {
	AtSecond int    `json:"atSecond"`
	StepID   string `json:"stepId"`
	Prompt   string `json:"prompt"` // i18n key suffix, e.g. cp_pause_breathe
}

type ChecklistItem struct {
	Code   string `json:"code"`   // i18n key suffix, e.g. chk_phone
	Source string `json:"source"` // distraction that caused it, or "base"
}

type Plan struct {
	Agent         string          `json:"agent"`
	Date          string          `json:"date"`
	Session       Session         `json:"session"`
	TotalSeconds  int             `json:"totalSeconds"`
	Steps         []Step          `json:"steps"`
	Checkpoints   []Checkpoint    `json:"checkpoints"`
	Checklist     []ChecklistItem `json:"checklist"`
	Readiness     int             `json:"readiness"`     // 0..100
	ReadinessBand string          `json:"readinessBand"` // ready|gentle_adjust|slow_down
	Adjustments   []string        `json:"adjustments"`   // i18n key suffixes, e.g. adj_high_stress
}

var knownDistractions = map[string]bool{
	"phone": true, "tv": true, "computer": true, "work": true,
	"noise": true, "people": true, "notifications": true,
}

var knownSettings = map[string]bool{
	"": true, "home": true, "work": true, "restaurant": true,
	"outdoors": true, "other": true,
}

var stepIDs = []string{"pause_breathe", "observe", "first_bites", "midpoint_check", "gratitude_close"}

// stepWeights returns deterministic allocation weights, gently adjusted
// by stress (more breathing), hunger (more time on the first bites when
// very hungry; more observing when barely hungry) and short sessions
// (protect the pause and the closing).
func stepWeights(s Session) []float64 {
	w := []float64{12, 15, 38, 20, 15}
	if s.Stress >= 4 {
		w[0] += 8
		w[2] -= 4
		w[3] -= 2
		w[4] += 2
	} else if s.Stress == 3 {
		w[0] += 3
		w[2] -= 3
	}
	if s.Hunger >= 8 {
		w[2] += 6
		w[1] -= 4
		w[3] -= 2
	} else if s.Hunger <= 3 {
		w[1] += 6
		w[2] -= 6
	}
	if s.MinutesAvailable <= 8 {
		w[0] += 4
		w[4] += 3
		w[2] -= 7
	}
	for i := range w {
		if w[i] < 4 {
			w[i] = 4
		}
	}
	return w
}

// allocate splits totalSec across the steps: a 20s floor each, the rest by
// weight, remainders to the largest fractional parts. Sum is exact.
func allocate(totalSec int, weights []float64) []int {
	n := len(weights)
	const floor = 20
	out := make([]int, n)
	rest := totalSec - floor*n
	var wsum float64
	for _, w := range weights {
		wsum += w
	}
	type frac struct {
		i int
		f float64
	}
	fracs := make([]frac, n)
	used := 0
	for i, w := range weights {
		exact := float64(rest) * w / wsum
		base := int(math.Floor(exact))
		out[i] = floor + base
		used += base
		fracs[i] = frac{i, exact - float64(base)}
	}
	sort.SliceStable(fracs, func(a, b int) bool { return fracs[a].f > fracs[b].f })
	for k := 0; k < rest-used; k++ {
		out[fracs[k%n].i]++
	}
	return out
}

// ReadinessScore is a gentle, transparent 0..100 score: calm, moderate
// hunger, enough time and few distractions raise it. It is not a health
// assessment of any kind.
func ReadinessScore(s Session) int {
	score := 100
	score -= (s.Stress - 1) * 8
	if s.Hunger >= 8 {
		score -= (s.Hunger - 7) * 6
	}
	if s.Hunger <= 3 {
		score -= (4 - s.Hunger) * 5
	}
	switch {
	case s.MinutesAvailable < 8:
		score -= 15
	case s.MinutesAvailable < 12:
		score -= 7
	case s.MinutesAvailable >= 25:
		score += 3
	}
	score -= len(s.Distractions) * 6
	if score < 5 {
		score = 5
	}
	if score > 98 {
		score = 98
	}
	return score
}

func readinessBand(score int) string {
	switch {
	case score >= 75:
		return "ready"
	case score >= 50:
		return "gentle_adjust"
	default:
		return "slow_down"
	}
}

func validate(s Session) (Session, error) {
	if s.MinutesAvailable < 3 || s.MinutesAvailable > 90 {
		return s, fmt.Errorf("minutesAvailable must be between 3 and 90")
	}
	if s.Hunger < 1 || s.Hunger > 10 {
		return s, fmt.Errorf("hunger must be between 1 and 10")
	}
	if s.Stress < 1 || s.Stress > 5 {
		return s, fmt.Errorf("stress must be between 1 and 5")
	}
	s.Setting = strings.ToLower(strings.TrimSpace(s.Setting))
	if !knownSettings[s.Setting] {
		return s, fmt.Errorf("setting must be one of home, work, restaurant, outdoors, other")
	}
	seen := map[string]bool{}
	clean := []string{}
	for _, d := range s.Distractions {
		d = strings.ToLower(strings.TrimSpace(d))
		if d == "" {
			continue
		}
		if !knownDistractions[d] {
			return s, fmt.Errorf("unknown distraction %q (use phone, tv, computer, work, noise, people, notifications)", d)
		}
		if !seen[d] {
			seen[d] = true
			clean = append(clean, d)
		}
	}
	sort.Strings(clean)
	s.Distractions = clean
	return s, nil
}

// BuildPlan turns a session into a timed, checkpointed mindful-eating plan.
func BuildPlan(input Session) (Plan, error) {
	s, err := validate(input)
	if err != nil {
		return Plan{}, err
	}
	total := s.MinutesAvailable * 60
	secs := allocate(total, stepWeights(s))
	p := Plan{Agent: "ara1108", Date: "2026-12-17", Session: s, TotalSeconds: total}
	at := 0
	for i, id := range stepIDs {
		p.Steps = append(p.Steps, Step{
			ID: id, Seconds: secs[i], Minutes: math.Round(float64(secs[i])/60*10) / 10,
			StartSec: at, EndSec: at + secs[i],
		})
		p.Checkpoints = append(p.Checkpoints, Checkpoint{AtSecond: at, StepID: id, Prompt: "cp_" + id})
		at += secs[i]
	}
	// One extra mid-meal checkpoint halfway through the first-bites step.
	fb := p.Steps[2]
	p.Checkpoints = append(p.Checkpoints, Checkpoint{
		AtSecond: fb.StartSec + fb.Seconds/2, StepID: fb.ID, Prompt: "cp_halfway",
	})
	sort.SliceStable(p.Checkpoints, func(i, j int) bool {
		return p.Checkpoints[i].AtSecond < p.Checkpoints[j].AtSecond
	})

	p.Checklist = []ChecklistItem{
		{Code: "chk_sit", Source: "base"},
		{Code: "chk_water", Source: "base"},
		{Code: "chk_plate", Source: "base"},
	}
	for _, d := range s.Distractions {
		p.Checklist = append(p.Checklist, ChecklistItem{Code: "chk_" + d, Source: d})
	}

	p.Readiness = ReadinessScore(s)
	p.ReadinessBand = readinessBand(p.Readiness)

	if s.Stress >= 4 {
		p.Adjustments = append(p.Adjustments, "adj_high_stress")
	}
	if s.Hunger >= 8 {
		p.Adjustments = append(p.Adjustments, "adj_very_hungry")
	}
	if s.Hunger <= 3 {
		p.Adjustments = append(p.Adjustments, "adj_low_hunger")
	}
	if s.MinutesAvailable <= 8 {
		p.Adjustments = append(p.Adjustments, "adj_short_time")
	}
	if s.MinutesAvailable >= 30 {
		p.Adjustments = append(p.Adjustments, "adj_long_time")
	}
	if len(s.Distractions) >= 3 {
		p.Adjustments = append(p.Adjustments, "adj_many_distractions")
	}
	if len(p.Adjustments) == 0 {
		p.Adjustments = append(p.Adjustments, "adj_balanced")
	}
	return p, nil
}

// DemoSession is the fixed, fictional offline demo session (2026-12-17).
func DemoSession() Session {
	return Session{MinutesAvailable: 20, Hunger: 7, Stress: 3, Setting: "home",
		Distractions: []string{"phone", "tv"}}
}
