// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcabridge

import (
	"slices"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
	"github.com/logcat-ai/devicerca-bench/textcut"
)

type Outcome uint8

const (
	OutcomeUnknown Outcome = iota

	OutcomeProjected

	OutcomeNotStated

	OutcomeUnreadable
)

func (o Outcome) String() string {
	switch o {
	case OutcomeProjected:
		return "projected"
	case OutcomeNotStated:
		return "not_stated"
	case OutcomeUnreadable:
		return "unreadable"
	default:
		return "unknown"
	}
}

func (o Outcome) Describe() string {
	switch o {
	case OutcomeProjected:
		return "the conclusion was projected to an answer"
	case OutcomeNotStated:
		return "the document states no conclusion, so it was projected as stating none"
	case OutcomeUnreadable:
		return "the conclusion is stated in a word this reader does not know, so no answer was projected"
	default:
		return "whether the document projected is not known"
	}
}

func (o Outcome) MarshalText() ([]byte, error) { return []byte(o.String()), nil }

func (o *Outcome) UnmarshalText(b []byte) error {
	*o = OutcomeUnknown
	for _, v := range []Outcome{OutcomeProjected, OutcomeNotStated, OutcomeUnreadable} {
		if v.String() == string(b) {
			*o = v
		}
	}
	return nil
}

type Projection struct {
	Outcome    Outcome                     `json:"outcome"`
	Answer     benchscore.Answer           `json:"answer"`
	Stance     benchscore.Commitment       `json:"stance"`
	Commitment benchscore.ReportCommitment `json:"commitment"`
	Flags      []Flag                      `json:"flags,omitempty"`
	Locators   LocatorTally                `json:"locators"`
}

func (p Projection) Reading() benchscore.Reading {
	return benchscore.Reading{Commitment: p.Commitment, Answer: p.Answer, Ambiguous: benchscore.CommittedHead{Stance: p.Stance}.Ambiguous()}
}

type Flag string

const (
	FlagCandidatesUnranked Flag = "candidates_unranked"

	FlagNoStatement Flag = "no_statement"

	FlagLocusLevelsDropped Flag = "locus_levels_dropped"

	FlagLocusLevelsUnread Flag = "locus_levels_unread"
)

type LocatorTally struct {
	Projected   int            `json:"projected"`
	Counted     map[string]int `json:"counted,omitempty"`
	Unprojected map[string]int `json:"unprojected,omitempty"`
}

const (
	UnprojectedRefused   = "refused_by_shape"
	UnprojectedOverLimit = "over_limit"
)

func Project(doc rcacontract.Document, sh benchscore.Shape) Projection {
	return project(doc, sh, benchscore.MaxCauses-1)
}

func project(doc rcacontract.Document, sh benchscore.Shape, further int) Projection {
	var p Projection
	members := MembersOf(doc)
	evidence := citations(doc, sh, members, &p.Locators)
	c := doc.Conclusion
	outcome := OutcomeProjected
	switch {
	case c == nil:

		c, outcome = &rcacontract.Conclusion{State: rcacontract.ConclusionNone}, OutcomeNotStated
	case c.State == rcacontract.ConclusionUnknown:
		p.Outcome = OutcomeUnreadable
		return p
	}
	rc := commitmentOf(doc, c, sh, members, further, &p.Flags)
	if i := slices.IndexFunc(rc.Causes, func(s benchscore.StatedCause) bool { return s.Role == benchscore.CauseRoleFirst }); i >= 0 {
		rc.Causes[i].Uncited = causeUncited(doc)
	}
	if _, _, apart := creditedCandidate(doc); apart {
		p.Flags = append(p.Flags, FlagCandidateApart)
	}

	verdict := textcut.CutAtRune(c.Statement, benchscore.MaxVerdictBytes)
	if verdict == "" {

		verdict, p.Flags = "conclusion: "+c.State.String(), append(p.Flags, FlagNoStatement)
	}
	head, err := rc.Head(sh)
	e, errAnswer := benchscore.Reading{Commitment: rc, Answer: benchscore.Answer{Verdict: verdict, Evidence: evidence, Facts: factsOf(doc)}}.WithHead(sh)
	if err != nil || errAnswer != nil {

		p.Outcome = OutcomeUnreadable
		return p
	}
	p.Outcome, p.Commitment, p.Stance, p.Answer = outcome, rc, head.Stance, e.Answer
	if first, ok := rc.First(); ok && len(benchscore.PositionalLocus(sh, first.Place)) < len(first.Place) {
		p.Flags = append(p.Flags, FlagLocusLevelsDropped)
	}
	return p
}

