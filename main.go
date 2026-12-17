package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	args := []string{}
	for _, a := range os.Args[1:] {
		if a == "--lang" { continue }
		args = append(args, a)
	}
	// drop lang value if present
	clean := []string{}
	skip := false
	for i, a := range os.Args[1:] {
		if skip { skip = false; continue }
		if a == "--lang" { skip = true; _ = i; continue }
		clean = append(clean, a)
	}
	args = clean
	if len(args) == 0 { fmt.Println("usage: ara1380 demo|curate <file>|grafico [path]|serve|--version"); return }
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1380 1.0.0")
	case "demo":
		json.NewEncoder(os.Stdout).Encode(Demo())
	case "curate":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "missing file"); os.Exit(2) }
		b, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in Input
		if err := json.Unmarshal(b, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		out, err := Curate(in); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		json.NewEncoder(os.Stdout).Encode(out)
	case "grafico":
		if len(args) > 1 { os.WriteFile(args[1], []byte(Grafico()), 0644) } else { fmt.Print(Grafico()) }
	case "serve":
		fmt.Println("ARA 1380 at http://127.0.0.1:13800")
		http.ListenAndServe("127.0.0.1:13800", handler())
	default:
		fmt.Fprintln(os.Stderr, "unknown command", args[0]); os.Exit(2)
	}
}
