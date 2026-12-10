// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcascore

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

const GradingSchema = "devicerca-bench/grading/v1"

const GradingFile = "grading.json"

const maxGradingBytes = 1 << 20

type GradingInputs struct {
	Schema string `json:"schema"`
	ItemID string `json:"item_id"`
	Stamp  Stamp  `json:"stamp"`

	AskedUnder string `json:"asked_under"`

	Checks FactChecks `json:"fact_checks"`

	Agreement Agreement `json:"agreement"`

	Posted []PostedAsk `json:"posted"`
}

type Stamp struct {
	KeySet             string `json:"key_set"`
	KeySetSHA256       string `json:"key_set_sha256"`
	KeySHA256          string `json:"key_sha256"`
	ReviewLedgerSHA256 string `json:"review_ledger_sha256,omitempty"`
}

func (s Stamp) On(sc benchscore.ItemScore) benchscore.ItemScore {
	sc.Ruler.KeySet, sc.Ruler.KeySetSHA256, sc.KeySHA256 = s.KeySet, s.KeySetSHA256, s.KeySHA256
	if s.ReviewLedgerSHA256 != "" && benchscore.ReadsReviewedKeys(sc.Ruler.Rules) {
		sc.Ruler.ReviewLedgerSHA256 = s.ReviewLedgerSHA256
	}
	return sc
}

type FactChecks struct {
	RerunSHA256 string                             `json:"rerun_sha256"`
	Outcomes    map[string]benchscore.RerunOutcome `json:"outcomes"`
	Revised     int                                `json:"revised"`
}

func FactChecksOf(c benchscore.FactChecks) FactChecks {
	return FactChecks{RerunSHA256: c.RerunSHA256, Outcomes: maps.Clone(c.Outcomes), Revised: c.Revised}
}

func (c FactChecks) Read() benchscore.FactChecks {
	out := benchscore.FactChecks{RerunSHA256: c.RerunSHA256, Outcomes: maps.Clone(c.Outcomes), Revised: c.Revised}
	if out.Outcomes == nil {
		out.Outcomes = map[string]benchscore.RerunOutcome{}
	}
	return out
}

type Agreement struct {
	State    benchscore.CauseAgreement `json:"state"`
	Place    []string                  `json:"place,omitempty"`
	Reviewed bool                      `json:"reviewed,omitempty"`
}

func AgreementOf(a benchscore.AuthorsAgreement) Agreement {
	return Agreement{State: a.State, Place: slices.Clone(a.Place), Reviewed: a.Reviewed}
}

func (a Agreement) Read() benchscore.AuthorsAgreement {
	return benchscore.AuthorsAgreement{State: a.State, Place: slices.Clone(a.Place), Reviewed: a.Reviewed}
}

type PostedAsk struct {
	ID   string `json:"id"`
	Fact string `json:"fact"`
}

func (in GradingInputs) Facts() ([]string, map[string]string) {
	facts := make([]string, len(in.Posted))
	if len(in.Posted) == 0 {
		return facts, nil
	}
	byPosted := make(map[string]string, len(in.Posted))
	for i, p := range in.Posted {
		facts[i], byPosted[p.ID] = p.Fact, p.Fact
	}
	return facts, byPosted
}

func (in GradingInputs) Check(k benchscore.Key) error {
	switch {
	case in.Schema != GradingSchema:
		return fmt.Errorf("schema %q, not %s", rcacontract.Clip(in.Schema), GradingSchema)
	case in.ItemID != k.ItemID:
		return fmt.Errorf("it is for item %q, the key for %q", rcacontract.Clip(in.ItemID), rcacontract.Clip(k.ItemID))
	case in.Stamp.KeySet == "" || in.Stamp.KeySetSHA256 == "" || in.Stamp.KeySHA256 == "":
		return errors.New("its stamp names no key set, freeze or key file digest")
	case !slices.Contains(rcacontract.PinnedVersions(), in.AskedUnder):
		return fmt.Errorf("it asks under contract version %q, which no schema digest is pinned to", rcacontract.Clip(in.AskedUnder))
	case !slices.Contains(benchscore.AllCauseAgreements(), in.Agreement.State):
		return fmt.Errorf("agreement %q is not one the scorer reads", rcacontract.Clip(string(in.Agreement.State)))
	case in.Agreement.State == benchscore.CauseAgreementSharedPlace && len(in.Agreement.Place) == 0:
		return errors.New("its agreement is at a shared place and names no place")
	}
	stated := map[string]bool{}
	for _, f := range k.Facts {
		stated[f.ID] = true
		if _, ok := in.Checks.Outcomes[f.ID]; !ok {
			return fmt.Errorf("the key's fact %q has no fact check", rcacontract.Clip(f.ID))
		}
	}
	for id, o := range in.Checks.Outcomes {
		if !stated[id] || !o.Known() {
			return fmt.Errorf("fact check %q (%q) is not a fact the key states with a known outcome", rcacontract.Clip(id), rcacontract.Clip(string(o)))
		}
	}
	asks := k.Asks()
	if len(in.Posted) != len(asks) {
		return fmt.Errorf("it posts %d asks, the key states %d", len(in.Posted), len(asks))
	}
	seen := map[string]bool{}
	for i, p := range in.Posted {
		if p.Fact != asks[i].ID || p.ID == "" || seen[p.ID] {
			return fmt.Errorf("posted ask %d (%q for %q) is not the key's ask %q under an id of its own", i+1, rcacontract.Clip(p.ID), rcacontract.Clip(p.Fact), asks[i].ID)
		}
		seen[p.ID] = true
	}
	return nil
}

func DecodeGrading(r io.Reader) (GradingInputs, error) {
	var in GradingInputs
	err := benchscore.DecodeLimited(r, maxGradingBytes, "grading inputs file", &in)
	return in, err
}
