// Core of ARA 2060: food futures lab — vertical farms, proteins and
// food-system scenarios. Simplified, honest factors: protein need
// 50 g/day (18.25 kg/yr) and field yield 3 kg/m2/yr for land comparison.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

type System struct {
	Name           string  `json:"name"`
	AreaM2         float64 `json:"area_m2"`
	Layers         int     `json:"layers"`
	YieldKgM2Year  float64 `json:"yield_kg_m2_year"`
	WaterLPerKg    float64 `json:"water_l_per_kg"`
	EnergyKwhPerKg float64 `json:"energy_kwh_per_kg"`
	ProteinGPerKg  float64 `json:"protein_g_per_kg"`
}

type Assessment struct {
	Name          string   `json:"name"`
	Layers        int      `json:"layers"`
	AnnualKg      float64  `json:"annual_kg"`
	ProteinKg     float64  `json:"protein_kg"`
	PeopleProtein float64  `json:"people_protein"`
	WaterM3       float64  `json:"water_m3"`
	EnergyMwh     float64  `json:"energy_mwh"`
	LandEquivM2   float64  `json:"land_equiv_m2"`
	LandSavedPct  float64  `json:"land_saved_pct"`
	Score         float64  `json:"score"`
	Level         string   `json:"level"`
	Actions       []string `json:"actions"`
}

type Summary struct {
	Count          int          `json:"count"`
	MeanScore      float64      `json:"mean_score"`
	Best           string       `json:"best"`
	TotalAnnualKg  float64      `json:"total_annual_kg"`
	TotalProteinKg float64      `json:"total_protein_kg"`
	Ranking        []Assessment `json:"ranking"`
}

const (
	proteinNeedKgYear = 18.25 // 50 g/day
	fieldYieldKgM2    = 3.0
)

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func validate(s System) error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("system name is empty")
	}
	if s.AreaM2 <= 0 || s.AreaM2 > 1e7 {
		return fmt.Errorf("%s: area_m2 out of range", s.Name)
	}
	if s.Layers < 1 || s.Layers > 60 {
		return fmt.Errorf("%s: layers must be 1..60", s.Name)
	}
	if s.YieldKgM2Year <= 0 || s.YieldKgM2Year > 500 {
		return fmt.Errorf("%s: yield_kg_m2_year out of range", s.Name)
	}
	if s.WaterLPerKg < 0 || s.EnergyKwhPerKg < 0 {
		return fmt.Errorf("%s: water/energy per kg cannot be negative", s.Name)
	}
	if s.ProteinGPerKg < 0 || s.ProteinGPerKg > 1000 {
		return fmt.Errorf("%s: protein_g_per_kg must be 0..1000", s.Name)
	}
	return nil
}

func assessOne(s System) (Assessment, error) {
	if err := validate(s); err != nil {
		return Assessment{}, err
	}
	annual := s.AreaM2 * float64(s.Layers) * s.YieldKgM2Year
	protein := annual * s.ProteinGPerKg / 1000.0
	landEquiv := annual / fieldYieldKgM2
	landSaved := 0.0
	if landEquiv > 0 {
		landSaved = clamp((1-s.AreaM2/landEquiv)*100, 0, 100)
	}
	score := clamp(
		math.Min(s.YieldKgM2Year/40, 1)*35+
			(1-math.Min(s.WaterLPerKg/300, 1))*25+
			(1-math.Min(s.EnergyKwhPerKg/10, 1))*25+
			math.Min(s.ProteinGPerKg/200, 1)*15,
		0, 100)
	level := "hungry"
	switch {
	case score >= 70:
		level = "leading"
	case score >= 52:
		level = "promising"
	case score >= 36:
		level = "emerging"
	}
	actions := []string{}
	if s.EnergyKwhPerKg >= 5 {
		actions = append(actions, "cut_energy", "led_schedule")
	}
	if s.WaterLPerKg >= 30 {
		actions = append(actions, "recycle_water")
	}
	if s.ProteinGPerKg < 30 {
		actions = append(actions, "add_protein_crop")
	}
	if s.Layers < 5 {
		actions = append(actions, "expand_layers")
	}
	actions = append(actions, "nutrient_loop")
	if len(actions) > 4 {
		actions = actions[:4]
	}
	return Assessment{
		Name: s.Name, Layers: s.Layers, AnnualKg: annual, ProteinKg: protein,
		PeopleProtein: protein / proteinNeedKgYear,
		WaterM3:       annual * s.WaterLPerKg / 1000,
		EnergyMwh:     annual * s.EnergyKwhPerKg / 1000,
		LandEquivM2:   landEquiv, LandSavedPct: landSaved,
		Score: score, Level: level, Actions: actions,
	}, nil
}

func assess(systems []System) (Summary, error) {
	if len(systems) == 0 {
		return Summary{}, fmt.Errorf("no systems")
	}
	ranking := make([]Assessment, 0, len(systems))
	for _, s := range systems {
		a, err := assessOne(s)
		if err != nil {
			return Summary{}, err
		}
		ranking = append(ranking, a)
	}
	sort.Slice(ranking, func(i, j int) bool {
		if ranking[i].Score != ranking[j].Score {
			return ranking[i].Score > ranking[j].Score
		}
		return ranking[i].Name < ranking[j].Name
	})
	sum := Summary{Count: len(ranking), Best: ranking[0].Name, Ranking: ranking}
	for _, a := range ranking {
		sum.MeanScore += a.Score
		sum.TotalAnnualKg += a.AnnualKg
		sum.TotalProteinKg += a.ProteinKg
	}
	sum.MeanScore /= float64(len(ranking))
	return sum, nil
}

func demoSystems() []System {
	return []System{
		{"Leafy Greens Tower", 120, 8, 32, 12, 6.5, 22},
		{"Tomato Shelf", 200, 4, 28, 35, 4.2, 9},
		{"Mushroom Cellar", 90, 6, 24, 18, 2.8, 31},
		{"Bean Protein Rack", 150, 5, 14, 55, 3.6, 210},
		{"Algae Panel Wall", 60, 3, 18, 8, 7.5, 420},
	}
}

func parseSystems(raw []byte) ([]System, error) {
	var wrap struct {
		Systems []System `json:"systems"`
	}
	if err := json.Unmarshal(raw, &wrap); err == nil && len(wrap.Systems) > 0 {
		return wrap.Systems, nil
	}
	var bare []System
	if err := json.Unmarshal(raw, &bare); err != nil {
		return nil, fmt.Errorf("expected {\"systems\":[...]}: %w", err)
	}
	if len(bare) == 0 {
		return nil, fmt.Errorf("no systems")
	}
	return bare, nil
}
