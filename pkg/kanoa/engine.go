package kanoa

import (
	"fmt"
	"sort"
	"strings"
)

type ParticipantClassification struct {
	FeatureID     string    `json:"feature_id"`
	ParticipantID string    `json:"participant_id"`
	Class         KanoClass `json:"class"`
	Rationale     string    `json:"rationale"`
	Questionable  bool      `json:"questionable"`
}

type FeatureSummary struct {
	FeatureID          string                      `json:"feature_id"`
	Label              string                      `json:"label"`
	Class              KanoClass                   `json:"class"`
	Counts             map[KanoClass]int           `json:"counts"`
	ParticipantClasses []ParticipantClassification `json:"participant_classes"`
	HardFilter         bool                        `json:"hard_filter"`
	ReverseWarning     bool                        `json:"reverse_warning"`
	Split              bool                        `json:"split"`
	Questionable       bool                        `json:"questionable"`
	FollowUpQuestion   string                      `json:"follow_up_question"`
}

type OptionScore struct {
	OptionID           string   `json:"option_id"`
	Name               string   `json:"name"`
	Eliminated         bool     `json:"eliminated"`
	EliminationReasons []string `json:"elimination_reasons"`
	PerformanceScore   float64  `json:"performance_score"`
	DelightScore       float64  `json:"delight_score"`
	ReverseBurden      float64  `json:"reverse_burden"`
	InformationGaps    []string `json:"information_gaps"`
	Verdict            string   `json:"verdict"`
}

type DecisionSummary struct {
	CaseTitle           string           `json:"case_title"`
	FeatureSummaries    []FeatureSummary `json:"feature_summaries"`
	OptionScores        []OptionScore    `json:"option_scores"`
	MustBeFailures      []string         `json:"must_be_failures"`
	DelightCandidates   []string         `json:"delight_candidates"`
	ReverseWarnings     []string         `json:"reverse_warnings"`
	UnresolvedQuestions []string         `json:"unresolved_questions"`
	Recommendation      string           `json:"recommendation"`
	SafetyBoundary      string           `json:"safety_boundary"`
}

func ClassifyPair(functional, dysfunctional Reaction) (KanoClass, bool, string) {
	f, d := NormalizeReaction(string(functional)), NormalizeReaction(string(dysfunctional))
	if f == Like && d == Dislike {
		return Performance, false, "satisfaction rises when present and falls when absent"
	}
	if (f == Expect || f == Neutral || f == Tolerate) && d == Dislike {
		return MustBe, false, "absence creates dissatisfaction while presence is mostly expected"
	}
	if f == Like && (d == Neutral || d == Tolerate || d == Expect) {
		return Attractive, false, "presence delights but absence is acceptable"
	}
	if (f == Neutral || f == Tolerate || f == Expect) && (d == Neutral || d == Tolerate || d == Expect) {
		return Indifferent, false, "neither presence nor absence strongly changes satisfaction"
	}
	if f == Dislike && (d == Like || d == Expect || d == Neutral || d == Tolerate) {
		return Reverse, false, "presence appears to reduce satisfaction or add burden"
	}
	if f == Like && d == Like {
		return Questionable, true, "likes both presence and absence; ask what tradeoff is being expressed"
	}
	if f == Dislike && d == Dislike {
		return Questionable, true, "dislikes both presence and absence; wording may be ambiguous"
	}
	return Questionable, true, fmt.Sprintf("unrecognized Kano pair: %s/%s", f, d)
}

