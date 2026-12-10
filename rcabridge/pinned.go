// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcabridge

import (
	"maps"
	"slices"

	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

var renamed07 = map[string]map[string]string{
	"quote_state":      {"verbatim": "included", "omitted": "not_held"},
	"basis":            {"test_decided": "decided_by_test", "competing_hypotheses": "rivals_remain"},
	"verification":     {"unchecked": "not_checked"},
	"locus_level":      {"artifact": "member"},
	"locus_provenance": {"matched": "printed", "asserted": "stated"},
	"answer_basis":     {"matched": "printed"},
	"query_result":     {"match": "found", "no_match": "none", "not_executed": "could_not_look"},
	"query_scope":      {"whole_artifact": "whole_member"},
	"member_state":     {"complete": "answered", "partial": "answered_in_part", "unavailable": "could_not_ask"},
	"candidate_result": {"consistent": "supported", "falsified": "eliminated", "inconclusive": "untested"},
}

func as07[T any, P interface {
	*T
	UnmarshalText([]byte) error
}](kind string, w interface{ String() string }) T {
	word := w.String()
	if to, ok := renamed07[kind][word]; ok {
		word = to
	}
	var out T
	_ = P(&out).UnmarshalText([]byte(word))
	return out
}

func each[A, B any](in []A, f func(A) B) []B {
	if in == nil {
		return nil
	}
	out := make([]B, len(in))
	for i, a := range in {
		out[i] = f(a)
	}
	return out
}

type pinner struct{ rec *rcacontract.UpgradeRecord }

func (p pinner) ext(e rcacontract.Extensions) rcacontract.Extensions {
	if p.rec == nil || e == nil {
		return e
	}
	if _, kept := e[rcacontract.UpgradeExtensionKey]; !kept {
		return e
	}
	out := maps.Clone(e)
	delete(out, rcacontract.UpgradeExtensionKey)
	if len(out) == 0 {
		return nil
	}
	return out
}

func (p pinner) original(e rcacontract.Extensions) (rcacontract.Locator, bool) {
	l, ok := p.rec.OriginalLocator(e)
	if ok {
		l.Extensions = p.ext(e)
	}
	return l, ok
}

func Pinned(d rcacontract.Document07, rec *rcacontract.UpgradeRecord) rcacontract.Document {
	p := pinner{rec: rec}
	version := d.SpecVersion
	if rec != nil {
		version = rec.From
	}
	out := rcacontract.Document{
		Schema:          d.Schema,
		SpecVersion:     version,
		Producer:        rcacontract.Producer{Name: d.Producer.Name, Version: d.Producer.Version, Extensions: p.ext(d.Producer.Extensions)},
		Disclosure:      d.Disclosure,
		Framing:         d.Framing,
		ComparisonShape: d.ComparisonShape,
		Conclusion:      p.conclusion(d),
		Findings:        each(d.Findings, p.finding),
		Answers:         each(d.Answers, p.answer),
		Claims:          each(d.Claims, func(c rcacontract.Claim) rcacontract.Claim { c.Extensions = p.ext(c.Extensions); return c }),
		Evidence:        each(d.Evidence, p.evidence),
		Absences:        each(d.Absences, p.absence),
		NextSteps:       each(d.NextSteps, p.nextStep),
		Fixes:           each(d.Fixes, p.fix),
		Figures:         each(d.Figures, p.figure),
		Tests:           each(d.Tests, p.test),
		Extensions:      p.ext(d.Extensions),
	}
	if q := d.Question; q != nil {
		out.Question = &rcacontract.Question{Text: q.Text, AsksCause: q.SubquestionsCause, Extensions: p.ext(q.Extensions),
			Asks: each(q.Subquestions, func(s rcacontract.Subquestion) rcacontract.Ask {
				return rcacontract.Ask{ID: s.ID, Text: s.Text, Kind: rcacontract.AnswerKind(s.Kind)}
			})}
	}
	for _, a := range d.Artifacts {
		out.Members = append(out.Members, rcacontract.Member{ID: a.ID, Label: a.Label, Name: a.Name, Digest: a.Digest,
			State: as07[rcacontract.MemberState]("member_state", a.Response), Extensions: p.ext(a.Extensions)})
		if c := a.Coverage; c != nil {
			out.Coverage = append(out.Coverage, rcacontract.Coverage{Member: a.ID, State: as07[rcacontract.CoverageState]("coverage_state", c.State),
				Stops: c.Unexamined, Extensions: p.ext(c.Extensions)})
		}
	}
	out.MemberResults = each(d.ArtifactHypotheses, func(h rcacontract.ArtifactHypothesis) rcacontract.MemberHypothesis {
		return rcacontract.MemberHypothesis{Hypothesis: h.Hypothesis, Member: h.Artifact,
			Result: as07[rcacontract.MemberHypothesisResult]("member_hypothesis_result", h.Result), Evidence: h.Evidence, Extensions: p.ext(h.Extensions)}
	})
	testedBy := testedByOf(d.Tests, func(t rcacontract.Test07) (string, []string) { return t.ID, t.Evaluates })
	statuses, falsified := d.DerivedStatuses()
	out.Candidates = each(d.Candidates, func(c rcacontract.Candidate07) rcacontract.Candidate {
		k := rcacontract.Candidate{ID: c.ID, Claim: c.Hypothesis, Rank: c.Rank, Tied: c.Tied, Standing: statuses[c.ID].Standing(),
			Mechanism: c.Mechanism, Locus: p.locus(c.Locus), Evidence: c.Evidence, Claims: c.Claims, Extensions: p.ext(c.Extensions),
			TestedBy: slices.Clone(testedBy[c.ID])}
		if f, ok := falsified[c.ID]; ok {
			k.RuledOut = &rcacontract.RuledOut{By: f.Test, Reason: f.Reason, Evidence: f.Evidence}
		}
		return k
	})
	if d.Artifacts != nil && len(d.Artifacts) == 0 {
		out.Coverage = []rcacontract.Coverage{}
	}
	return out
}

func restoreStated(out, stated rcacontract.Document, rec rcacontract.UpgradeRecord) rcacontract.Document {
	standings := make(map[string]rcacontract.Candidate, len(stated.Candidates))
	for _, c := range stated.Candidates {
		standings[c.ID] = c
	}
	rewritten := rec.TestsRewritten()
	var testedBy map[string][]string
	if rewritten {
		out.Tests = slices.Clone(stated.Tests)
		testedBy = testedByOf(out.Tests, func(t rcacontract.Test) (string, []string) { return t.ID, t.Evaluates() })
	}
	for i := range out.Candidates {
		k := &out.Candidates[i]
		if s, ok := standings[k.ID]; ok {
			k.Standing, k.RuledOut = s.Standing, s.RuledOut
		}
		if rewritten {
			k.TestedBy = slices.Clone(testedBy[k.ID])
		}
	}
	if out.Coverage == nil && len(out.Members) > 0 && stated.Coverage != nil && len(stated.Coverage) == 0 {
		out.Coverage = []rcacontract.Coverage{}
	}
	return out
}

func testedByOf[T any](tests []T, of func(T) (string, []string)) map[string][]string {
	out := map[string][]string{}
	for _, t := range tests {
		id, candidates := of(t)
		seen := map[string]bool{}
		for _, c := range candidates {
			if !seen[c] {
				seen[c] = true
				out[c] = append(out[c], id)
			}
		}
	}
	return out
}

func (p pinner) locus(in []rcacontract.LocusStep07) []rcacontract.LocusStep {
	return each(in, func(s rcacontract.LocusStep07) rcacontract.LocusStep {
		return rcacontract.LocusStep{Level: as07[rcacontract.LocusLevel]("locus_level", s.Level), Value: s.Value,
			Provenance: as07[rcacontract.LocusProvenance]("locus_provenance", s.Provenance)}
	})
}

func (p pinner) conclusion(d rcacontract.Document07) *rcacontract.Conclusion {
	c := d.Conclusion
	if c == nil {
		return p.rec.KeptConclusion(d.Extensions)
	}
	return &rcacontract.Conclusion{State: as07[rcacontract.ConclusionState]("conclusion_state", c.State),
		Basis: as07[rcacontract.Basis]("basis", c.Basis), Statement: c.Statement, Mechanism: c.Mechanism,
		Locus: p.locus(c.Locus), ReportedAt: p.locus(c.ReportedAt), Onset: c.Onset, Confidence: c.Confidence,
		Verified: as07[rcacontract.Verification]("verification", c.Verification), Candidate: c.Candidate,
		RestsOn: c.RestsOn, Claims: c.Claims, Extensions: p.ext(c.Extensions),
		Chain: each(c.Chain, func(s rcacontract.ChainStep07) rcacontract.ChainStep {
			return rcacontract.ChainStep{ID: s.ID, Order: s.Order, Role: s.Role, Claim: s.Claim, Mechanism: s.Mechanism,
				Locus: p.locus(s.Locus), Evidence: s.Evidence, Extensions: p.ext(s.Extensions)}
		})}
}

func (p pinner) test(t rcacontract.Test07) rcacontract.Test {
	out := rcacontract.Test{ID: t.ID, Observation: t.Observation, Between: t.Evaluates, Evidence: t.Evidence, Extensions: p.ext(t.Extensions),
		Results: each(t.Outcomes, func(o rcacontract.Outcome) rcacontract.TestResult {
			return rcacontract.TestResult{Candidate: o.Candidate, Result: as07[rcacontract.CandidateResult]("candidate_result", o.Verdict), Value: o.Value}
		})}
	if t.Query != nil {
		l := p.query(*t.Query, rcacontract.QueryResultUnknown)
		out.Look = &l
	}
	return out
}

func (p pinner) query(q rcacontract.QueryLocator, result rcacontract.QueryResult) rcacontract.Locator {
	if l, ok := p.original(q.Extensions); ok {
		return l
	}
	return rcacontract.Locator{Kind: rcacontract.LocatorQuery, Member: q.Artifact, Ref: q.Ref, Description: q.Expression,
		Scope: as07[rcacontract.QueryScope]("query_scope", q.Scope), Window: q.Window, Bounded: q.Bounded, Count: q.MatchCount,
		Result: as07[rcacontract.LookResult]("query_result", result), Extensions: p.ext(q.Extensions)}
}

func (p pinner) absence(a rcacontract.Absence07) rcacontract.Absence {
	return rcacontract.Absence{ID: a.ID, Term: a.Term, Claim: a.Claim, Look: p.query(a.Query, a.Result), Extensions: p.ext(a.Extensions)}
}

func (p pinner) locator(l rcacontract.Locator07) rcacontract.Locator {
	if l.Query != nil {
		return p.query(*l.Query, rcacontract.QueryResultUnknown)
	}
	ext := l.Extensions()
	if o, ok := p.original(ext); ok {
		return o
	}
	ext = p.ext(ext)
	switch {
	case l.Lines != nil:
		x := l.Lines
		return rcacontract.Locator{Kind: rcacontract.LocatorLines, Member: x.Artifact, Ref: x.Ref, Path: x.Path, Start: x.Start, End: x.End, Time: x.Time, TimeEnd: x.TimeEnd, Extensions: ext}
	case l.Record != nil:
		x := l.Record
		return rcacontract.Locator{Kind: rcacontract.LocatorRecord, Member: x.Artifact, Ref: x.Ref, Record: x.Record, Numbering: x.Numbering, Table: x.Table, Topic: x.Topic, Key: x.Key, Extensions: ext}
	case l.Region != nil:
		x := l.Region
		return rcacontract.Locator{Kind: rcacontract.LocatorRegion, Member: x.Artifact, Ref: x.Ref, Space: x.Space, Address: x.Address, Length: x.Length, Offset: x.Offset, Path: x.Path, Extensions: ext}
	case l.Source != nil:
		x := l.Source
		return rcacontract.Locator{Kind: rcacontract.LocatorSource, Member: x.Artifact, Ref: x.Ref, Codebase: x.Codebase, Revision: x.Revision, Path: x.Path, Start: x.Start, End: x.End, Function: x.Function, Extensions: ext}
	case l.Web != nil:
		x := l.Web
		return rcacontract.Locator{Kind: rcacontract.LocatorWeb, Member: x.Artifact, Ref: x.Ref, URL: x.URL, Title: x.Title, Extensions: ext}
	case l.Computed != nil:
		x := l.Computed
		return rcacontract.Locator{Kind: rcacontract.LocatorComputed, Member: x.Artifact, Ref: x.Ref, Purpose: x.Purpose, Inputs: x.Inputs, InputsUncited: x.InputsUncited, Extensions: ext}
	case l.Derived != nil:
		x := l.Derived
		return rcacontract.Locator{Kind: rcacontract.LocatorDerived, Member: x.Artifact, Ref: x.Ref, Name: x.Name, Extensions: ext}
	}
	return rcacontract.Locator{}
}

func (p pinner) evidence(e rcacontract.Evidence07) rcacontract.Evidence {
	return rcacontract.Evidence{ID: e.ID, At: p.locator(e.At), Description: e.Description, Quote: e.Quote,
		QuoteState: as07[rcacontract.QuoteState]("quote_state", e.QuoteState), Extensions: p.ext(e.Extensions)}
}

func (p pinner) finding(f rcacontract.Finding07) rcacontract.Finding {
	return rcacontract.Finding{ID: f.ID, Claim: f.Claim, Severity: f.Severity, Confidence: f.Confidence, Members: f.Artifacts,
		Mechanism: f.Mechanism, Locus: p.locus(f.Locus), Evidence: f.Evidence, Extensions: p.ext(f.Extensions)}
}

func (p pinner) answer(a rcacontract.Answer07) rcacontract.Answer {
	return rcacontract.Answer{Ask: a.Subquestion, State: as07[rcacontract.AnswerState]("answer_state", a.State), Value: a.Value,
		Basis: as07[rcacontract.AnswerBasis]("answer_basis", a.Basis), Evidence: a.Evidence, Extensions: p.ext(a.Extensions)}
}

func (p pinner) nextStep(n rcacontract.NextStep07) rcacontract.NextStep {
	return rcacontract.NextStep{Text: n.Text, Member: n.Artifact, Extensions: p.ext(n.Extensions)}
}

func (p pinner) figure(f rcacontract.Figure07) rcacontract.Figure {
	return rcacontract.Figure{Label: f.Label, Value: f.Value, Qualifier: f.Qualifier, Member: f.Artifact, Confidence: f.Confidence,
		Evidence: f.Evidence, Extensions: p.ext(f.Extensions)}
}

func (p pinner) fix(f rcacontract.Fix07) rcacontract.Fix {
	out := rcacontract.Fix{Kind: f.Kind, Change: f.Change, Verdict: f.Verdict, Upstream: f.Upstream, Extensions: p.ext(f.Extensions)}
	if f.At != nil {
		at := p.locator(*f.At)
		out.At = &at
	}
	if t := f.Target; t != nil {
		out.Target = &rcacontract.FixTarget{Kind: t.Kind, Locus: p.locus(t.Locus), Before: t.Before, After: t.After}
	}
	return out
}
