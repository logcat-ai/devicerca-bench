// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
)

type RerunOutcome string

const (
	RerunUnknown RerunOutcome = ""

	RerunReproduced RerunOutcome = "reproduced"

	RerunContradicted RerunOutcome = "contradicted"

	RerunFailed RerunOutcome = "failed"

	RerunNotIndependent RerunOutcome = "not_independent"

	RerunUnscorable RerunOutcome = "unscorable"
)

func AllRerunOutcomes() []RerunOutcome {
	return []RerunOutcome{RerunUnknown, RerunReproduced, RerunContradicted, RerunFailed, RerunNotIndependent, RerunUnscorable}
}

func (o RerunOutcome) Known() bool {
	return o != RerunUnknown && slices.Contains(AllRerunOutcomes(), o)
}

type FactChecks struct {
	RerunSHA256 string
	Outcomes    map[string]RerunOutcome

	Revised int

	every, strict bool
}

func (o RerunOutcome) grades() bool { return o == RerunReproduced }

func (sc ItemScore) ReadsRerun(stated []Fact) bool {
	return rulesFrom(sc.Ruler.Rules, rerunsFrom) && !sc.FactsNotAsked &&
		(len(sc.Facts) > 0 || sc.Outcome == OutcomeGraded && len(stated) > 0)
}

func (sc ItemScore) CheckPosted(stated []Fact) error {
	seen := map[string]bool{}
	for _, id := range sc.FactsNotPosted {
		if seen[id] || !slices.ContainsFunc(stated, func(f Fact) bool { return f.ID == id }) {
			return fmt.Errorf("it names fact %q as not posted, which the key does not state or it names twice", clip(id, 64))
		}
		seen[id] = true
	}
	if sc.FactsNotAsked && (len(stated) == 0 || len(sc.FactsNotPosted) != len(stated)) {
		return fmt.Errorf("it records its run posted none of the key's %d facts, and names %d not posted", len(stated), len(sc.FactsNotPosted))
	}
	return nil
}

func (c FactChecks) Follows(stated []Fact, notPosted []string, facts []FactScore) error {
	var posted []Fact
	for _, f := range stated {
		if !slices.Contains(notPosted, f.ID) {
			posted = append(posted, f)
		}
	}
	if len(posted)+len(notPosted) != len(stated) {
		return fmt.Errorf("it names %d facts its run was not posted, and the key states %d facts of which %d are not among them", len(notPosted), len(stated), len(posted))
	}
	if len(facts) != len(posted) {
		return fmt.Errorf("it scores %d facts and the key states %d its run was posted", len(facts), len(posted))
	}
	for i, f := range facts {
		want := c.Outcomes[posted[i].ID]
		switch {
		case f.ID != posted[i].ID:
			return fmt.Errorf("its fact %d is %q and the key's is %q", i+1, f.ID, posted[i].ID)
		case f.Rerun != want:
			return fmt.Errorf("fact %q carries re-run outcome %q and the key's re-run gives %q", f.ID, f.Rerun, want)
		case f.Graded() != want.grades():
			return fmt.Errorf("fact %q is %s under re-run outcome %q", f.ID, f.Result, want)
		}
	}
	return nil
}

func (c FactChecks) grade(f Fact, stated *StatedFact) (FactScore, error) {
	fs := FactScore{ID: f.ID, Kind: f.Kind}
	if c.every {
		fs.Result = c.scoreFact(f, stated)
		return fs, nil
	}
	switch fs.Rerun = c.Outcomes[f.ID]; fs.Rerun {
	case RerunReproduced:
		fs.Result = c.scoreFact(f, stated)
	case RerunContradicted, RerunFailed, RerunNotIndependent, RerunUnscorable:
		fs.Result = FactResultUnverified
	default:
		return fs, fmt.Errorf("fact %q has no re-run outcome: a fact is graded only when the re-run of its key's command reproduced it", clip(f.ID, 64))
	}
	return fs, nil
}

func (c FactChecks) scoreFact(f Fact, stated *StatedFact) FactResult {
	return scoreFact(f, stated, !c.strict)
}

func checkFactScore(f FactScore, sc ItemScore) error {
	switch {
	case !slices.Contains(AllFactResults(), f.Result):
		return fmt.Errorf("fact %q holds result %q, which the contract does not name", clip(f.ID, 64), clip(string(f.Result), 64))
	case f.Rerun.Known() && f.Graded() == f.Rerun.grades():
		return nil
	case f.Graded() && f.Rerun == RerunUnknown && !sc.ReadsRerun(nil):
		return nil
	}
	return fmt.Errorf("fact %q is %s with re-run outcome %q under rules %q", clip(f.ID, 64), f.Result, clip(string(f.Rerun), 64), clip(sc.Ruler.Rules, 64))
}