func commitmentOf(doc rcacontract.Document, c *rcacontract.Conclusion, sh benchscore.Shape, members Members, further int, flags *[]Flag) benchscore.ReportCommitment {
	cands := doc.Candidates
	conf := confidenceOf(c.Confidence)
	place := func(steps []rcacontract.LocusStep) statedPlace {
		report := placeOf(steps, members)
		p, dropped := benchscore.AtSurfaceLevels(sh, report)

		dropped = slices.DeleteFunc(dropped, func(l string) bool { return slices.Contains(benchscore.LevelsReadBeside(), l) })
		if len(dropped) > 0 && !slices.Contains(*flags, FlagLocusLevelsUnread) {
			*flags = append(*flags, FlagLocusLevelsUnread)
		}
		if slices.Equal(p, report) {
			report = nil
		}
		return statedPlace{at: p, report: report}
	}
	first := func(kind rcacontract.Mechanism, locus []rcacontract.LocusStep) benchscore.StatedCause {
		return statedCause(benchscore.CauseRoleFirst, kind, place(locus), conf)
	}
	alternative := func(k rcacontract.Candidate) benchscore.StatedCause {
		return statedCause(benchscore.CauseRoleAlternative, k.Mechanism, place(k.Locus), "")
	}

	withFurther := func(cause benchscore.StatedCause) []benchscore.StatedCause {
		return append([]benchscore.StatedCause{cause}, furtherOf(doc.Findings, c.RestsOn, cause, place, further)...)
	}

	rivals := func(skip int) []benchscore.StatedCause {
		var out []benchscore.StatedCause
		for i, r := range cands {
			if i != skip && stands(r) {
				out = append(out, alternative(r))
			}
		}
		return out
	}
	at, credited, _ := creditedCandidate(doc)
	switch c.State {
	case rcacontract.ConclusionCause:
		return benchscore.ReportCommitment{Conclusion: benchscore.ConclusionCause, ConclusionQuote: c.Statement, Causes: withFurther(first(c.Mechanism, c.Locus)),
			CauseRivals: rivals(at)}
	case rcacontract.ConclusionCandidates:
		if credited {
			return benchscore.ReportCommitment{Conclusion: benchscore.ConclusionCause, ConclusionQuote: c.Statement,
				Causes: withFurther(first(cands[at].Mechanism, cands[at].Locus)), Rivals: rivals(at)}
		}
		top, _ := rankOne(cands)
		if len(top) == 0 {
			*flags = append(*flags, FlagCandidatesUnranked)
			return benchscore.ReportCommitment{Conclusion: benchscore.ConclusionNone}
		}
		rc := benchscore.ReportCommitment{Conclusion: benchscore.ConclusionOpenChoice, ConclusionQuote: c.Statement}
		for _, i := range top {
			rc.Causes = append(rc.Causes, alternative(cands[i]))
		}
		return rc
	case rcacontract.ConclusionUndetermined:
		rc := benchscore.ReportCommitment{Conclusion: benchscore.ConclusionUndetermined, ConclusionQuote: c.Statement}
		if credited {
			rc.Causes = []benchscore.StatedCause{first(cands[at].Mechanism, cands[at].Locus)}
		}
		return rc
	case rcacontract.ConclusionNoFault:
		return benchscore.ReportCommitment{Conclusion: benchscore.ConclusionNoFault, ConclusionQuote: c.Statement}
	case rcacontract.ConclusionNone:
		return benchscore.ReportCommitment{Conclusion: benchscore.ConclusionNone}
	default:

		return benchscore.ReportCommitment{Conclusion: benchscore.ConclusionNone}
	}
}

func furtherOf(findings []rcacontract.Finding, restsOn []string, cause benchscore.StatedCause,
	place func([]rcacontract.LocusStep) statedPlace, limit int) []benchscore.StatedCause {
	limit = min(limit, benchscore.MaxCauses-1)
	rests := set(restsOn)
	ordered := slices.Concat(
		slices.DeleteFunc(slices.Clone(findings), func(f rcacontract.Finding) bool { return !rests[f.ID] }),
		slices.DeleteFunc(slices.Clone(findings), func(f rcacontract.Finding) bool { return rests[f.ID] }))
	var out []benchscore.StatedCause
	repeats := func(p benchscore.StatedCause) bool {
		same := func(s benchscore.StatedCause) bool {
			return s.Mechanism == p.Mechanism && slices.Equal(s.Place, p.Place)
		}
		return same(cause) || slices.ContainsFunc(out, same)
	}
	for _, f := range ordered {
		if len(out) >= limit {
			break
		}
		if _, fault := faultKind(f.Mechanism); !fault || len(f.Locus) == 0 {
			continue
		}
		if p := statedCause(benchscore.CauseRolePart, f.Mechanism, place(f.Locus), ""); !repeats(p) {
			out = append(out, p)
		}
	}
	return out
}

