package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const Porta = 14600

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1460", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var body struct {
			CloudPct    *float64 `json:"cloud_pct"`
			ResolutionM *float64 `json:"resolution_m"`
			Bands       *int     `json:"bands"`
			A           *float64 `json:"a"`
			B           *float64 `json:"b"`
			C           *float64 `json:"c"`
			Scenes      []Scene  `json:"scenes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		if len(body.Scenes) > 0 {
			s, err := Summarize(body.Scenes)
			if err != nil {
				writeJSON(w, 400, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, 200, s)
			return
		}
		cloud, res, bands := 0.0, 10.0, 0
		if body.CloudPct != nil {
			cloud = *body.CloudPct
		} else if body.A != nil {
			cloud = *body.A
		}
		if body.ResolutionM != nil {
			res = *body.ResolutionM
		} else if body.B != nil {
			res = *body.B
		}
		if body.Bands != nil {
			bands = *body.Bands
		} else if body.C != nil {
			bands = int(*body.C)
		}
		score, grade, err := ScoreScene(cloud, res, bands)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"cloud_pct": cloud, "resolution_m": res, "bands": bands, "score": score, "grade": grade})
	})
	return mux
}

func Serve() error {
	fmt.Printf("ARA 1460 Satellite Imagery Notebook at http://127.0.0.1:%d\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), Handler())
}
