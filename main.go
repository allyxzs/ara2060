// ARA 2060 Food Futures Lab — local/private, stdlib only, 127.0.0.1:20600.
package main

import (
	"fmt"
	"net/http"
	"os"
)

func show(s Summary, lang string) {
	title := "ARA 2060 — Food Futures Lab (demo, 2026-12-18)"
	switch lang {
	case "pt":
		title = "ARA 2060 — Laboratório de Futuros da Comida (demo, 2026-12-18)"
	case "es":
		title = "ARA 2060 — Laboratorio de Futuros de la Comida (demo, 2026-12-18)"
	}
	fmt.Println(title)
	for _, a := range s.Ranking {
		fmt.Printf("- %-20s score %5.1f %-10s harvest %8.0f kg protein %7.1f kg (%4.1f people) water %6.1f m3 energy %6.1f MWh -> %v\n",
			a.Name, a.Score, a.Level, a.AnnualKg, a.ProteinKg, a.PeopleProtein,
			a.WaterM3, a.EnergyMwh, a.Actions)
	}
	fmt.Printf("%d systems · mean score %.1f · best %s · total %.0f kg · protein %.1f kg\n",
		s.Count, s.MeanScore, s.Best, s.TotalAnnualKg, s.TotalProteinKg)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara2060 1.0.0")
	case "demo":
		sum, err := assess(demoSystems())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(sum, lang)
	case "lab", "laboratorio":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara2060 lab exemplo/sistemas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		systems, err := parseSystems(raw)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		sum, err := assess(systems)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(sum, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(chartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 2060 Food Futures Lab at http://127.0.0.1:20600")
		if err := http.ListenAndServe("127.0.0.1:20600", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | lab <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
