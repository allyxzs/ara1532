package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	s, err := Analyze(DemoInput())
	if err != nil { t.Fatal(err) }
	if s.Metrics[0].Value != "6/9" || s.Metrics[1].Value != 3 || s.Metrics[2].Value != 3 {
		t.Fatalf("unexpected metrics %+v", s.Metrics)
	}
	if s.Score != 51 { t.Fatalf("score=%d want 51", s.Score) }
}
func TestEmpty(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil { t.Fatal("expected error") }
}
func TestCompleteContract(t *testing.T) {
	s, _ := Analyze(Input{Clauses: []string{"price payment deadline penalty possession tax warranty rescission broker"}})
	if s.Score != 100 || len(s.Warnings) != 0 { t.Fatalf("score=%d warnings=%v", s.Score, s.Warnings) }
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "<svg") { t.Fatal("chart") }
}
func TestI18nKeysEqual(t *testing.T) {
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});\nlet lang`).FindStringSubmatch(pageHTML)
	if m == nil { t.Fatal("i18n not found") }
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil { t.Fatal(err) }
	for _, lg := range []string{"pt", "es"} {
		if len(d[lg]) != len(d["en"]) { t.Fatalf("%s keys differ", lg) }
		for k := range d["en"] { if _, ok := d[lg][k]; !ok { t.Fatalf("%s missing %s", lg, k) } }
	}
	if !strings.Contains(pageHTML, "localStorage") { t.Fatal("localStorage") }
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		for _, o := range []string{"README.md", "README.pt-BR.md", "README.es.md", "demo.gif"} {
			if !strings.Contains(string(b), o) { t.Fatalf("%s missing %s", f, o) }
		}
	}
}
