package kanoa

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSampleLoads(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sample.json")
	if err := WriteSample(p); err != nil {
		t.Fatal(err)
	}
	dc, err := LoadCase(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(dc.Features) < 4 || len(dc.Options) < 3 {
		t.Fatalf("bad sample %+v", dc)
	}
}
func TestLoadDirectoryMergesCases(t *testing.T) {
	dir := t.TempDir()
	if err := WriteSample(filepath.Join(dir, "a.json")); err != nil {
		t.Fatal(err)
	}
	if err := WriteSample(filepath.Join(dir, "b.json")); err != nil {
		t.Fatal(err)
	}
	dc, err := LoadCase(dir)
	if err != nil {
		t.Fatal(err)
	}
	if dc.Title != "Kanoa portfolio" || len(dc.Options) < 6 {
		t.Fatalf("bad merge %+v", dc)
	}
}
func TestLoadEmptyDirectoryErrors(t *testing.T) {
	dir := t.TempDir()
	_, err := LoadCase(dir)
	if err == nil {
		t.Fatal("expected error")
	}
}
func TestLoadInvalidJSONErrors(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bad.json")
	os.WriteFile(p, []byte("{"), 0644)
	_, err := LoadCase(p)
	if err == nil {
		t.Fatal("expected parse error")
	}
}
