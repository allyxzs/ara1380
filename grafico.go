package main

import "fmt"

func Grafico() string {
	d := Demo()
	// demo order (input order) for a stable chart: re-sort by name is wrong; use ranked items but chart asset was built in input order, so recompute input-order scores.
	in := DemoInput()
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\"><rect width=\"100%%\" height=\"100%%\" fill=\"#141007\"/><text x=\"30\" y=\"42\" fill=\"#c9a227\" font-size=\"24\" font-family=\"sans-serif\">ARA 1380 — Cultural Genealogy Curator</text>", 110+len(in.Items)*56, 110+len(in.Items)*56)
	_ = d
	for i, it := range in.Items {
		score := int(clamp(it.Provenance)*0.45 + clamp(it.Condition)*0.3 + clamp(it.Context)*0.25 + 0.5)
		y := 70 + i*56
		w := int(float64(score) * 5.2)
		s += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#f5f1e8\" font-size=\"15\">%s</text><rect x=\"30\" y=\"%d\" width=\"%d\" height=\"16\" rx=\"8\" fill=\"#c9a227\"/><text x=\"%d\" y=\"%d\" fill=\"#fff\" font-size=\"14\">%d</text>", y+18, it.Title, y+26, w, 40+w, y+40, score)
	}
	return s + "</svg>\n"
}
