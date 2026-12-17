package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

type ItemIn struct {
	Title      string  `json:"title"`
	Family     string  `json:"family"`
	Period     string  `json:"period"`
	Source     string  `json:"source"`
	Provenance float64 `json:"provenance"`
	Condition  float64 `json:"condition"`
	Context    float64 `json:"context"`
}
type Input struct {
	Items []ItemIn `json:"items"`
}
type ItemOut struct {
	Name   string `json:"name"`
	Score  int    `json:"score"`
	Detail string `json:"detail"`
}
type Summary struct {
	Count        int    `json:"count"`
	AverageScore int    `json:"average_score"`
	Top          string `json:"top"`
	Families     int    `json:"families"`
}
type Output struct {
	Agent    string    `json:"agent"`
	Summary  Summary   `json:"summary"`
	Items    []ItemOut `json:"items"`
	Warnings []string  `json:"warnings"`
}

func clamp(v float64) float64 { if v < 0 { return 0 }; if v > 100 { return 100 }; return v }

func Curate(in Input) (Output, error) {
	if len(in.Items) == 0 { return Output{}, fmt.Errorf("items is empty") }
	out := Output{Agent: "ara1380", Warnings: []string{}}
	fams := map[string]bool{}
	total := 0
	for _, it := range in.Items {
		score := int(math.Round(clamp(it.Provenance)*0.45 + clamp(it.Condition)*0.3 + clamp(it.Context)*0.25))
		total += score
		if it.Family != "" { fams[it.Family] = true }
		out.Items = append(out.Items, ItemOut{it.Title, score, it.Family + " · " + it.Period + " · " + it.Source})
		if it.Provenance < 50 { out.Warnings = append(out.Warnings, it.Title+": weak provenance ("+fmt.Sprint(it.Provenance)+") — contextualize before exhibiting") }
		if it.Context < 30 { out.Warnings = append(out.Warnings, it.Title+": missing cultural context") }
	}
	sort.SliceStable(out.Items, func(i, j int) bool { return out.Items[i].Score > out.Items[j].Score })
	out.Summary = Summary{len(in.Items), int(math.Round(float64(total) / float64(len(in.Items)))), out.Items[0].Name, len(fams)}
	return out, nil
}

func DemoInput() Input {
	var in Input
	_ = json.Unmarshal([]byte(`{"items": [{"title": "Retrato de casamento, 1924", "family": "Almeida", "period": "1920s", "source": "álbum familiar", "provenance": 90, "condition": 80, "context": 85}, {"title": "Carta de travessia", "family": "Rossi", "period": "1910s", "source": "baú da família", "provenance": 75, "condition": 60, "context": 95}, {"title": "Foto sem legenda", "family": "Desconhecida", "period": "?", "source": "feira de antiguidades", "provenance": 30, "condition": 70, "context": 20}]}`), &in)
	return in
}
func Demo() Output { o, _ := Curate(DemoInput()); return o }
