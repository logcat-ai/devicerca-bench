// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
)

type CauseGrounding struct {
	Claims   []string `json:"claims"`
	Evidence []string `json:"evidence,omitempty"`
	Uncited  bool     `json:"uncited,omitempty"`
	Linked   bool     `json:"linked,omitempty"`
}

type ClaimGrid struct {
	Listed   []string `json:"listed"`
	Absences []string `json:"absences"`
	Cited    []string `json:"cited"`
}

func (g CauseGrounding) check() error {
	return checkClaimIDs("grounding", slices.Concat(g.Claims, g.Evidence))
}

func (g ClaimGrid) check() error {
	if err := checkClaimIDs("claim grid", g.Listed); err != nil {
		return err
	}
	for _, ids := range [][]string{g.Absences, g.Cited} {
		if i := slices.IndexFunc(ids, func(id string) bool { return !slices.Contains(g.Listed, id) }); i >= 0 {
			return fmt.Errorf("its claim grid names claim %q, which it does not list", clip(ids[i], 64))
		}
	}
	return nil
}

func checkClaimIDs(field string, ids []string) error {
	if len(ids) > MaxGradesPerReport {
		return fmt.Errorf("its %s names %d claims, limit %d", field, len(ids), MaxGradesPerReport)
	}
	for _, id := range ids {
		if blank(id) || len(id) > MaxClaimIDBytes {
			return fmt.Errorf("its %s names a claim id that is empty or too long", field)
		}
	}
	return nil
}

type AbsenceTally struct {
	Read   int `json:"grids_read"`
	Unread int `json:"grids_unread"`
	Claims int `json:"claims"`
	Wrong  int `json:"wrong"`
}

func (t *AbsenceTally) add(grades []ClaimGrade, absences []string) {
	if absences == nil {
		t.Unread++
		return
	}
	t.Read++
	for _, g := range grades {
		if g.Verdict == ClaimVerdictNoAssertion || !slices.Contains(absences, g.ClaimID) {
			continue
		}
		t.Claims++
		if g.Verdict == ClaimVerdictWrong {
			t.Wrong++
		}
	}
}

func (t AbsenceTally) line() string {
	if t.Read == 0 {
		return "absences_wrong=n/a"
	}
	out := "absences_wrong=" + share(t.Wrong, t.Claims)
	if t.Unread > 0 {
		out += fmt.Sprintf(" absence_grids_unread=%d", t.Unread)
	}
	return out
}

type Grounding string

const (
	GroundingUnknown Grounding = ""

	GroundingGrounded Grounding = "grounded"

	GroundingUngrounded Grounding = "ungrounded"

	GroundingUndetermined Grounding = "undetermined"

	GroundingNoCommittedFault Grounding = "no_committed_fault"
)

func AllGroundings() []Grounding {
	return []Grounding{GroundingUnknown, GroundingGrounded, GroundingUngrounded, GroundingUndetermined, GroundingNoCommittedFault}
}

func groundingOf(sc ItemScore, keyMechanism Mechanism, grades map[string]ClaimGrade) Grounding {
	switch {
	case !IsFault(keyMechanism):
		return GroundingNoCommittedFault
	case sc.Commitment == CommitmentUnknown:

		return GroundingUndetermined
	case sc.Commitment != CommitmentCommitted:
		return GroundingNoCommittedFault
	}
	return GroundCause(sc.Grounding, grades)
}

func (g Grounding) String() string {
	if g == GroundingUnknown {
		return "not_derived"
	}
	return string(g)
}

func (g Grounding) Describe() string {
	switch g {
	case GroundingGrounded:
		return "the report's own cited evidence for the cause is borne out by the capture"
	case GroundingUngrounded:
		return "the report cites nothing for the cause, or its cause or evidence claims do not hold"
	case GroundingUndetermined:
		return "whether the report's evidence for the cause holds could not be read"
	case GroundingNoCommittedFault:
		return "the right answer committed to no fault cause, so there is none to ground"
	case GroundingUnknown:
		return "grounding was not derived"
	default:
		return fmt.Sprintf("grounding %q is none the contract names", clip(string(g), 64))
	}
}

func GroundCause(g *CauseGrounding, grades map[string]ClaimGrade) Grounding {
	switch {
	case g == nil:
		return GroundingUndetermined
	case g.Uncited:

		return GroundingUngrounded
	case len(g.Claims) == 0, grades == nil:
		return GroundingUndetermined
	}
	out := GroundingGrounded
	read := func(id string, holds func(ClaimVerdict) bool) {
		switch gr, ok := grades[id]; {
		case ok && holds(gr.Verdict):
		case ok && gr.Verdict != ClaimVerdictCouldNotCheck:
			out = GroundingUngrounded
		case out == GroundingGrounded:
			out = GroundingUndetermined
		}
	}
	for _, id := range g.Claims {
		read(id, func(v ClaimVerdict) bool { return v == ClaimVerdictCorrect })
	}
	for _, id := range g.Evidence {
		read(id, func(v ClaimVerdict) bool { return v == ClaimVerdictCorrect || v == ClaimVerdictNoAssertion })
	}
	if !g.Linked || out == GroundingUngrounded {
		return out
	}
	supports, judged := false, false
	for _, id := range g.Claims {
		if s := grades[id].SupportsCause; s != nil {
			judged = true
			supports = supports || *s && grades[id].Verdict == ClaimVerdictCorrect
		}
	}
	switch {
	case supports:
		return out
	case judged:
		return GroundingUngrounded
	default:
		return GroundingUndetermined
	}
}

type GroundingTally map[Grounding]int
