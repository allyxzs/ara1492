package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var actionLabels = map[string]map[string]string{
	"en": {"shield": "shield it", "redirect": "redirect downward", "warm": "warmer lamp (≤3000K)", "dim": "dim after peak", "curfew": "curfew / timer"},
	"pt": {"shield": "blindar", "redirect": "redirecionar para baixo", "warm": "lâmpada mais quente (≤3000K)", "dim": "reduzir após o pico", "curfew": "horário de desligar"},
	"es": {"shield": "apantallarla", "redirect": "redirigir hacia abajo", "warm": "lámpara más cálida (≤3000K)", "dim": "atenuar tras el pico", "curfew": "horario de apagado"},
}

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1492 — Light Pollution Action Plan (demo, 2026-12-18)",
		"pt": "ARA 1492 — Plano de Ação contra Poluição Luminosa (demo, 2026-12-18)",
		"es": "ARA 1492 — Plan de Acción contra la Contaminación Lumínica (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		acts := make([]string, len(r.Actions))
		for i, a := range r.Actions {
			acts[i] = actionLabels[lang][a]
		}
		plan := strings.Join(acts, "; ")
		if plan == "" {
			plan = map[string]string{"en": "keep as is", "pt": "manter como está", "es": "mantener como está"}[lang]
		}
		fmt.Printf("- %-28s score %5.1f [%s]  wasted %7.1f lm  %5.0fK  up %4.1f%%  -> %s\n",
			r.Name, r.Score, r.Grade, r.WastedLumens, r.ColorTempK, r.UpwardPercent, plan)
	}
	fmt.Printf("mean score %.1f · wasted %.0f of %.0f lm (%.1f%%) · worst: %s · %d/%d need action\n",
		s.MeanScore, s.WastedLumens, s.TotalLumens, s.WastePercent, s.WorstFixture, s.NeedingAction, s.Count)
	fmt.Printf("plan projection: upward waste -%.1f%% · saves %.0f lumen-hours/night\n",
		s.ProjectedWasteCut, s.ProjectedSavedLH)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1492 1.0.0")
	case "demo":
		s, err := Audit(DemoFixtures())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "audit", "auditar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1492 audit exemplo/fixtures.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req auditRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Audit(req.Fixtures)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoFixtures())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | audit <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
