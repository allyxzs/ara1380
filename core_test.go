package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoScores(t *testing.T) {
	d := Demo()
	if d.Summary.Count != 3 || d.Summary.Top != "Retrato de casamento, 1924" { t.Fatalf("%+v", d.Summary) }
	if d.Items[0].Score != 86 { t.Fatalf("score %d", d.Items[0].Score) }
}
func TestWarnings(t *testing.T) {
	d := Demo()
	if len(d.Warnings) != 2 { t.Fatalf("warnings %v", d.Warnings) }
}
func TestEmpty(t *testing.T) {
	if _, err := Curate(Input{}); err == nil { t.Fatal("expected error") }
}
func TestGrafico(t *testing.T) {
	b, _ := os.ReadFile("assets/grafico.svg")
	if string(b) != Grafico() { t.Fatal("grafico diff") }
}
func TestTrilingual(t *testing.T) {
	for _, k := range []string{"title", "subtitle", "demoBtn", "runBtn", "inputLabel", "results", "score", "items", "warnings", "footer", "langLabel", "hint", "error", "ready", "average", "top", "count"} {
		if strings.Count(Pagina, "\""+k+"\"") < 3 { t.Fatalf("key %s not in 3 dicts", k) }
	}
	for _, s := range []string{`id="lang"`, "localStorage", "ara1380-lang", `"en":`, `"pt":`, `"es":`} {
		if !strings.Contains(Pagina, s) { t.Fatalf("missing %s", s) }
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) { t.Fatalf("%s missing %s", f, link) }
		}
	}
}