func Analyze(dc DecisionCase) DecisionSummary {
	participantByID := map[string]Participant{}
	for _, p := range dc.Participants {
		participantByID[p.ID] = p
	}
	featureByID := map[string]Feature{}
	for _, f := range dc.Features {
		featureByID[f.ID] = f
	}
	responsesByFeature := map[string][]KanoResponse{}
	for _, r := range dc.Responses {
		responsesByFeature[r.FeatureID] = append(responsesByFeature[r.FeatureID], r)
	}

	var fsums []FeatureSummary
	for _, f := range dc.Features {
		counts := map[KanoClass]int{}
		weighted := map[KanoClass]float64{}
		var pcs []ParticipantClassification
		hard, rev, questionable := f.Constraint, false, false
		for _, r := range responsesByFeature[f.ID] {
			class, q, why := ClassifyPair(r.Functional, r.Dysfunctional)
			counts[class]++
			w := 1.0
			if p, ok := participantByID[r.ParticipantID]; ok {
				w = p.Weight()
				if (p.Importance >= 4 || p.SafetyRole) && class == MustBe {
					hard = true
				}
			}
			weighted[class] += w
			if class == Reverse {
				rev = true
			}
			if q {
				questionable = true
			}
			pcs = append(pcs, ParticipantClassification{FeatureID: f.ID, ParticipantID: r.ParticipantID, Class: class, Rationale: why, Questionable: q})
		}
		major := dominant(weighted)
		if len(weighted) == 0 {
			major = Questionable
			questionable = true
		}
		split := len(weighted) > 1
		if split && !questionable {
			major = Mixed
		}
		follow := ""
		if split {
			follow = "Ask who is most affected by '" + f.Label + "' and whether this is a must-have, tie-breaker, or annoyance."
		}
		if questionable {
			follow = "Rewrite the paired question for '" + f.Label + "' using a concrete product behavior."
		}
		fsums = append(fsums, FeatureSummary{FeatureID: f.ID, Label: f.Label, Class: major, Counts: counts, ParticipantClasses: pcs, HardFilter: hard || major == MustBe, ReverseWarning: rev || f.MaintenanceBurden || f.PrivacyBurden, Split: split, Questionable: questionable, FollowUpQuestion: follow})
	}

	var scores []OptionScore
	for _, opt := range dc.Options {
		scores = append(scores, scoreOption(opt, dc.Evidence, fsums))
	}
	sort.Slice(scores, func(i, j int) bool {
		if scores[i].Eliminated != scores[j].Eliminated {
			return !scores[i].Eliminated
		}
		return net(scores[i]) > net(scores[j])
	})

	s := DecisionSummary{CaseTitle: dc.Title, FeatureSummaries: fsums, OptionScores: scores}
	for _, f := range fsums {
		if f.HardFilter {
			s.MustBeFailures = append(s.MustBeFailures, f.Label+" must be proven before scoring")
		}
		if f.Class == Attractive || strings.Contains(strings.ToLower(f.Label), "delight") {
			s.DelightCandidates = append(s.DelightCandidates, f.Label)
		}
		if f.ReverseWarning {
			s.ReverseWarnings = append(s.ReverseWarnings, f.Label+" may create reverse-quality burden")
		}
		if f.FollowUpQuestion != "" {
			s.UnresolvedQuestions = append(s.UnresolvedQuestions, f.FollowUpQuestion)
		}
	}
	if strings.TrimSpace(dc.SafetyNotes) != "" {
		s.SafetyBoundary = "Standards/professional guidance dominates preference scoring: " + dc.SafetyNotes
	}
	if len(scores) == 0 {
		s.Recommendation = "Add candidate options before choosing."
	} else if scores[0].Eliminated {
		s.Recommendation = "No option clears the must-be filters; buy less, buy later, or ask for missing evidence."
	} else {
		s.Recommendation = "Safest current baseline: " + scores[0].Name + ". Compare performance only after must-be evidence is confirmed."
	}
	return s
}

func dominant(m map[KanoClass]float64) KanoClass {
	var best KanoClass
	var bw float64 = -1
	for k, v := range m {
		if v > bw {
			best, bw = k, v
		}
	}
	return best
}
func net(o OptionScore) float64 { return o.PerformanceScore + o.DelightScore - o.ReverseBurden }

func scoreOption(opt Option, evidence []OptionFeatureEvidence, fsums []FeatureSummary) OptionScore {
	byFeature := map[string]OptionFeatureEvidence{}
	for _, e := range evidence {
		if e.OptionID == opt.ID {
			byFeature[e.FeatureID] = e
		}
	}
	o := OptionScore{OptionID: opt.ID, Name: opt.Name, Verdict: "needs review"}
	for _, fs := range fsums {
		e, ok := byFeature[fs.FeatureID]
		if !ok || e.Unknown {
			if fs.HardFilter {
				o.InformationGaps = append(o.InformationGaps, fs.Label)
			}
			continue
		}
		if fs.HardFilter && !e.Present {
			o.Eliminated = true
			o.EliminationReasons = append(o.EliminationReasons, "missing must-be: "+fs.Label)
		}
		switch fs.Class {
		case Performance:
			if e.Present {
				o.PerformanceScore += max(e.PerformanceValue, e.PresenceLevel)
			}
		case Attractive:
			if e.Present {
				o.DelightScore += 1 + 0.5*e.PresenceLevel
			}
		case Reverse:
			if e.Present {
				o.ReverseBurden += 2 + e.PresenceLevel
			}
		case Mixed:
			if e.Present {
				o.PerformanceScore += .4 * max(e.PerformanceValue, e.PresenceLevel)
				o.ReverseBurden += .3
			}
		}
	}
	if o.Eliminated {
		o.Verdict = "eliminated before weighted scoring"
	} else if o.ReverseBurden > o.PerformanceScore+o.DelightScore {
		o.Verdict = "overfeatured or annoyance-heavy"
	} else if o.DelightScore > o.PerformanceScore {
		o.Verdict = "delight-led tie-breaker; verify basics first"
	} else {
		o.Verdict = "viable baseline"
	}
	return o
}
func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
