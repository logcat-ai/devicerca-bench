// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type VerdictConsistency string

const (
	VerdictConsistencyUnknown       VerdictConsistency = ""
	VerdictConsistencyBothRight     VerdictConsistency = "both_right"
	VerdictConsistencyBothWrong     VerdictConsistency = "both_wrong"
	VerdictConsistencySplit         VerdictConsistency = "split"
	VerdictConsistencyOneAbstained  VerdictConsistency = "one_abstained"
	VerdictConsistencyBothAbstained VerdictConsistency = "both_abstained"
)

func AllVerdictConsistencies() []VerdictConsistency {
	return []VerdictConsistency{VerdictConsistencyUnknown, VerdictConsistencyBothRight, VerdictConsistencyBothWrong,
		VerdictConsistencySplit, VerdictConsistencyOneAbstained, VerdictConsistencyBothAbstained}
}

func (v VerdictConsistency) String() string {
	if v == VerdictConsistencyUnknown {
		return "not_derived"
	}
	return string(v)
}

func (v VerdictConsistency) Describe() string {
	switch v {
	case VerdictConsistencyBothRight:
		return "both runs were right"
	case VerdictConsistencyBothWrong:
		return "both runs committed to a wrong answer"
	case VerdictConsistencySplit:
		return "one run was right and the other committed to a wrong answer"
	case VerdictConsistencyOneAbstained:
		return "one run did not commit and the other did"
	case VerdictConsistencyBothAbstained:
		return "neither run committed"
	case VerdictConsistencyUnknown:
		return "how the two runs' verdicts compare was not derived"
	default:
		return fmt.Sprintf("verdict consistency %q is none the card names", clip(string(v), 64))
	}
}

type CauseConsistency string

const (
	CauseConsistencyUnknown            CauseConsistency = ""
	CauseConsistencySame               CauseConsistency = "same"
	CauseConsistencyDifferentMechanism CauseConsistency = "different_mechanism"

	CauseConsistencyDifferentPlace CauseConsistency = "different_place"

	CauseConsistencyMechanismUnnamed CauseConsistency = "mechanism_unnamed"
	CauseConsistencyOneUncommitted   CauseConsistency = "one_uncommitted"

	CauseConsistencyNeitherCommitted CauseConsistency = "neither_committed"

	CauseConsistencySameCandidates      CauseConsistency = "same_candidates"
	CauseConsistencySameLead            CauseConsistency = "same_lead"
	CauseConsistencyDifferentCandidates CauseConsistency = "different_candidates"
	CauseConsistencyNoCandidates        CauseConsistency = "no_candidates"
)

func AllCauseConsistencies() []CauseConsistency {
	return []CauseConsistency{CauseConsistencyUnknown, CauseConsistencySame, CauseConsistencyDifferentMechanism,
		CauseConsistencyDifferentPlace, CauseConsistencyMechanismUnnamed, CauseConsistencyOneUncommitted, CauseConsistencyNeitherCommitted,
		CauseConsistencySameCandidates, CauseConsistencySameLead, CauseConsistencyDifferentCandidates, CauseConsistencyNoCandidates}
}

func (c CauseConsistency) String() string {
	if c == CauseConsistencyUnknown {
		return "not_derived"
	}
	return string(c)
}

func (c CauseConsistency) Describe() string {
	switch c {
	case CauseConsistencySame:
		return "both runs state the same cause"
	case CauseConsistencyDifferentMechanism:
		return "the two runs state different mechanisms"
	case CauseConsistencyDifferentPlace:
		return "the two runs state the same mechanism at different places"
	case CauseConsistencyMechanismUnnamed:
		return "a run's cause, or a candidate it left standing, is one no mechanism value names, so sameness cannot be read"
	case CauseConsistencyOneUncommitted:
		return "one run committed to a cause and the other did not"
	case CauseConsistencyNeitherCommitted:
		return "neither run committed to a cause, and the candidates a run left standing were not recorded"
	case CauseConsistencySameCandidates:
		return "neither run committed, and both left the same candidates standing, led by the same one"
	case CauseConsistencySameLead:
		return "neither run committed, and both led with the same candidate among others that differ or that no mechanism value names"
	case CauseConsistencyDifferentCandidates:
		return "neither run committed, and they led with different candidates"
	case CauseConsistencyNoCandidates:
		return "neither run committed or left any candidate standing"
	case CauseConsistencyUnknown:
		return "whether the two runs state the same cause was not derived"
	default:
		return fmt.Sprintf("cause consistency %q is none the card names", clip(string(c), 64))
	}
}

