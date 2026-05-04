package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mojomast/kanoaussy/pkg/kanoa"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "kanoa:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("kanoa", flag.ContinueOnError)
	input := fs.String("input", ".kanoa", "JSON decision case file or directory")
	output := fs.String("output", "KANOA-REPORT.md", "output report path")
	format := fs.String("format", "markdown", "report format: markdown or json")
	sample := fs.Bool("sample", false, "write a sample decision JSON to --output")
	showVersion := fs.Bool("version", false, "print version")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Println("kanoa 1.0.0")
		return nil
	}
	if *sample {
		return kanoa.WriteSample(*output)
	}
	dc, err := kanoa.LoadCase(*input)
	if err != nil {
		return err
	}
	summary := kanoa.Analyze(dc)
	var rendered string
	if *format == "json" {
		rendered, err = kanoa.RenderJSON(summary)
		if err != nil {
			return err
		}
	} else if *format == "markdown" || *format == "md" {
		rendered = kanoa.RenderMarkdown(summary)
	} else {
		return fmt.Errorf("unknown --format %q", *format)
	}
	if err := os.MkdirAll(filepath.Dir(*output), 0755); err != nil && filepath.Dir(*output) != "." {
		return err
	}
	return os.WriteFile(*output, []byte(rendered), 0644)
}
