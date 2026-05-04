package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWritesSampleAndReport(t *testing.T) {
	dir := t.TempDir()
	sample := filepath.Join(dir, "case.json")
	report := filepath.Join(dir, "report.md")
	if err := run([]string{"--sample", "--output", sample}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"--input", sample, "--output", report}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(report)
	if !strings.Contains(string(b), "Feature Satisfaction Map") || !strings.Contains(string(b), "Quiet Plus") {
		t.Fatalf("bad report: %s", string(b))
	}
}

func TestRunJSON(t *testing.T) {
	dir := t.TempDir()
	sample := filepath.Join(dir, "case.json")
	out := filepath.Join(dir, "report.json")
	_ = run([]string{"--sample", "--output", sample})
	if err := run([]string{"--input", sample, "--output", out, "--format", "json"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if !strings.Contains(string(b), "option_scores") {
		t.Fatal(string(b))
	}
}

func TestRunRejectsUnknownFormat(t *testing.T) {
	if err := run([]string{"--format", "xml"}); err == nil {
		t.Fatal("expected error")
	}
}
