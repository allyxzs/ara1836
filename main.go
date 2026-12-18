package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	// accept --lang en|pt|es anywhere (page/READMEs carry the 3 languages)
	filtered := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	args = filtered
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1836 1.0.0")
	case "demo":
		fmt.Print(Report(Analyze(DemoInput())))
	case "check", "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1836 check exemplo/checkins.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(Report(Analyze(in)))
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG(Analyze(DemoInput()))), 0644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | check <file.json> | grafico [file.svg] | serve | --version")
		os.Exit(2)
	}
}