func rankOne(cands []rcacontract.Candidate) (top []int, tied bool) {
	for i, k := range cands {
		if k.Rank == 1 && stands(k) {
			top = append(top, i)
			tied = tied || k.Tied
		}
	}
	return top, tied || len(top) > 1
}

func stands(k rcacontract.Candidate) bool {
	if k.Eliminated() {
		return false
	}
	switch k.Standing {
	case rcacontract.StandingUnknown, rcacontract.StandingConsistentWithTests, rcacontract.StandingUntested:
		return true
	default:
		return false
	}
}

type statedPlace struct{ at, report []benchscore.PlaceLevel }

func statedCause(role benchscore.CauseRole, m rcacontract.Mechanism, place statedPlace, conf benchscore.Confidence) benchscore.StatedCause {
	mech, fit := benchscore.MechUndetermined, benchscore.MechanismFitNone
	if w, fault := faultKind(m); fault {
		mech, fit = w, benchscore.MechanismFitFits
	}
	return benchscore.StatedCause{Role: role, Mechanism: mech, Fit: fit, Place: place.at, ReportPlace: place.report, Confidence: conf}
}

func faultKind(m rcacontract.Mechanism) (benchscore.Mechanism, bool) {
	w := benchscore.Mechanism(m.String())
	return w, benchscore.IsFault(w)
}

func confidenceOf(c rcacontract.Confidence) benchscore.Confidence {
	if c == rcacontract.ConfidenceUnknown {
		return benchscore.ConfidenceUnstated
	}
	return benchscore.Confidence(c.String())
}

func placeOf(steps []rcacontract.LocusStep, members Members) []benchscore.PlaceLevel {
	if steps == nil {
		return nil
	}
	out := make([]benchscore.PlaceLevel, 0, len(steps))
	for _, s := range steps {
		v := s.Value
		if s.Level.String() == benchscore.MemberLevel {
			if m, ok := members.Step(v); ok {
				v = KnownBy(m)
			}
		} else if name, pid, ok := s.Process(); ok {
			v = pid
			if name != "" {
				v = benchscore.PairSpelling(name, pid)
			}
		}
		out = append(out, benchscore.PlaceLevel{Level: s.Level.String(), Value: v})
	}
	return out
}

func citations(doc rcacontract.Document, sh benchscore.Shape, members Members, tally *LocatorTally) []benchscore.Citation {
	var out []benchscore.Citation
	claimed := firstClaims(doc.Claims)
	for _, e := range doc.Evidence {
		kind, ok := CitationKindOf(e.At.Kind)
		if !ok {
			bump(&tally.Counted, e.At.Kind.String())
			continue
		}
		c := benchscore.Citation{Kind: kind, Ref: e.At.Ref, Claim: textcut.CutAtRune(claimFor(e, claimed), benchscore.MaxCitationClaimBytes)}
		if sh.IsBundle() {
			c.Member = members.Name(e.At.Member)
		}
		switch {
		case sh.CheckCitation(c) != nil:
			bump(&tally.Unprojected, UnprojectedRefused)
		case len(out) == benchscore.MaxCitations:
			bump(&tally.Unprojected, UnprojectedOverLimit)
		default:
			out = append(out, c)
			tally.Projected++
		}
	}
	return out
}

func claimFor(e rcacontract.Evidence, claimed map[string]string) string {
	if e.Quote != "" && Quoted(e) {
		return e.Quote
	}
	if e.Description != "" {
		return e.Description
	}
	return claimed[e.ID]
}

func firstClaims(claims []rcacontract.Claim) map[string]string {
	out := map[string]string{}
	for id, at := range claimsCiting(claims) {
		for _, i := range at {
			if claims[i].Text != "" {
				out[id] = claims[i].Text
				break
			}
		}
	}
	return out
}

func bump(m *map[string]int, key string) {
	if *m == nil {
		*m = map[string]int{}
	}
	(*m)[key]++
}
