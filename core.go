package main

import (
	"fmt"
	"strings"
)

type Input struct {
	Clauses []string `json:"clauses"`
}
type Metric struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}
type Item struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
	Status string `json:"status"`
	Value  float64 `json:"value"`
}
type Summary struct {
	Count    int      `json:"count"`
	Score    int      `json:"score"`
	Metrics  []Metric `json:"metrics"`
	Items    []Item   `json:"items"`
	Warnings []string `json:"warnings"`
}

var required = []struct{ Name string; Keys []string }{
	{"Price", []string{"price", "preço", "precio", "r$"}},
	{"Payment schedule", []string{"payment", "installment", "pagamento", "pago"}},
	{"Deadline", []string{"deadline", "within", "prazo", "plazo"}},
	{"Penalty", []string{"penalty", "fine", "multa"}},
	{"Possession / keys", []string{"possession", "keys", "posse", "llaves"}},
	{"Taxes and fees", []string{"tax", "iptu", "tributo", "impuesto"}},
	{"Warranty / defects", []string{"warranty", "defect", "garantia", "garantía"}},
	{"Rescission", []string{"rescission", "termination", "rescisão", "rescisión"}},
	{"Broker fee", []string{"broker", "commission", "comissão", "comisión"}},
}
var risky = []string{"irrevocable", "waives any refund", "no refund", "unilateral", "irrevogável", "sem reembolso", "sin reembolso"}

func DemoInput() Input {
	return Input{Clauses: []string{
		"Price: R$ 450,000 for the apartment, paid by bank transfer.",
		"Payment schedule: 20% down payment and the balance in 60 monthly installments.",
		"Deadline: deed signing within 45 days after financing approval.",
		"Penalty: 10% fine for late payment by either party.",
		"Possession: keys delivered at deed signing.",
		"Broker fee: 5% paid by the seller.",
		"The buyer waives any refund in case of withdrawal, irrevocable and unilateral.",
	}}
}

func Analyze(in Input) (Summary, error) {
	if len(in.Clauses) == 0 {
		return Summary{}, fmt.Errorf("clauses must be a non-empty list")
	}
	joined := strings.ToLower(strings.Join(in.Clauses, "\n"))
	var items []Item
	var warnings []string
	present := 0
	for _, r := range required {
		found := false
		for _, k := range r.Keys {
			if strings.Contains(joined, k) { found = true; break }
		}
		status := "missing"; val := 0.0
		if found { status = "present"; val = 1; present++ } else {
			warnings = append(warnings, "Missing clause: "+r.Name+" — ask for it in writing before signing.")
		}
		items = append(items, Item{Name: r.Name, Detail: "essential clause check", Status: status, Value: val})
	}
	riskCount := 0
	for _, phrase := range risky {
		if strings.Contains(joined, phrase) {
			riskCount++
			warnings = append(warnings, "Risky phrase found: \""+phrase+"\" — have a lawyer review this clause.")
		}
	}
	score := present*100/len(required) - riskCount*5
	if score < 0 { score = 0 }
	if warnings == nil { warnings = []string{} }
	return Summary{Count: len(in.Clauses), Score: score,
		Metrics: []Metric{{"present", fmt.Sprintf("%d/%d", present, len(required))}, {"missing", len(required) - present}, {"risky", riskCount}},
		Items: items, Warnings: warnings}, nil
}
