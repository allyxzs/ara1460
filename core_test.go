package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestScore(t *testing.T) {
	score, grade, err := ScoreScene(8, 10, 5)
	if err != nil || score != 96.2 || grade != "excellent" {
		t.Fatalf("score=%v grade=%v err=%v", score, grade, err)
	}
	score, grade, _ = ScoreScene(62, 20, 4)
	if score != 32.8 || grade != "poor" {
		t.Fatalf("score=%v grade=%v", score, grade)
	}
	if _, _, err := ScoreScene(120, 10, 4); err == nil {
		t.Fatal("expected error for cloud > 100")
	}
}

func TestDemoSummary(t *testing.T) {
	d := Demo()
	if d.Count != 6 || d.Usable != 4 || len(d.BandsCovered) != 9 {
		t.Fatalf("count=%d usable=%d bands=%v", d.Count, d.Usable, d.BandsCovered)
	}
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "S2-DEMO-01") {
		t.Fatal("chart not deterministic")
	}
}

func TestI18nKeysEqual(t *testing.T) {
	re := regexp.MustCompile(`(?s)const I18N=(\{.*?\});let lang`)
	m := re.FindStringSubmatch(Pagina)
	if m == nil {
		t.Fatal("I18N not found")
	}
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &i18n); err != nil {
		t.Fatal(err)
	}
	if len(i18n) != 3 {
		t.Fatalf("languages=%d", len(i18n))
	}
	base := i18n["en"]
	for lang, dict := range i18n {
		if len(dict) != len(base) {
			t.Fatalf("%s keys=%d en=%d", lang, len(dict), len(base))
		}
		for k := range base {
			if _, ok := dict[k]; !ok {
				t.Fatalf("%s missing %s", lang, k)
			}
		}
		if !strings.Contains(Pagina, "data-lang=\""+lang+"\"") {
			t.Fatalf("selector missing %s", lang)
		}
	}
	if !strings.Contains(Pagina, "localStorage") {
		t.Fatal("preference not saved")
	}
}

func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing %s", f, other)
			}
		}
	}
}
