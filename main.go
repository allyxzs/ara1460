package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := []string{}
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--lang" {
			i++
			continue
		}
		args = append(args, os.Args[i])
	}
	cmd := "--help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1460 1.0.0")
	case "demo":
		d := Demo()
		fmt.Println("ARA 1460 — Satellite Imagery Notebook (demo, 2026-12-18, fictional)")
		for _, s := range d.Scenes {
			fmt.Printf("- %-11s %-16s cloud %4.0f%% · %3.0f m · %d bands · score %.0f (%s)\n", s.ID, s.Sensor, s.CloudPct, s.ResolutionM, len(s.Bands), s.Score, s.Grade)
		}
		fmt.Printf("%d scenes · usable %d · bands covered %d · best %s\n", d.Count, d.Usable, len(d.BandsCovered), d.BestID)
	case "analyze":
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var wrap struct {
			Scenes []Scene `json:"scenes"`
		}
		var scenes []Scene
		if json.Unmarshal(data, &wrap) == nil && len(wrap.Scenes) > 0 {
			scenes = wrap.Scenes
		} else if err := json.Unmarshal(data, &scenes); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Summarize(scenes)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(out)
	case "serve":
		if err := Serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("Usage: ara1460 demo|analyze <scenes.json>|grafico [path]|serve|--version [--lang en|pt|es]")
	}
}