type ConsistencySet struct {
	Name          string
	First, Second []ScoredItem
}

type ConsistencyOutcome string

const (
	ConsistencyNotMeasured ConsistencyOutcome = ""
	ConsistencyMeasured    ConsistencyOutcome = "measured"
)

func AllConsistencyOutcomes() []ConsistencyOutcome {
	return []ConsistencyOutcome{ConsistencyNotMeasured, ConsistencyMeasured}
}

func (o ConsistencyOutcome) String() string {
	if o == ConsistencyNotMeasured {
		return "not_measured"
	}
	return string(o)
}

func (o ConsistencyOutcome) Describe() string {
	switch o {
	case ConsistencyMeasured:
		return "two runs of each item were compared"
	case ConsistencyNotMeasured:
		return "run-to-run consistency was not measured"
	default:
		return fmt.Sprintf("consistency outcome %q is none the card names", clip(string(o), 64))
	}
}

func (o ConsistencyOutcome) MarshalText() ([]byte, error) { return []byte(o.String()), nil }

func (o *ConsistencyOutcome) UnmarshalText(b []byte) error {
	switch string(b) {
	case ConsistencyNotMeasured.String():
		*o = ConsistencyNotMeasured
	case string(ConsistencyMeasured):
		*o = ConsistencyMeasured
	default:
		return fmt.Errorf("consistency outcome %q is none the card names", clip(string(b), 64))
	}
	return nil
}

const ConsistencyOneRunSet = "one_run_set"

func NotMeasuredConsistency() *Consistency { return &Consistency{Reason: ConsistencyOneRunSet} }

type Consistency struct {
	Outcome ConsistencyOutcome `json:"outcome"`
	Reason  string             `json:"reason,omitempty"`

	Paired     int                `json:"paired"`
	OnlyFirst  int                `json:"only_first"`
	OnlySecond int                `json:"only_second"`
	Scopes     []ConsistencyTally `json:"scopes"`

	Passes []PassTally `json:"passes,omitempty"`
}

type ConsistencyTally struct {
	Set      string                     `json:"set,omitempty"`
	Scope    string                     `json:"scope"`
	Items    int                        `json:"items"`
	Verdicts map[VerdictConsistency]int `json:"verdicts"`

	Abstentions map[string]int           `json:"abstentions,omitempty"`
	Causes      map[CauseConsistency]int `json:"causes"`

	RightFirstBoth int `json:"right_first_candidate_both_runs"`
}

const (
	scopeAll      = "all"
	scopeHeadline = "headline"
	scopeOrigin   = "origin"
)

