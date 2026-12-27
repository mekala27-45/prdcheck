// Command prdcheck reviews a product requirements document in
// Markdown and reports whether it is ready to build from.
//
// Usage:
//
//	prdcheck demo
//	prdcheck eval
//	prdcheck review <file.md|-> [--format text|md|html|json] [--out dir] [--min-score N]
//
// Exit codes: 0 reviewed and at or above the minimum score,
// 1 below the minimum score or an evaluation gate failed,
// 2 input refused or bad flags.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mekala27-45/prdcheck/internal/check"
	"github.com/mekala27-45/prdcheck/internal/eval"
	"github.com/mekala27-45/prdcheck/internal/export"
	"github.com/mekala27-45/prdcheck/internal/parse"
	"github.com/mekala27-45/prdcheck/internal/sample"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: prdcheck demo | eval | review <file.md|-> [--format text|md|html|json] [--out dir] [--min-score N]")
		return 2
	}
	switch args[0] {
	case "demo":
		return demo(stdout)
	case "eval":
		return runEval(stdout)
	case "review":
		return review(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		return 2
	}
}

func demo(stdout io.Writer) int {
	for _, s := range []struct{ name, text string }{
		{"strong sample", sample.Strong},
		{"medium sample", sample.Medium},
		{"weak sample", sample.Weak},
	} {
		doc, err := parse.Parse(s.text)
		if err != nil {
			fmt.Fprintf(stdout, "%s refused: %v\n", s.name, err)
			return 1
		}
		rep := check.Review(doc)
		fmt.Fprintf(stdout, "%s: %s\n  readiness %d of 100, grade %s, verdict %s, %d blockers, %d majors, %d minors\n",
			s.name, rep.Title, rep.Score, rep.Grade, rep.Verdict, rep.Blockers, rep.Majors, rep.Minors)
		for _, is := range rep.Issues {
			fmt.Fprintf(stdout, "  [%s] %s: %s\n", is.Severity, is.Rule, is.Message)
		}
	}
	return 0
}

func runEval(stdout io.Writer) int {
	gates := eval.Run()
	passed := 0
	for _, g := range gates {
		status := "pass"
		if g.Pass {
			passed++
		} else {
			status = "FAIL"
		}
		fmt.Fprintf(stdout, "%s %s: %s\n", status, g.Name, g.Detail)
	}
	fmt.Fprintf(stdout, "evaluation %d of %d gates passed\n", passed, len(gates))
	if passed != len(gates) {
		return 1
	}
	return 0
}

func review(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("review", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "text", "output format: text, md, html, or json")
	out := fs.String("out", "", "directory to write report.md, report.html, and report.json")
	minScore := fs.Int("min-score", 0, "exit 1 when the readiness score is below this")
	// Flags may come before or after the file name.
	var positional []string
	rest := args
	for len(rest) > 0 {
		if err := fs.Parse(rest); err != nil {
			return 2
		}
		rest = fs.Args()
		if len(rest) > 0 {
			positional = append(positional, rest[0])
			rest = rest[1:]
		}
	}
	if len(positional) != 1 {
		fmt.Fprintln(stderr, "review needs exactly one file path, or - for stdin")
		return 2
	}
	var data []byte
	var err error
	if positional[0] == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(positional[0])
	}
	if err != nil {
		fmt.Fprintf(stderr, "cannot read input: %v\n", err)
		return 2
	}
	doc, err := parse.Parse(string(data))
	if err != nil {
		if refusal, ok := err.(*parse.Refusal); ok {
			for _, p := range refusal.Problems {
				fmt.Fprintf(stderr, "refused: %s\n", p)
			}
		} else {
			fmt.Fprintf(stderr, "refused: %v\n", err)
		}
		return 2
	}
	rep := check.Review(doc)
	if *out != "" {
		if err := os.MkdirAll(*out, 0o755); err != nil {
			fmt.Fprintf(stderr, "cannot create output directory: %v\n", err)
			return 2
		}
		jsonText, err := export.JSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "cannot render json: %v\n", err)
			return 2
		}
		files := map[string]string{
			"report.md":   export.Markdown(rep),
			"report.html": export.HTML(rep),
			"report.json": jsonText,
		}
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(*out, name), []byte(content), 0o644); err != nil {
				fmt.Fprintf(stderr, "cannot write %s: %v\n", name, err)
				return 2
			}
		}
	}
	switch *format {
	case "text":
		fmt.Fprint(stdout, export.Text(rep))
	case "md":
		fmt.Fprint(stdout, export.Markdown(rep))
	case "html":
		fmt.Fprint(stdout, export.HTML(rep))
	case "json":
		jsonText, err := export.JSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "cannot render json: %v\n", err)
			return 2
		}
		fmt.Fprint(stdout, jsonText)
	default:
		fmt.Fprintf(stderr, "unknown format %q\n", *format)
		return 2
	}
	if rep.Score < *minScore {
		fmt.Fprintf(stderr, "readiness %d is below the minimum score %d\n", rep.Score, *minScore)
		return 1
	}
	return 0
}
