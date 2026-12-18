package main

import "fmt"

func GraficoSVG() string {
	d := Demo()
	bars := ""
	for i, s := range d.Scenes {
		h := 20 + s.Score*2
		x := 55 + i*108
		bars += fmt.Sprintf("<rect x=\"%d\" y=\"%.1f\" width=\"64\" height=\"%.1f\" rx=\"10\" fill=\"#34d399\"/><text x=\"%d\" y=\"326\" text-anchor=\"middle\" fill=\"#cbd5e1\" font-size=\"12\">%s</text><text x=\"%d\" y=\"%.1f\" text-anchor=\"middle\" fill=\"#eef4ff\" font-size=\"15\" font-weight=\"700\">%.0f</text>", x, 300-h, h, x+32, s.ID, x+32, 288-h, s.Score)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 360\"><rect width=\"720\" height=\"360\" fill=\"#070b12\"/><text x=\"36\" y=\"48\" fill=\"#eef4ff\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"700\">ARA 1460 — Satellite Imagery Notebook (demo)</text><text x=\"36\" y=\"76\" fill=\"#94a3b8\" font-family=\"sans-serif\" font-size=\"14\">Fictional scenes · bar = usability score 0-100</text>%s</svg>\n", bars)
}
