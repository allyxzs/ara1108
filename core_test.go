package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoPlanExactAllocation(t *testing.T) {
	p, err := BuildPlan(DemoSession())
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Steps) != 5 || p.TotalSeconds != 1200 {
		t.Fatalf("steps/total: %+v", p)
	}
	sum := 0
	for i, s := range p.Steps {
		sum += s.Seconds
		if s.ID != stepIDs[i] || s.Seconds < 20 {
			t.Fatalf("step %d: %+v", i, s)
		}
		if i > 0 && s.StartSec != p.Steps[i-1].EndSec {
			t.Fatalf("gap before step %d", i)
		}
	}
	if sum != 1200 || p.Steps[4].EndSec != 1200 {
		t.Fatalf("sum %d", sum)
	}
	if len(p.Checkpoints) != 6 {
		t.Fatalf("checkpoints %d", len(p.Checkpoints))
	}
	for i := 1; i < len(p.Checkpoints); i++ {
		if p.Checkpoints[i].AtSecond < p.Checkpoints[i-1].AtSecond {
			t.Fatal("checkpoints not sorted")
		}
	}
	// phone + tv distractions must produce their checklist items.
	codes := map[string]bool{}
	for _, c := range p.Checklist {
		codes[c.Code] = true
	}
	for _, want := range []string{"chk_sit", "chk_water", "chk_plate", "chk_phone", "chk_tv"} {
		if !codes[want] {
			t.Errorf("checklist missing %s", want)
		}
	}
	if p.Readiness != ReadinessScore(DemoSession()) || p.ReadinessBand == "" {
		t.Fatalf("readiness %d %s", p.Readiness, p.ReadinessBand)
	}
}

func TestAllocationAlwaysExact(t *testing.T) {
	for _, mins := range []int{3, 5, 8, 12, 20, 45, 90} {
		for _, hunger := range []int{1, 5, 10} {
			for _, stress := range []int{1, 3, 5} {
				p, err := BuildPlan(Session{MinutesAvailable: mins, Hunger: hunger, Stress: stress})
				if err != nil {
					t.Fatal(err)
				}
				sum := 0
				for _, s := range p.Steps {
					sum += s.Seconds
				}
				if sum != mins*60 {
					t.Fatalf("mins=%d hunger=%d stress=%d sum=%d", mins, hunger, stress, sum)
				}
			}
		}
	}
}

func TestAdjustmentsAndWeights(t *testing.T) {
	stressed, _ := BuildPlan(Session{MinutesAvailable: 20, Hunger: 9, Stress: 5,
		Distractions: []string{"phone", "tv", "noise"}})
	joined := strings.Join(stressed.Adjustments, ",")
	for _, want := range []string{"adj_high_stress", "adj_very_hungry", "adj_many_distractions"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %s in %s", want, joined)
		}
	}
	calm, _ := BuildPlan(Session{MinutesAvailable: 20, Hunger: 6, Stress: 1})
	if stressed.Steps[0].Seconds <= calm.Steps[0].Seconds {
		t.Fatal("high stress should lengthen the breathing pause")
	}
	if stressed.Readiness >= calm.Readiness {
		t.Fatal("stressed/distracted readiness should be lower")
	}
	low, _ := BuildPlan(Session{MinutesAvailable: 6, Hunger: 2, Stress: 2})
	joined = strings.Join(low.Adjustments, ",")
	if !strings.Contains(joined, "adj_low_hunger") || !strings.Contains(joined, "adj_short_time") {
		t.Fatalf("low/short adjustments: %s", joined)
	}
	if low.Steps[1].Seconds <= calm.Steps[1].Seconds/3 {
		t.Fatal("observe step implausibly small for low hunger")
	}
}

