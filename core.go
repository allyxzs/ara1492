package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Fixture is one audited light source: a streetlamp, porch light, sign, etc.
type Fixture struct {
	Name           string  `json:"name"`
	Lumens         float64 `json:"lumens"`
	Shielding      string  `json:"shielding"` // full_cutoff|shielded|partial|unshielded
	ColorTempK     float64 `json:"color_temp_k"`
	UpwardPercent  float64 `json:"upward_percent"` // share of light sent above the horizontal
	HoursPerNight  float64 `json:"hours_per_night"`
	DimmingPercent float64 `json:"dimming_percent"` // average dimming already applied, 0..90
}

type FixtureReport struct {
	Name          string   `json:"name"`
	Lumens        float64  `json:"lumens"`
	Shielding     string   `json:"shielding"`
	ColorTempK    float64  `json:"color_temp_k"`
	UpwardPercent float64  `json:"upward_percent"`
	HoursPerNight float64  `json:"hours_per_night"`
	Score         float64  `json:"score"` // 0..100, higher is darker-sky friendly
	Grade         string   `json:"grade"` // A..E
	WastedLumens  float64  `json:"wasted_lumens"`
	LumenHours    float64  `json:"lumen_hours"`
	Actions       []string `json:"actions"` // shield|warm|dim|curfew|redirect, priority order
}