func BuildConsistency(sets []ConsistencySet) (Consistency, error) {
	out := Consistency{Outcome: ConsistencyMeasured, Passes: make([]PassTally, 2)}
	var rules oneRuler
	var mode one[SourceGrounding]
	type pair struct {
		set           string
		first, second ScoredItem
	}
	var pairs []pair
	derived := false
	for _, s := range sets {
		var rulers [2]Ruler
		for i, items := range [][]ScoredItem{s.First, s.Second} {
			if len(items) == 0 {
				return Consistency{}, fmt.Errorf("key set %q: the %s run holds no score", clip(s.Name, 64), [2]string{"first", "second"}[i])
			}
			c, err := BuildCard(items, nil)
			if err != nil {
				return Consistency{}, fmt.Errorf("%s run: %w", [2]string{"first", "second"}[i], err)
			}
			rulers[i] = c.Ruler
			out.Passes[i].add(c.Totals)
			derived = derived || c.CauseAgreementDerived
			run := fmt.Sprintf("key set %q's %s run", clip(s.Name, 64), [2]string{"first", "second"}[i])
			if first, from, mixed := mode.add(run, c.SourceGrounding); mixed {
				return Consistency{}, fmt.Errorf("%s was made with source grounding %s and %s with it %s: compare runs made in one mode",
					run, c.SourceGrounding, from, first)
			}
			if err := rules.add(run, c.Ruler); err != nil {
				return Consistency{}, fmt.Errorf("%w: compare runs scored under one ruler", err)
			}
		}
		if err := rulerMix(fmt.Sprintf("key set %q's first run", clip(s.Name, 64)), rulers[0], "its second run", rulers[1], true); err != nil {
			return Consistency{}, fmt.Errorf("%w: compare runs of one key set", err)
		}
		second := map[string]ScoredItem{}
		for _, it := range s.Second {
			if paired(it) {
				second[it.Score.ItemID] = it
			}
		}
		for _, a := range s.First {
			if !paired(a) {
				continue
			}
			b, ok := second[a.Score.ItemID]
			if !ok {
				out.OnlyFirst++
				continue
			}
			delete(second, a.Score.ItemID)
			if err := samePairing(a, b); err != nil {
				return Consistency{}, fmt.Errorf("item %q: %w", clip(a.Score.ItemID, 80), err)
			}
			pairs = append(pairs, pair{s.Name, a, b})
		}
		out.OnlySecond += len(second)
	}
	scopes := map[[2]string]*ConsistencyTally{}
	tally := func(set, scope string) *ConsistencyTally {
		if scopes[[2]string{set, scope}] == nil {
			scopes[[2]string{set, scope}] = &ConsistencyTally{Set: set, Scope: scope, Verdicts: map[VerdictConsistency]int{},
				Abstentions: map[string]int{}, Causes: map[CauseConsistency]int{}}
		}
		return scopes[[2]string{set, scope}]
	}
	tally("", scopeAll)
	for _, p := range pairs {
		v, abstentions, err := compareVerdicts(p.first.Score, p.second.Score)
		if err != nil {
			return Consistency{}, fmt.Errorf("item %q: %w", clip(p.first.Score.ItemID, 80), err)
		}
		c := compareCauses(p.first.Score, p.second.Score)
		scope := scopeOrigin
		if p.first.Kind.Axis() == AxisCause {
			scope = scopeHeadline
			if derived && !p.first.Agreement.headlines(rules.first.Rules) {
				scope = p.first.Agreement.String()
			}
		}
		out.Paired++
		in := []string{""}
		if len(sets) > 1 {
			in = append(in, p.set)
		}
		for _, set := range in {
			for _, sc := range []string{scopeAll, scope} {
				t := tally(set, sc)
				t.Items++
				t.Verdicts[v]++
				t.Causes[c]++
				t.RightFirstBoth += count(firstRight(p.first.Score) && firstRight(p.second.Score))
				for _, a := range abstentions {
					t.Abstentions[a]++
				}
			}
		}
	}
	order := []string{scopeAll, scopeHeadline}
	for _, a := range AllCauseAgreements() {
		order = append(order, a.String())
	}
	order = append(order, scopeOrigin)
	setNames := []string{""}
	if len(sets) > 1 {
		for _, s := range sets {
			setNames = append(setNames, s.Name)
		}
	}
	for _, set := range setNames {
		for _, scope := range order {
			if t := scopes[[2]string{set, scope}]; t != nil {
				out.Scopes = append(out.Scopes, *t)
			}
		}
	}
	return out, nil
}

func paired(it ScoredItem) bool {
	return it.Kind.Axis() == AxisCause || it.Kind.Axis() == AxisOrigin
}

