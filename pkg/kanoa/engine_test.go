package kanoa

import "testing"

func TestClassifyCanonicalPairs(t *testing.T) {
	tests := []struct {
		f, d Reaction
		want KanoClass
	}{
		{Like, Dislike, Performance}, {Expect, Dislike, MustBe}, {Neutral, Dislike, MustBe}, {Like, Neutral, Attractive}, {Neutral, Neutral, Indifferent}, {Dislike, Neutral, Reverse}, {Like, Like, Questionable}, {Dislike, Dislike, Questionable},
	}
	for _, tt := range tests {
		got, _, _ := ClassifyPair(tt.f, tt.d)
		if got != tt.want {
			t.Fatalf("%s/%s got %s want %s", tt.f, tt.d, got, tt.want)
		}
	}
}

func TestAnalyzeEliminatesMissingMustBe(t *testing.T) {
	dc := DecisionCase{Title: "bike", Participants: []Participant{{ID: "p", Importance: 5, SafetyRole: true}}, Features: []Feature{{ID: "helmet", Label: "Helmet included", Constraint: true}, {ID: "bell", Label: "Cute bell"}}, Responses: []KanoResponse{{"helmet", "p", Expect, Dislike, 5, ""}, {"bell", "p", Like, Neutral, 3, ""}}, Options: []Option{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}, Evidence: []OptionFeatureEvidence{{"a", "helmet", false, 0, 0, "", false}, {"a", "bell", true, 1, 1, "", false}, {"b", "helmet", true, 1, 1, "", false}, {"b", "bell", false, 0, 0, "", false}}}
	s := Analyze(dc)
	if len(s.OptionScores) < 2 {
		t.Fatal("scores missing")
	}
	if s.OptionScores[0].Name != "B" || s.OptionScores[0].Eliminated {
		t.Fatalf("expected B viable first: %+v", s.OptionScores)
	}
	if !s.OptionScores[1].Eliminated {
		t.Fatalf("expected A eliminated")
	}
}

func TestAnalyzeFlagsReverse(t *testing.T) {
	dc := DecisionCase{Title: "tablet", Participants: []Participant{{ID: "p", Importance: 4}}, Features: []Feature{{ID: "sub", Label: "Subscription cloud", PrivacyBurden: true}}, Responses: []KanoResponse{{"sub", "p", Dislike, Neutral, 4, ""}}, Options: []Option{{ID: "x", Name: "X"}}, Evidence: []OptionFeatureEvidence{{"x", "sub", true, 1, 1, "", false}}}
	s := Analyze(dc)
	if len(s.ReverseWarnings) == 0 || s.OptionScores[0].ReverseBurden <= 0 {
		t.Fatalf("expected reverse warning: %+v", s)
	}
}

func TestAnalyzePreservesSplit(t *testing.T) {
	dc := DecisionCase{Title: "mattress", Participants: []Participant{{ID: "a", Importance: 5}, {ID: "b", Importance: 5}}, Features: []Feature{{ID: "firm", Label: "Extra firm"}}, Responses: []KanoResponse{{"firm", "a", Like, Dislike, 5, ""}, {"firm", "b", Dislike, Neutral, 5, ""}}}
	s := Analyze(dc)
	if !s.FeatureSummaries[0].Split || s.FeatureSummaries[0].Class != Mixed {
		t.Fatalf("expected mixed split: %+v", s.FeatureSummaries[0])
	}
}

func TestSafetyBoundary(t *testing.T) {
	s := Analyze(DecisionCase{Title: "carrier", SafetyNotes: "check official recall data"})
	if s.SafetyBoundary == "" {
		t.Fatal("missing safety boundary")
	}
}
func TestNormalizeReaction(t *testing.T) {
	if NormalizeReaction("must be") != Expect || NormalizeReaction("HATE") != Dislike {
		t.Fatal("normalization failed")
	}
}
func TestParticipantWeight(t *testing.T) {
	if (Participant{Importance: 5, SafetyRole: true}.Weight()) <= 2 {
		t.Fatal("important safety role should weigh more")
	}
}
