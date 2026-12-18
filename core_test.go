package main

import (
	"os"
	"strings"
	"testing"
)

func TestScoreAndGrade(t *testing.T) {
	good, err := ScoreFixture(Fixture{"park", 1200, "full_cutoff", 2700, 2, 9, 40})
	if err != nil || good < 95 || Grade(good) != "A" {
		t.Fatalf("good fixture: %v %v", good, err)
	}
	bad, _ := ScoreFixture(Fixture{"sign", 4500, "unshielded", 5000, 42, 14, 0})
	if Grade(bad) != "E" {
		t.Fatalf("bad fixture grade %s score %v", Grade(bad), bad)
	}
	if _, err := ScoreFixture(Fixture{"x", 100, "magic", 2700, 0, 8, 0}); err == nil {
		t.Fatal("unknown shielding should fail")
	}
}
func TestActions(t *testing.T) {
	a := ActionsFor(Fixture{"lamp", 12000, "unshielded", 4000, 35, 12, 0})
	joined := strings.Join(a, ",")
	for _, want := range []string{"shield", "warm", "dim", "curfew"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("actions %v missing %s", a, want)
		}
	}
	if got := ActionsFor(Fixture{"bollard", 1200, "full_cutoff", 2700, 2, 9, 40}); len(got) != 0 {
		t.Fatalf("good fixture should need no action, got %v", got)
	}
}
func TestAuditDemo(t *testing.T) {
	s, err := Audit(DemoFixtures())
	if err != nil || s.Count != 6 || s.WorstFixture != "Corner shop sign" {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Reports[0].Score > s.Reports[len(s.Reports)-1].Score {
		t.Fatal("reports not sorted worst first")
	}
	if s.ProjectedWasteCut < 80 || s.ProjectedSavedLH <= 0 || s.WastePercent <= 0 {
		t.Fatalf("projection %+v", s)
	}
}
func TestAuditErrors(t *testing.T) {
	if _, err := Audit(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Audit([]Fixture{{"x", -5, "shielded", 2700, 0, 8, 0}}); err == nil {
		t.Fatal("negative lumens should fail")
	}
	if _, err := Audit([]Fixture{{"x", 100, "shielded", 2700, 140, 8, 0}}); err == nil {
		t.Fatal("upward >100 should fail")
	}
}
func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoFixtures()), ChartSVG(DemoFixtures())
	if a != b || !strings.Contains(a, "Corner shop sign") || !strings.Contains(a, "#fbbf24") {
		t.Fatal("chart")
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1492-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "street", "plan", "indicators", "audit", "limits", "shield", "curfew"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "14920"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