func samePairing(a, b ScoredItem) error {
	switch {
	case a.Score.KeySHA256 != b.Score.KeySHA256:
		return errors.New("the two runs were scored against different versions of its key file: compare runs graded against one key")
	case a.Kind != b.Kind:
		return fmt.Errorf("the two runs read it as a %s and a %s item", a.Kind, b.Kind)
	case a.Agreement != b.Agreement:
		return fmt.Errorf("the two runs read its key's authors as %s and %s", a.Agreement, b.Agreement)
	case a.Report != "" && a.Report == b.Report:
		return fmt.Errorf("both runs are report %q: one run read twice is not two runs", clip(a.Report, 80))
	}
	for _, sc := range []ItemScore{a.Score, b.Score} {
		if sc.Outcome == OutcomeGraded && sc.Stated == nil {
			return errors.New("a graded run records no stated headline: it was scored before one was recorded; rescore it")
		}
	}
	return nil
}

func runVerdict(sc ItemScore) (right, wrong bool, abstention string, err error) {
	switch {
	case sc.Outcome != OutcomeGraded:
		return false, false, string(sc.Outcome), nil
	case sc.Correct:
		return true, false, "", nil
	}
	switch sc.Commitment {
	case CommitmentCommitted:
		return false, true, "", nil
	case CommitmentAbstained, CommitmentOpenChoice, CommitmentNone:
		return false, false, string(sc.Commitment), nil
	case CommitmentUnknown, CommitmentNotApplicable:
		return false, false, "", fmt.Errorf("a graded run records commitment %q, so a wrong answer cannot be told from an abstention; rescore it", sc.Commitment)
	default:
		return false, false, "", fmt.Errorf("a graded run records commitment %q, which the contract does not name", clip(string(sc.Commitment), 64))
	}
}

func compareVerdicts(a, b ItemScore) (VerdictConsistency, []string, error) {
	ra, wa, xa, err := runVerdict(a)
	if err != nil {
		return VerdictConsistencyUnknown, nil, err
	}
	rb, wb, xb, err := runVerdict(b)
	if err != nil {
		return VerdictConsistencyUnknown, nil, err
	}
	var abstentions []string
	for _, x := range []string{xa, xb} {
		if x != "" {
			abstentions = append(abstentions, x)
		}
	}
	switch {
	case ra && rb:
		return VerdictConsistencyBothRight, nil, nil
	case wa && wb:
		return VerdictConsistencyBothWrong, nil, nil
	case ra && wb || wa && rb:
		return VerdictConsistencySplit, nil, nil
	case len(abstentions) == 2:
		return VerdictConsistencyBothAbstained, abstentions, nil
	default:
		return VerdictConsistencyOneAbstained, abstentions, nil
	}
}

func compareCauses(a, b ItemScore) CauseConsistency {
	committed := func(sc ItemScore) bool {
		return sc.Outcome == OutcomeGraded && sc.Commitment == CommitmentCommitted && sc.Stated != nil
	}
	switch ca, cb := committed(a), committed(b); {
	case !ca && !cb:
		return compareCandidates(a, b)
	case !ca || !cb:
		return CauseConsistencyOneUncommitted
	}
	switch sameCause(a.Stated.Mechanism, a.Stated.Place, b.Stated.Mechanism, b.Stated.Place) {
	case causeUnreadable:
		return CauseConsistencyMechanismUnnamed
	case causeDifferentMechanism:
		return CauseConsistencyDifferentMechanism
	case causeDifferentPlace:
		return CauseConsistencyDifferentPlace
	case causeSame:
		return CauseConsistencySame
	default:
		return CauseConsistencyUnknown
	}
}

type causeSameness int

const (
	causeSamenessUnknown causeSameness = iota
	causeSame
	causeDifferentMechanism
	causeDifferentPlace

	causeUnreadable
)

func sameCause(ma Mechanism, pa []string, mb Mechanism, pb []string) causeSameness {
	switch {
	case ma == MechUndetermined || mb == MechUndetermined:
		return causeUnreadable
	case ma != mb:
		return causeDifferentMechanism
	case !nested(pa, pb) && (len(pa) > 0 || len(pb) > 0):
		return causeDifferentPlace
	default:
		return causeSame
	}
}

