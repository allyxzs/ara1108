package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func mmss(sec int) string { return fmt.Sprintf("%d:%02d", sec/60, sec%60) }

func printPlan(p Plan, lang string, demo bool) {
	title := text(lang, "title")
	if demo {
		title += " (" + text(lang, "demo") + ")"
	}
	fmt.Println(title)
	s := p.Session
	fmt.Printf("%s: %d %s · %s %d/10 · %s %d/5", text(lang, "session"),
		s.MinutesAvailable, text(lang, "minutes"), text(lang, "hunger"), s.Hunger,
		text(lang, "stress"), s.Stress)
	if s.Setting != "" {
		fmt.Printf(" · %s %s", text(lang, "setting"), s.Setting)
	}
	if len(s.Distractions) > 0 {
		fmt.Printf(" · %s", strings.Join(s.Distractions, ", "))
	}
	fmt.Println()
	fmt.Printf("%s: %d/100 (%s)\n", text(lang, "ready"), p.Readiness, text(lang, p.ReadinessBand+"_band"))
	fmt.Println(text(lang, "steps") + ":")
	for _, st := range p.Steps {
		fmt.Printf("  %s–%s  %-28s %s\n", mmss(st.StartSec), mmss(st.EndSec),
			text(lang, st.ID), mmss(st.Seconds))
	}
	fmt.Println(text(lang, "checkpts") + ":")
	for _, c := range p.Checkpoints {
		fmt.Printf("  %s  %s\n", mmss(c.AtSecond), text(lang, c.Prompt))
	}
	fmt.Println(text(lang, "checklist") + ":")
	for _, c := range p.Checklist {
		fmt.Printf("  [ ] %s\n", text(lang, c.Code))
	}
	fmt.Println(text(lang, "adjust") + ":")
	for _, a := range p.Adjustments {
		fmt.Printf("  - %s\n", text(lang, a))
	}
	fmt.Println(text(lang, "limits"))
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" || args[i+1] == "en" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 && !strings.HasPrefix(args[0], "--lang") {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1108 1.0.0")
	case "demo":
		p, err := BuildPlan(DemoSession())
		if err != nil {
			fail(err)
		}
		if hasFlag(args, "--json") {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(p)
		} else {
			printPlan(p, lang, true)
		}
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1108 plan exemplo/sessao.json [--json] [--lang en|pt|es]")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var s Session
		if err := json.Unmarshal(raw, &s); err != nil {
			fail(fmt.Errorf("invalid JSON: %w", err))
		}
		p, err := BuildPlan(s)
		if err != nil {
			fail(err)
		}
		if hasFlag(args, "--json") {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(p)
		} else {
			printPlan(p, lang, false)
		}
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		p, err := BuildPlan(DemoSession())
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(p)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> [--json] | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