type Summary struct {
	Agent             string          `json:"agent"`
	Date              string          `json:"date"`
	Count             int             `json:"count"`
	MeanScore         float64         `json:"mean_score"`
	TotalLumens       float64         `json:"total_lumens"`
	WastedLumens      float64         `json:"wasted_lumens"`
	WastePercent      float64         `json:"waste_percent"`
	LumenHours        float64         `json:"lumen_hours"`
	WorstFixture      string          `json:"worst_fixture"`
	NeedingAction     int             `json:"needing_action"`
	ProjectedWasteCut float64         `json:"projected_waste_cut_percent"`
	ProjectedSavedLH  float64         `json:"projected_saved_lumen_hours"`
	Reports           []FixtureReport `json:"reports"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

var shieldingPenalty = map[string]float64{
	"full_cutoff": 0, "shielded": 6, "partial": 16, "unshielded": 28,
}

// ScoreFixture rates a fixture 0..100. Penalties: upward light (up to 40),
// shielding (up to 28), blue-rich color above 2700K (up to 20), long hours
// beyond 8/night (up to 12). Existing dimming earns back up to 8 points.
func ScoreFixture(f Fixture) (float64, error) {
	pen, ok := shieldingPenalty[strings.ToLower(f.Shielding)]
	if !ok {
		return 0, fmt.Errorf("unknown shielding %q in %s", f.Shielding, f.Name)
	}
	score := 100.0
	score -= clamp(f.UpwardPercent, 0, 100) * 0.40
	score -= pen
	if f.ColorTempK > 2700 {
		score -= clamp((f.ColorTempK-2700)/130, 0, 20)
	}
	if f.HoursPerNight > 8 {
		score -= clamp((f.HoursPerNight-8)*3, 0, 12)
	}
	score += clamp(f.DimmingPercent, 0, 90) / 90 * 8
	return round2(clamp(score, 0, 100)), nil
}

func Grade(score float64) string {
	switch {
	case score >= 85:
		return "A"
	case score >= 70:
		return "B"
	case score >= 55:
		return "C"
	case score >= 40:
		return "D"
	default:
		return "E"
	}
}

// ActionsFor returns the prioritized fix list for one fixture.
func ActionsFor(f Fixture) []string {
	actions := []string{}
	sh := strings.ToLower(f.Shielding)
	if sh == "unshielded" || sh == "partial" || f.UpwardPercent > 10 {
		actions = append(actions, "shield")
	}
	if f.UpwardPercent > 5 && sh != "unshielded" && sh != "partial" {
		actions = append(actions, "redirect")
	}
	if f.ColorTempK > 3000 {
		actions = append(actions, "warm")
	}
	if f.DimmingPercent < 30 && f.Lumens >= 3000 {
		actions = append(actions, "dim")
	}
	if f.HoursPerNight > 10 {
		actions = append(actions, "curfew")
	}
	return actions
}

func Audit(fixtures []Fixture) (Summary, error) {
	if len(fixtures) == 0 {
		return Summary{}, fmt.Errorf("no fixtures")
	}
	s := Summary{Agent: "ara1492", Date: "2026-12-18", Count: len(fixtures)}
	var scoreSum, projectedWaste, projectedLH float64
	worstScore := 101.0
	for _, f := range fixtures {
		if f.Name == "" {
			return Summary{}, fmt.Errorf("fixture without name")
		}
		if f.Lumens <= 0 || f.ColorTempK <= 0 {
			return Summary{}, fmt.Errorf("lumens and color_temp_k must be positive in %s", f.Name)
		}
		if f.UpwardPercent < 0 || f.UpwardPercent > 100 || f.DimmingPercent < 0 || f.DimmingPercent > 90 {
			return Summary{}, fmt.Errorf("percent out of range in %s", f.Name)
		}
		if f.HoursPerNight < 0 || f.HoursPerNight > 24 {
			return Summary{}, fmt.Errorf("hours_per_night out of range in %s", f.Name)
		}
		score, err := ScoreFixture(f)
		if err != nil {
			return Summary{}, err
		}
		effective := f.Lumens * (1 - f.DimmingPercent/100)
		wasted := effective * f.UpwardPercent / 100
		lh := effective * f.HoursPerNight
		actions := ActionsFor(f)
		rep := FixtureReport{
			Name: f.Name, Lumens: f.Lumens, Shielding: strings.ToLower(f.Shielding),
			ColorTempK: f.ColorTempK, UpwardPercent: f.UpwardPercent,
			HoursPerNight: f.HoursPerNight, Score: score, Grade: Grade(score),
			WastedLumens: round2(wasted), LumenHours: round2(lh), Actions: actions,
		}
		s.Reports = append(s.Reports, rep)
		scoreSum += score
		s.TotalLumens += f.Lumens
		s.WastedLumens += wasted
		s.LumenHours += lh
		if len(actions) > 0 {
			s.NeedingAction++
		}
		if score < worstScore {
			worstScore, s.WorstFixture = score, f.Name
		}
		// Projected plan: shielding cuts upward light to at most 2%,
		// dimming reaches at least 30% on bright fixtures, curfew caps 10h.
		pUp := math.Min(f.UpwardPercent, 2)
		pDim := f.DimmingPercent
		if f.Lumens >= 3000 && pDim < 30 {
			pDim = 30
		}
		pHours := math.Min(f.HoursPerNight, 10)
		pEff := f.Lumens * (1 - pDim/100)
		projectedWaste += pEff * pUp / 100
		projectedLH += pEff * pHours
	}
	s.MeanScore = round2(scoreSum / float64(len(fixtures)))
	s.TotalLumens = round2(s.TotalLumens)
	s.WastePercent = round2(s.WastedLumens / s.TotalLumens * 100)
	s.WastedLumens = round2(s.WastedLumens)
	s.LumenHours = round2(s.LumenHours)
	if s.WastedLumens > 0 {
		s.ProjectedWasteCut = round2((1 - projectedWaste/s.WastedLumens) * 100)
	}
	s.ProjectedSavedLH = round2(s.LumenHours - projectedLH)
	sort.SliceStable(s.Reports, func(i, j int) bool {
		if s.Reports[i].Score != s.Reports[j].Score {
			return s.Reports[i].Score < s.Reports[j].Score
		}
		return s.Reports[i].WastedLumens > s.Reports[j].WastedLumens
	})
	return s, nil
}

func DemoFixtures() []Fixture {
	return []Fixture{
		{"Central Avenue streetlamp", 12000, "unshielded", 4000, 35, 12, 0},
		{"Riverside promenade lamp", 6000, "partial", 3500, 18, 11, 10},
		{"Corner shop sign", 4500, "unshielded", 5000, 42, 14, 0},
		{"Park path bollard", 1200, "full_cutoff", 2700, 2, 9, 40},
		{"Library facade floodlight", 8000, "shielded", 3000, 8, 10, 20},
		{"Porch light, Elm Street", 800, "partial", 2700, 15, 8, 0},
	}
}
