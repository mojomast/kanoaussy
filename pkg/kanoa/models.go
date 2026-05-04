package kanoa

import "strings"

type Reaction string

const (
	Like     Reaction = "like"
	Expect   Reaction = "expect"
	Neutral  Reaction = "neutral"
	Tolerate Reaction = "tolerate"
	Dislike  Reaction = "dislike"
)

type KanoClass string

const (
	MustBe       KanoClass = "must_be"
	Performance  KanoClass = "performance"
	Attractive   KanoClass = "attractive"
	Indifferent  KanoClass = "indifferent"
	Reverse      KanoClass = "reverse"
	Questionable KanoClass = "questionable"
	Mixed        KanoClass = "mixed"
)

type Participant struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Segment      string  `json:"segment"`
	Importance   int     `json:"importance"`
	SafetyRole   bool    `json:"safety_role"`
	VotingWeight float64 `json:"voting_weight,omitempty"`
}

type Feature struct {
	ID                string `json:"id"`
	Label             string `json:"label"`
	Description       string `json:"description"`
	Constraint        bool   `json:"constraint"`
	CostDriver        bool   `json:"cost_driver"`
	MaintenanceBurden bool   `json:"maintenance_burden"`
	PrivacyBurden     bool   `json:"privacy_burden"`
	SourceNote        string `json:"source_note"`
}

type KanoResponse struct {
	FeatureID     string   `json:"feature_id"`
	ParticipantID string   `json:"participant_id"`
	Functional    Reaction `json:"functional"`
	Dysfunctional Reaction `json:"dysfunctional"`
	Confidence    int      `json:"confidence"`
	Comment       string   `json:"comment"`
}

type Option struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	VendorNote    string  `json:"vendor_note"`
	ReturnWindow  string  `json:"return_window"`
	Warranty      string  `json:"warranty"`
	Dimensions    string  `json:"dimensions"`
	RecurringCost float64 `json:"recurring_cost"`
	Notes         string  `json:"notes"`
}

type OptionFeatureEvidence struct {
	OptionID         string  `json:"option_id"`
	FeatureID        string  `json:"feature_id"`
	Present          bool    `json:"present"`
	PresenceLevel    float64 `json:"presence_level"`
	PerformanceValue float64 `json:"performance_value"`
	EvidenceNote     string  `json:"evidence_note"`
	Unknown          bool    `json:"unknown"`
}

type DecisionCase struct {
	Title              string                  `json:"title"`
	Category           string                  `json:"category"`
	Deadline           string                  `json:"deadline"`
	BudgetMin          float64                 `json:"budget_min"`
	BudgetMax          float64                 `json:"budget_max"`
	ReplacementContext string                  `json:"replacement_context"`
	SafetyNotes        string                  `json:"safety_notes"`
	Status             string                  `json:"status"`
	Participants       []Participant           `json:"participants"`
	Features           []Feature               `json:"features"`
	Responses          []KanoResponse          `json:"responses"`
	Options            []Option                `json:"options"`
	Evidence           []OptionFeatureEvidence `json:"evidence"`
}

func NormalizeReaction(s string) Reaction {
	s = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, "-", "_")))
	s = strings.ReplaceAll(s, " ", "_")
	switch s {
	case "like", "liked", "satisfied":
		return Like
	case "expect", "must", "must_be", "basic":
		return Expect
	case "neutral", "no_feeling", "fine":
		return Neutral
	case "tolerate", "live_with", "accept":
		return Tolerate
	case "dislike", "hate", "unacceptable":
		return Dislike
	default:
		return Reaction(s)
	}
}

func (p Participant) Weight() float64 {
	w := p.VotingWeight
	if w <= 0 {
		w = 1
	}
	if p.Importance >= 4 {
		w += .75
	}
	if p.SafetyRole {
		w += 1
	}
	return w
}