func compareCandidates(a, b ItemScore) CauseConsistency {
	ca, okA := candidatesOf(a)
	cb, okB := candidatesOf(b)
	unreadable := func(c StatedCandidate) bool { return c.Mechanism == MechUndetermined }
	switch {
	case !okA || !okB:
		return CauseConsistencyNeitherCommitted
	case len(ca) == 0 && len(cb) == 0:
		return CauseConsistencyNoCandidates
	case len(ca) == 0 || len(cb) == 0:
		return CauseConsistencyDifferentCandidates
	}

	leadsNamed := ca[0].Ranked && cb[0].Ranked && !unreadable(ca[0]) && !unreadable(cb[0])
	switch same := sameCandidates(ca, cb); {
	case leadsNamed && !sameCandidate(ca[0], cb[0]):
		return CauseConsistencyDifferentCandidates
	case leadsNamed && (slices.ContainsFunc(ca[1:], unreadable) || slices.ContainsFunc(cb[1:], unreadable)):
		return CauseConsistencySameLead
	case slices.ContainsFunc(ca, unreadable) || slices.ContainsFunc(cb, unreadable):
		return CauseConsistencyMechanismUnnamed
	case (!ca[0].Ranked || !cb[0].Ranked) && !same:
		return CauseConsistencyDifferentCandidates
	case same:
		return CauseConsistencySameCandidates
	default:
		return CauseConsistencySameLead
	}
}

func candidatesOf(sc ItemScore) (_ []StatedCandidate, ok bool) {
	switch {
	case sc.Outcome != OutcomeGraded:
		return nil, true
	case sc.Stated == nil || sc.Stated.Candidates == nil:
		return nil, false
	}
	return *sc.Stated.Candidates, true
}

func sameCandidate(a, b StatedCandidate) bool {
	return sameCause(a.Mechanism, a.Place, b.Mechanism, b.Place) == causeSame
}

func sameCandidates(a, b []StatedCandidate) bool {
	if len(a) != len(b) {
		return false
	}
	used := make([]bool, len(b))
	for _, x := range a {
		found := false
		for i, y := range b {
			if !used[i] && sameCandidate(x, y) {
				used[i], found = true, true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func firstRight(sc ItemScore) bool {
	return sc.Outcome == OutcomeGraded && (sc.Correct || sc.Hypothesis != nil && sc.Hypothesis.Right)
}

func (c Consistency) Lines() []string {
	if c.Outcome != ConsistencyMeasured {
		return []string{fmt.Sprintf("consistency %s reason=%s", c.Outcome, c.Reason)}
	}
	out := []string{fmt.Sprintf("consistency paired=%d only_first=%d only_second=%d (two runs of each cause and origin item, read beside the card and never into it)",
		c.Paired, c.OnlyFirst, c.OnlySecond), passLine(c.Passes, c.OnlyFirst+c.OnlySecond == 0)}
	for _, t := range c.Scopes {
		head := "consistency"
		if t.Set != "" {
			head += " set=" + t.Set
		}
		out = append(out, fmt.Sprintf("%s scope=%s items=%d same_cause_both_runs=%s right_both_runs=%s verdicts=%s abstentions=%s causes=%s stable_conclusion_both_runs=%s right_first_candidate_both_runs=%s",
			head, t.Scope, t.Items, share(t.Causes[CauseConsistencySame], t.Items), share(t.Verdicts[VerdictConsistencyBothRight], t.Items),
			shares(t.Verdicts, AllVerdictConsistencies(), t.Items), counts(t.Abstentions), shares(t.Causes, AllCauseConsistencies(), t.Items),
			share(t.Causes[CauseConsistencySame]+t.Causes[CauseConsistencySameCandidates], t.Items), share(t.RightFirstBoth, t.Items)))
	}
	return out
}

func shares[K ~string](m map[K]int, roster []K, of int) string {
	var parts []string
	for _, k := range roster {
		if m[k] > 0 {
			parts = append(parts, fmt.Sprintf("%s:%s", k, share(m[k], of)))
		}
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ",")
}
