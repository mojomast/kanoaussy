package kanoa

import (
	"encoding/json"
	"strings"
	"testing"
)

func sampleSummary(t *testing.T) DecisionSummary {
	t.Helper()
	dc, err := LoadCaseFromString(SampleJSON())
	if err != nil {
		t.Fatal(err)
	}
	return Analyze(dc)
}
func LoadCaseFromString(s string) (DecisionCase, error) {
	var dc DecisionCase
	err := json.Unmarshal([]byte(s), &dc)
	return dc, err
}
func TestRenderMarkdownContainsCoreSections(t *testing.T) {
	md := RenderMarkdown(sampleSummary(t))
	for _, want := range []string{"Recommendation", "Feature classifications", "Option fit summary", "Reverse-quality warnings"} {
		if !strings.Contains(md, want) {
			t.Fatalf("missing %s in %s", want, md)
		}
	}
}
func TestRenderJSONValid(t *testing.T) {
	js, err := RenderJSON(sampleSummary(t))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(js), &v); err != nil {
		t.Fatal(err)
	}
	if v["case_title"] == "" {
		t.Fatal("missing title")
	}
}
