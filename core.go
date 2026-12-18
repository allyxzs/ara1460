package main

import (
	"fmt"
	"math"
	"sort"
)

type Scene struct {
	ID          string   `json:"id"`
	Sensor      string   `json:"sensor"`
	Date        string   `json:"date"`
	CloudPct    float64  `json:"cloud_pct"`
	ResolutionM float64  `json:"resolution_m"`
	Bands       []string `json:"bands"`
	Note        string   `json:"note"`
}

type ScoredScene struct {
	Scene
	Score float64 `json:"score"`
	Grade string  `json:"grade"`
}

func ScoreScene(cloudPct, resolutionM float64, bandCount int) (float64, string, error) {
	if cloudPct < 0 || cloudPct > 100 {
		return 0, "", fmt.Errorf("cloud_pct must be within 0..100")
	}
	if resolutionM <= 0 {
		return 0, "", fmt.Errorf("resolution_m must be > 0")
	}
	if bandCount < 0 {
		return 0, "", fmt.Errorf("bands must be >= 0")
	}
	score := 100 - 1.1*cloudPct - 0.25*math.Min(resolutionM, 60) + 1.5*float64(bandCount)
	score = math.Max(0, math.Min(100, score))
	grade := "poor"
	switch {
	case score >= 80:
		grade = "excellent"
	case score >= 60:
		grade = "good"
	case score >= 40:
		grade = "fair"
	}
	return math.Round(score*10) / 10, grade, nil
}

func DemoScenes() []Scene {
	return []Scene{
		{ID: "S2-DEMO-01", Sensor: "Sentinel-2-like", Date: "2026-12-10", CloudPct: 8, ResolutionM: 10, Bands: []string{"blue", "green", "red", "nir", "swir"}, Note: "River delta, clear"},
		{ID: "LC-DEMO-02", Sensor: "Landsat-like", Date: "2026-12-11", CloudPct: 34, ResolutionM: 30, Bands: []string{"blue", "green", "red", "nir", "swir", "thermal"}, Note: "Cloud over north half"},
		{ID: "S2-DEMO-03", Sensor: "Sentinel-2-like", Date: "2026-12-13", CloudPct: 15, ResolutionM: 10, Bands: []string{"green", "red", "nir", "red-edge"}, Note: "Crop fields"},
		{ID: "CB-DEMO-04", Sensor: "CBERS-like", Date: "2026-12-14", CloudPct: 62, ResolutionM: 20, Bands: []string{"blue", "green", "red", "nir"}, Note: "Mostly cloudy"},
		{ID: "S1-DEMO-05", Sensor: "SAR-like", Date: "2026-12-15", CloudPct: 0, ResolutionM: 20, Bands: []string{"vv", "vh"}, Note: "Radar, cloud-independent"},
		{ID: "S2-DEMO-06", Sensor: "Sentinel-2-like", Date: "2026-12-16", CloudPct: 19, ResolutionM: 10, Bands: []string{"blue", "green", "red", "nir", "swir"}, Note: "Coastline"},
	}
}

type Summary struct {
	Scenes        []ScoredScene `json:"scenes"`
	Count         int           `json:"count"`
	Usable        int           `json:"usable"`
	BandsCovered  []string      `json:"bands_covered"`
	BestID        string        `json:"best_id"`
	Metrics       []any         `json:"metrics"`
	Items         []Item        `json:"items"`
	ReferenceDate string        `json:"reference_date,omitempty"`
	Fictional     bool          `json:"fictional,omitempty"`
}

type Item struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

func Summarize(scenes []Scene) (Summary, error) {
	if len(scenes) == 0 {
		return Summary{}, fmt.Errorf("at least one scene is required")
	}
	bandSet := map[string]bool{}
	var out Summary
	best := -1.0
	for _, s := range scenes {
		score, grade, err := ScoreScene(s.CloudPct, s.ResolutionM, len(s.Bands))
		if err != nil {
			return Summary{}, err
		}
		out.Scenes = append(out.Scenes, ScoredScene{Scene: s, Score: score, Grade: grade})
		if s.CloudPct < 20 {
			out.Usable++
		}
		for _, b := range s.Bands {
			bandSet[b] = true
		}
		if score > best {
			best, out.BestID = score, s.ID
		}
		out.Items = append(out.Items, Item{Label: s.ID, Value: score})
	}
	for b := range bandSet {
		out.BandsCovered = append(out.BandsCovered, b)
	}
	sort.Strings(out.BandsCovered)
	out.Count = len(scenes)
	out.Metrics = []any{out.Count, out.Usable, len(out.BandsCovered)}
	return out, nil
}

func Demo() Summary {
	s, _ := Summarize(DemoScenes())
	s.ReferenceDate = "2026-12-18"
	s.Fictional = true
	return s
}
