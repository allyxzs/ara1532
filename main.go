package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{"en": "ARA 1532 — Real Estate Contract Checker (demo, 2026-12-18)", "pt": "ARA 1532 — Verificador de Contrato Imobiliário (demo, 2026-12-18)", "es": "ARA 1532 — Verificador de Contrato Inmobiliario (demo, 2026-12-18)"}
	fmt.Println(titles[lang])
	for _, i := range s.Items { fmt.Printf("- %s · %s [%s]\n", i.Name, i.Detail, i.Status) }
	fmt.Printf("%v · %v · %v · score %d/100\n", s.Metrics[0].Value, s.Metrics[1].Value, s.Metrics[2].Value, s.Score)
	for _, w := range s.Warnings { fmt.Println("! " + w) }
}
func langArg(args []string) string {
	for i, x := range args { if x == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") { return args[i+1] } }
	return "en"
}
func main() {
	args := os.Args[1:]; lang := langArg(args); cmd := "demo"
	if len(args) > 0 { cmd = args[0] }
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1532 1.0.0")
	case "demo":
		s, err := Analyze(DemoInput()); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }; printSummary(s, lang)
	case "check":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1532 check exemplo/contrato.json"); os.Exit(2) }
		raw, err := os.ReadFile(args[1]); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		s, err := Analyze(in); if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }; printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"; if len(args) > 1 { out = args[1] }
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | check <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]"); os.Exit(2)
	}
}
