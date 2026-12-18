package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoRanking(t *testing.T) {
	sum, err := assess(demoSystems())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Count != 5 {
		t.Fatalf("count=%d", sum.Count)
	}
	for i := 1; i < len(sum.Ranking); i++ {
		if sum.Ranking[i].Score > sum.Ranking[i-1].Score {
			t.Fatal("ranking not sorted by score")
		}
	}
	if sum.TotalAnnualKg <= 0 || sum.TotalProteinKg <= 0 {
		t.Fatal("totals must be positive")
	}
}

func TestHarvestAndProteinMath(t *testing.T) {
	a, err := assessOne(System{"X", 100, 5, 20, 10, 2, 200})
	if err != nil {
		t.Fatal(err)
	}
	if a.AnnualKg != 10000 {
		t.Fatalf("annual=%v", a.AnnualKg)
	}
	if math.Abs(a.ProteinKg-2000) > 1e-9 {
		t.Fatalf("protein=%v", a.ProteinKg)
	}
	if math.Abs(a.PeopleProtein-2000/18.25) > 1e-9 {
		t.Fatalf("people=%v", a.PeopleProtein)
	}
	if math.Abs(a.WaterM3-100) > 1e-9 || math.Abs(a.EnergyMwh-20) > 1e-9 {
		t.Fatalf("water=%v energy=%v", a.WaterM3, a.EnergyMwh)
	}
}

func TestLandSaved(t *testing.T) {
	a, _ := assessOne(System{"Tower", 100, 8, 30, 10, 5, 20})
	// annual 24000 kg -> field equivalent 8000 m2 -> saved 98.75%
	if math.Abs(a.LandSavedPct-98.75) > 1e-9 {
		t.Fatalf("land saved=%v", a.LandSavedPct)
	}
}

func TestScoreRewardsEfficiencyAndProtein(t *testing.T) {
	lean, _ := assessOne(System{"Lean", 100, 5, 30, 10, 2, 200})
	heavy, _ := assessOne(System{"Heavy", 100, 5, 30, 250, 9, 5})
	if lean.Score <= heavy.Score {
		t.Fatalf("lean %v should beat heavy %v", lean.Score, heavy.Score)
	}
	if lean.Level != "leading" {
		t.Fatalf("level=%s score=%v", lean.Level, lean.Score)
	}
}

func TestValidation(t *testing.T) {
	bad := []System{
		{"", 100, 5, 20, 10, 2, 20},
		{"X", 0, 5, 20, 10, 2, 20},
		{"X", 100, 0, 20, 10, 2, 20},
		{"X", 100, 5, 0, 10, 2, 20},
		{"X", 100, 5, 20, -1, 2, 20},
		{"X", 100, 5, 20, 10, 2, 1001},
	}
	for _, s := range bad {
		if _, err := assessOne(s); err == nil {
			t.Fatalf("expected error for %+v", s)
		}
	}
	if _, err := assess(nil); err == nil {
		t.Fatal("empty assess should fail")
	}
}

func TestActionsThresholds(t *testing.T) {
	a, _ := assessOne(System{"Greens", 100, 8, 32, 12, 6.5, 22})
	joined := strings.Join(a.Actions, ",")
	if !strings.Contains(joined, "cut_energy") || !strings.Contains(joined, "add_protein_crop") {
		t.Fatalf("actions=%v", a.Actions)
	}
	if len(a.Actions) > 4 {
		t.Fatal("too many actions")
	}
}

func TestParseSystems(t *testing.T) {
	v, err := parseSystems([]byte(`{"systems":[{"name":"A","area_m2":10,"layers":2,"yield_kg_m2_year":10,"water_l_per_kg":5,"energy_kwh_per_kg":1,"protein_g_per_kg":50}]}`))
	if err != nil || len(v) != 1 || v[0].Name != "A" {
		t.Fatalf("v=%v err=%v", v, err)
	}
	if _, err := parseSystems([]byte(`{"nope":1}`)); err == nil {
		t.Fatal("bad shape should fail")
	}
	if _, err := parseSystems([]byte(`not json`)); err == nil {
		t.Fatal("invalid json should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := chartSVG(), chartSVG()
	if a != b || !strings.HasPrefix(a, "<svg") {
		t.Fatal("chart must be deterministic svg")
	}
	if !strings.Contains(a, "Leafy Greens Tower") && !strings.Contains(a, "Bean Protein Rack") {
		t.Fatal("chart should name demo systems")
	}
}