func TestValidationErrors(t *testing.T) {
	bad := []Session{
		{MinutesAvailable: 2, Hunger: 5, Stress: 3},
		{MinutesAvailable: 91, Hunger: 5, Stress: 3},
		{MinutesAvailable: 20, Hunger: 0, Stress: 3},
		{MinutesAvailable: 20, Hunger: 11, Stress: 3},
		{MinutesAvailable: 20, Hunger: 5, Stress: 0},
		{MinutesAvailable: 20, Hunger: 5, Stress: 6},
		{MinutesAvailable: 20, Hunger: 5, Stress: 3, Setting: "moon"},
		{MinutesAvailable: 20, Hunger: 5, Stress: 3, Distractions: []string{"aliens"}},
	}
	for i, s := range bad {
		if _, err := BuildPlan(s); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
	// duplicates/case are normalized, not errors
	p, err := BuildPlan(Session{MinutesAvailable: 10, Hunger: 5, Stress: 2,
		Setting: "HOME", Distractions: []string{"Phone", "phone"}})
	if err != nil || len(p.Session.Distractions) != 1 || p.Session.Setting != "home" {
		t.Fatalf("normalize: %+v %v", p.Session, err)
	}
}

func TestReadinessBounds(t *testing.T) {
	best := ReadinessScore(Session{MinutesAvailable: 30, Hunger: 6, Stress: 1})
	worst := ReadinessScore(Session{MinutesAvailable: 3, Hunger: 10, Stress: 5,
		Distractions: []string{"phone", "tv", "computer", "work", "noise", "people", "notifications"}})
	if best <= worst || worst < 5 || best > 98 {
		t.Fatalf("best %d worst %d", best, worst)
	}
	if readinessBand(90) != "ready" || readinessBand(60) != "gentle_adjust" || readinessBand(20) != "slow_down" {
		t.Fatal("bands")
	}
}

func TestChartDeterministic(t *testing.T) {
	p, _ := BuildPlan(DemoSession())
	a, b := ChartSVG(p), ChartSVG(p)
	if a != b || !strings.Contains(a, "ARA 1108") || !strings.Contains(a, "First bites") {
		t.Fatal("chart")
	}
}

func dictKeys(t *testing.T, lang, next string) map[string]bool {
	t.Helper()
	start := strings.Index(pageHTML, lang+":{")
	if start < 0 {
		t.Fatalf("dict %s not found", lang)
	}
	seg := pageHTML[start:]
	if next != "" {
		end := strings.Index(seg, next)
		if end < 0 {
			t.Fatalf("dict %s end not found", lang)
		}
		seg = seg[:end]
	} else {
		end := strings.Index(seg, "}};")
		seg = seg[:end]
	}
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`([a-zA-Z_][a-zA-Z0-9_]*):"`).FindAllStringSubmatch(seg, -1) {
		keys[m[1]] = true
	}
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1108-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "document.documentElement.lang",
		"timerStart", "timerPause", "timerReset", "setInterval"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	en := dictKeys(t, "en", "},\npt:{")
	pt := dictKeys(t, "pt", "},\nes:{")
	es := dictKeys(t, "es", "")
	if len(en) < 60 {
		t.Fatalf("en dict too small: %d keys", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Errorf("key %s missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	// Health limits must be explicit in all three languages.
	for _, needle := range []string{"does not replace a health or nutrition professional",
		"Não substitui profissional de saúde ou nutrição",
		"No sustituye a un profesional de salud o nutrición",
		"no calorie targets", "metas calóricas"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("limits missing %q", needle)
		}
	}
	// CLI texts: same key set in the three languages.
	for k := range cliTexts["en"] {
		if cliTexts["pt"][k] == "" || cliTexts["es"][k] == "" {
			t.Errorf("cli key %s missing translation", k)
		}
	}
	if len(cliTexts["pt"]) != len(cliTexts["en"]) || len(cliTexts["es"]) != len(cliTexts["en"]) {
		t.Fatal("cli key counts differ")
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg", "11080"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
	en, _ := os.ReadFile("README.md")
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(en), "does not replace a health or nutrition professional") ||
		!strings.Contains(string(pt), "não substitui profissional de saúde") ||
		!strings.Contains(string(es), "no sustituye a un profesional de salud") {
		t.Fatal("README health limits missing in some language")
	}
}
