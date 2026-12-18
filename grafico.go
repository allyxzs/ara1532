package main

import "fmt"

func ChartSVG() string {
	s, _ := Analyze(DemoInput())
	bars := ""
	for i, it := range s.Items {
		w := 8.0
		if it.Value > 0 { w = 560 }
		y := 70 + i*64
		color := "#38bdf8"
		if i%2 == 1 { color = "#facc15" }
		bars += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#dbeafe\" font-size=\"17\">%s</text><rect x=\"30\" y=\"%d\" width=\"%.1f\" height=\"18\" rx=\"9\" fill=\"%s\"/><text x=\"%.1f\" y=\"%d\" fill=\"#fff\" font-size=\"16\">%s</text>\n", y+22, it.Name, y+30, w, color, 40+w, y+45, it.Status)
	}
	h := 110 + len(s.Items)*64
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\"><rect width=\"760\" height=\"%d\" fill=\"#070b14\"/><text x=\"30\" y=\"42\" fill=\"#fff\" font-size=\"24\" font-weight=\"bold\">ARA 1532 — Real Estate Contract Checker</text>\n%s</svg>\n", h, h, h, bars)
}
