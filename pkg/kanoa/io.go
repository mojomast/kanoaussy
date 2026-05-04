package kanoa

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func LoadCase(path string) (DecisionCase, error) {
	info, err := os.Stat(path)
	if err != nil {
		return DecisionCase{}, err
	}
	if info.IsDir() {
		var cases []DecisionCase
		err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ".json") {
				c, e := LoadCase(p)
				if e == nil {
					cases = append(cases, c)
				}
			}
			return nil
		})
		if err != nil {
			return DecisionCase{}, err
		}
		if len(cases) == 0 {
			return DecisionCase{}, errors.New("no JSON decision cases found in directory")
		}
		if len(cases) == 1 {
			return cases[0], nil
		}
		return MergeCases(cases), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return DecisionCase{}, err
	}
	var dc DecisionCase
	if err := json.Unmarshal(b, &dc); err != nil {
		return DecisionCase{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return dc, nil
}

func MergeCases(cases []DecisionCase) DecisionCase {
	base := DecisionCase{Title: "Kanoa portfolio", Category: "multiple decisions"}
	for _, c := range cases {
		prefix := slug(c.Title)
		base.Participants = append(base.Participants, c.Participants...)
		for _, f := range c.Features {
			f.ID = prefix + ":" + f.ID
			base.Features = append(base.Features, f)
		}
		for _, r := range c.Responses {
			r.FeatureID = prefix + ":" + r.FeatureID
			base.Responses = append(base.Responses, r)
		}
		for _, o := range c.Options {
			o.ID = prefix + ":" + o.ID
			base.Options = append(base.Options, o)
		}
		for _, e := range c.Evidence {
			e.OptionID = prefix + ":" + e.OptionID
			e.FeatureID = prefix + ":" + e.FeatureID
			base.Evidence = append(base.Evidence, e)
		}
	}
	return base
}

func slug(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

func WriteSample(path string) error { return os.WriteFile(path, []byte(SampleJSON()), 0644) }

func SampleJSON() string {
	dc := DecisionCase{
		Title: "Choose a shared countertop dishwasher", Category: "appliance", BudgetMin: 250, BudgetMax: 520, Deadline: "next month", SafetyNotes: "Follow manufacturer installation, electrical, plumbing, and rental rules.", Status: "draft",
		Participants: []Participant{{ID: "primary", Name: "Primary cook", Segment: "primary user", Importance: 5, SafetyRole: true}, {ID: "maintainer", Name: "Person who cleans filters", Segment: "maintainer", Importance: 4}, {ID: "payer", Name: "Budget holder", Segment: "payer", Importance: 3}},
		Features:     []Feature{{ID: "fits", Label: "Fits under cabinet and faucet", Constraint: true, Description: "Physical fit with adapter"}, {ID: "quiet", Label: "Quiet cycle", Description: "Low noise during evening use"}, {ID: "smart", Label: "App-controlled smart cycle", PrivacyBurden: true, MaintenanceBurden: true}, {ID: "window", Label: "Visible wash window", Description: "Unexpected delight for checking progress"}},
		Responses:    []KanoResponse{{"fits", "primary", Expect, Dislike, 5, "No fit means no purchase"}, {"fits", "maintainer", Neutral, Dislike, 4, "Rental compatibility matters"}, {"quiet", "primary", Like, Dislike, 4, "Noise affects calls"}, {"quiet", "payer", Like, Neutral, 3, "Nice if affordable"}, {"smart", "primary", Dislike, Neutral, 4, "No app accounts"}, {"smart", "payer", Dislike, Neutral, 4, "Avoid subscriptions"}, {"window", "primary", Like, Neutral, 3, "Fun and useful"}, {"window", "maintainer", Neutral, Neutral, 3, "Does not matter"}},
		Options:      []Option{{ID: "basic", Name: "Basic compact", Price: 310, Warranty: "1 year"}, {ID: "plus", Name: "Quiet Plus", Price: 430, Warranty: "2 years"}, {ID: "smartmax", Name: "SmartMax", Price: 500, RecurringCost: 3.99}},
		Evidence:     []OptionFeatureEvidence{{"basic", "fits", true, 1, 1, "measured", false}, {"basic", "quiet", false, 0, 0, "52 dB", false}, {"basic", "smart", false, 0, 0, "manual controls", false}, {"basic", "window", false, 0, 0, "solid door", false}, {"plus", "fits", true, 1, 1, "measured", false}, {"plus", "quiet", true, 1, 8, "44 dB", false}, {"plus", "smart", false, 0, 0, "manual controls", false}, {"plus", "window", true, .6, .5, "small porthole", false}, {"smartmax", "fits", true, 1, 1, "measured", false}, {"smartmax", "quiet", true, .7, 7, "46 dB", false}, {"smartmax", "smart", true, 1, 1, "requires app", false}, {"smartmax", "window", true, 1, 1, "large window", false}},
	}
	b, _ := json.MarshalIndent(dc, "", "  ")
	return string(b) + "\n"
}
