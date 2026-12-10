// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcabridge

import (
	"strconv"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

type refKind struct {
	id   rcacontract.IDKind
	step bool
}

var (
	refMember     = refKind{id: rcacontract.IDMember}
	refMemberStep = refKind{id: rcacontract.IDMember, step: true}
	refCandidate  = refKind{id: rcacontract.IDCandidate}
	refTest       = refKind{id: rcacontract.IDTest}
	refFinding    = refKind{id: rcacontract.IDFinding}
	refClaim      = refKind{id: rcacontract.IDClaim}
	refEvidence   = refKind{id: rcacontract.IDEvidence}
	refAsk        = refKind{id: rcacontract.IDAsk}
)

const nameOrLabel = "name or label"

func (k refKind) phrase() string { return k.also(k.id.Phrase()) }

func (k refKind) also(id string) string {
	if k.step {
		return id + ", " + nameOrLabel
	}
	return id
}

type site struct {
	at    string
	field string
	i     int
}

func (s site) String() string {
	out := s.field
	if s.at != "" {
		out = s.at + "." + s.field
	}
	if s.i >= 0 {
		out += "[" + strconv.Itoa(s.i) + "]"
	}
	return out
}

func indexed(list string, i int) string { return list + "[" + strconv.Itoa(i) + "]" }

func eachRef(d *rcacontract.Document, visit func(site, refKind, *string)) {
	one := func(at, field string, k refKind, id *string) { visit(site{at, field, -1}, k, id) }
	list := func(at, field string, k refKind, ids []string) {
		for i := range ids {
			visit(site{at, field, i}, k, &ids[i])
		}
	}
	locus := func(at string, steps []rcacontract.LocusStep) {
		for i := range steps {
			if steps[i].Level.String() == benchscore.MemberLevel {
				visit(site{at, "locus", i}, refMemberStep, &steps[i].Value)
			}
		}
	}
	locator := func(at string, l *rcacontract.Locator) {
		if l == nil {
			return
		}
		one(at, "member", refMember, &l.Member)
		list(at, "inputs", refEvidence, l.Inputs)
	}
	for i := range d.MemberResults {
		x, at := &d.MemberResults[i], indexed("member_hypotheses", i)
		one(at, "member", refMember, &x.Member)
		list(at, "evidence", refEvidence, x.Evidence)
	}
	if c := d.Conclusion; c != nil {
		one("conclusion", "candidate", refCandidate, &c.Candidate)
		list("conclusion", "rests_on", refFinding, c.RestsOn)
		list("conclusion", "claims", refClaim, c.Claims)
		locus("conclusion", c.Locus)
		for i := range c.Chain {
			x, at := &c.Chain[i], indexed("conclusion.chain", i)
			list(at, "evidence", refEvidence, x.Evidence)
			locus(at, x.Locus)
		}
	}
	for i := range d.Candidates {
		x, at := &d.Candidates[i], indexed("candidates", i)
		list(at, "tested_by", refTest, x.TestedBy)
		list(at, "evidence", refEvidence, x.Evidence)
		list(at, "claims", refClaim, x.Claims)
		locus(at, x.Locus)
		if x.RuledOut != nil {
			one(at+".ruled_out", "by", refTest, &x.RuledOut.By)
			list(at+".ruled_out", "evidence", refEvidence, x.RuledOut.Evidence)
		}
	}
	for i := range d.Tests {
		x, at := &d.Tests[i], indexed("tests", i)
		list(at, "between", refCandidate, x.Between)
		list(at, "evidence", refEvidence, x.Evidence)
		locator(at+".look", x.Look)
		for j := range x.Results {
			one(indexed(at+".results", j), "candidate", refCandidate, &x.Results[j].Candidate)
		}
	}
	for i := range d.Findings {
		x, at := &d.Findings[i], indexed("findings", i)
		list(at, "evidence", refEvidence, x.Evidence)
		list(at, "members", refMember, x.Members)
		locus(at, x.Locus)
	}
	for i := range d.Answers {
		x, at := &d.Answers[i], indexed("answers", i)
		one(at, "ask", refAsk, &x.Ask)
		list(at, "evidence", refEvidence, x.Evidence)
	}
	for i := range d.Claims {
		list(indexed("claims", i), "evidence", refEvidence, d.Claims[i].Evidence)
	}
	for i := range d.Evidence {
		locator(indexed("evidence", i)+".at", &d.Evidence[i].At)
	}
	for i := range d.Absences {
		x, at := &d.Absences[i], indexed("absences", i)
		one(at, "claim", refClaim, &x.Claim)
		locator(at+".look", &x.Look)
	}
	for i := range d.Coverage {
		one(indexed("coverage", i), "member", refMember, &d.Coverage[i].Member)
	}
	for i := range d.NextSteps {
		one(indexed("next_steps", i), "member", refMember, &d.NextSteps[i].Member)
	}
	for i := range d.Fixes {
		locator(indexed("fixes", i)+".at", d.Fixes[i].At)
		if t := d.Fixes[i].Target; t != nil {
			locus(indexed("fixes", i)+".target", t.Locus)
		}
	}
	for i := range d.Figures {
		x, at := &d.Figures[i], indexed("figures", i)
		one(at, "member", refMember, &x.Member)
		list(at, "evidence", refEvidence, x.Evidence)
	}
}

type Members struct {
	list                  []rcacontract.Member
	byID, byName, byLabel map[string]int
}

func MembersOf(doc rcacontract.Document) Members {
	m := Members{list: doc.Members, byID: map[string]int{}, byName: map[string]int{}, byLabel: map[string]int{}}
	for i, x := range doc.Members {
		for _, k := range []struct {
			at map[string]int
			v  string
		}{{m.byID, x.ID}, {m.byName, x.Name}, {m.byLabel, x.Label}} {
			if _, seen := k.at[k.v]; k.v != "" && !seen {
				k.at[k.v] = i
			}
		}
	}
	return m
}

func (m Members) Len() int { return len(m.list) }

func (m Members) Of(id string) (rcacontract.Member, bool) { return m.at(id, m.byID) }

func (m Members) Step(value string) (rcacontract.Member, bool) {
	return m.at(value, m.byID, m.byName, m.byLabel)
}

func (m Members) named(value string) bool {
	_, ok := m.at(value, m.byName, m.byLabel)
	return ok
}

func (m Members) at(ref string, by ...map[string]int) (rcacontract.Member, bool) {
	for _, b := range by {
		if i, ok := b[ref]; ok {
			return m.list[i], true
		}
	}
	return rcacontract.Member{}, false
}

func (m Members) Name(id string) string {
	x, ok := m.Of(id)
	if !ok {
		return ""
	}
	return KnownBy(x)
}

func KnownBy(x rcacontract.Member) string {
	if x.Name != "" {
		return x.Name
	}
	return x.Label
}

func CitationKindOf(k rcacontract.LocatorKind) (benchscore.CitationKind, bool) {
	switch k {
	case rcacontract.LocatorLines:
		return benchscore.CitationLineSpan, true
	case rcacontract.LocatorRecord, rcacontract.LocatorRegion:
		return benchscore.CitationRecordIdentity, true
	default:
		return "", false
	}
}

func Quoted(e rcacontract.Evidence) bool {
	return e.QuoteState == rcacontract.QuoteIncluded || e.QuoteState == rcacontract.QuoteTruncated
}
