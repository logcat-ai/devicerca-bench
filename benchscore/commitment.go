// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
	"strings"
)

type Commitment string

const (
	CommitmentUnknown   Commitment = ""
	CommitmentCommitted Commitment = "committed"

	CommitmentAbstained Commitment = "abstained"

	CommitmentOpenChoice Commitment = "open_choice"

	CommitmentNotApplicable Commitment = "not_applicable"

	CommitmentNone Commitment = "none"
)

func AllCommitments() []Commitment {
	return []Commitment{CommitmentUnknown, CommitmentCommitted, CommitmentAbstained, CommitmentOpenChoice, CommitmentNotApplicable, CommitmentNone}
}

type Accept string

const (
	AcceptUnknown Accept = ""

	AcceptAbstention Accept = "abstention"

	AcceptOpenChoice Accept = "open_choice"
)

func AllAccepts() []Accept { return []Accept{AcceptUnknown, AcceptAbstention, AcceptOpenChoice} }

const MaxAccepts = 2

var AcceptsRule = fmt.Sprintf("Only when `mechanism` is `%s` or `%s`: the non-committal answers it also credits, from `%s`. "+
	"`%s` (an explicit \"cannot be determined\") is for a `%s` key only; none names the key's own answer; and %s",
	MechNoFault, MechUndetermined, knownAccepts(), AcceptAbstention, MechNoFault, keyDefectsRule())

func knownAccepts() string {
	var out []string
	for _, a := range AllAccepts()[1:] {
		out = append(out, string(a))
	}
	return strings.Join(out, "`, `")
}

func positional(sh Shape) func(StatedCause) []string {
	return func(s StatedCause) []string { return PositionalLocus(sh, s.Place) }
}

func (e Reading) gradedBy(kind ItemKind, rc ReportCommitment, locate func(StatedCause) []string, dedupe bool) (Answer, Commitment, error) {
	switch {
	case kind.Axis() == AxisFacts:
		return e.Answer, CommitmentNotApplicable, nil
	case rc.Conclusion == ConclusionUnknown:
		a := e.Answer
		a.conclusionText, a.kindsCarried = e.conclusionText, e.kindsCarried
		return a, commitmentOf(kind, e.Answer, e.Ambiguous), nil
	}
	h, err := rc.head(locate, dedupe)
	if err != nil {
		return Answer{}, CommitmentUnknown, err
	}
	a := e.Answer
	a.Mechanism, a.Locus, a.Further, a.Confidence, a.config, a.verdicts = h.Mechanism, h.Locus, h.Further, h.Confidence, h.config, e.configVerdicts
	a.path = h.path
	a.conclusionText, a.kindsCarried = e.conclusionText, e.kindsCarried
	return a, h.Stance, nil
}

func (e Reading) headlineBy(kind ItemKind, rc ReportCommitment, locate func(StatedCause) []string, dedupe bool) (Answer, Commitment, *Answer, error) {
	a, c, err := e.gradedBy(kind, rc, locate, dedupe)
	if err != nil || c != CommitmentCommitted || !kind.GradesMechanism() || rc.Conclusion != ConclusionUndetermined {
		return a, c, nil, err
	}
	var hyp *Answer
	if h := a; IsFault(h.Mechanism) {
		hyp = &h
	}
	a, c, err = e.gradedBy(kind, ReportCommitment{Conclusion: ConclusionUndetermined}, locate, dedupe)
	return a, c, hyp, err
}

func commitmentOf(kind ItemKind, a Answer, ambiguous bool) Commitment {
	switch {
	case kind.Axis() == AxisFacts:
		return CommitmentNotApplicable
	case ambiguous:
		return CommitmentOpenChoice
	case a.Mechanism == MechUndetermined && (kind.GradesMechanism() || len(a.Locus) == 0):
		return CommitmentAbstained
	default:
		return CommitmentCommitted
	}
}

func (c Commitment) hedged() bool { return c == CommitmentAbstained || c == CommitmentOpenChoice }

func accepted(k Key, c Commitment) bool {
	switch c {
	case CommitmentAbstained:
		return slices.Contains(k.Accepts, AcceptAbstention)
	case CommitmentOpenChoice:
		return slices.Contains(k.Accepts, AcceptOpenChoice)
	default:
		return false
	}
}

func (k Key) validateAccepts() error {
	if len(k.Accepts) == 0 {
		return nil
	}
	if !k.Kind.GradesMechanism() || IsFault(k.Mechanism) {
		return fmt.Errorf("accepts belongs to a %s or %s key that grades its mechanism", MechNoFault, MechUndetermined)
	}
	if len(k.Accepts) > MaxAccepts {
		return fmt.Errorf("key accepts %d answers, limit %d", len(k.Accepts), MaxAccepts)
	}
	for i, a := range k.Accepts {
		if err := oneOf(fmt.Sprintf("accepts[%d]", i), a, AllAccepts(), ""); err != nil {
			return err
		}
		if slices.Index(k.Accepts, a) != i {
			return fmt.Errorf("accepts[%d] repeats %q", i, a)
		}
		if a == AcceptAbstention && k.Mechanism == MechUndetermined {
			return fmt.Errorf("accepts[%d]: an abstention is an undetermined key's own answer", i)
		}
	}
	return nil
}
