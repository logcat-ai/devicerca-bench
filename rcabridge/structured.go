// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcabridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
	"github.com/logcat-ai/devicerca-bench/textcut"
)

const MinLevel = rcacontract.LevelEvidenced

const maxRefusals = 8

const MaxRefusalBytes = 2048

const moreTail = "and %d more references name no id of the kind their field names"

func Read(data []byte) (rcacontract.Document, error) { return readAt(data, MinLevel, nil) }

const gradedLevel = rcacontract.LevelAnswer

func ReadGraded(data []byte) (rcacontract.Document, error) {
	stated := StatedVersion(data)
	if _, ok := rcacontract.SchemaDigestOf(stated); !ok && stated != "" {
		return rcacontract.Document{}, fmt.Errorf("spec_version states %q, which no published schema is pinned to; write %q", rcacontract.Clip(stated), rcacontract.SpecVersion07)
	}
	return readAtPath(data, stated, gradedLevel, rcacontract.Lack.OfAnswers)
}

func ReadGradedCopy(raw []byte) (rcacontract.Document, error) {
	doc, err := rcacontract.DecodeLenient(bytes.NewReader(raw))
	if err != nil {
		return rcacontract.Document{}, err
	}
	return checked06(doc, gradedLevel, rcacontract.Lack.OfAnswers, MaxRefusalBytes)
}

func readAt(data []byte, level rcacontract.Level, spared func(rcacontract.Lack) bool) (rcacontract.Document, error) {
	return readAtPath(data, StatedVersion(data), level, spared)
}

func readAtPath(data []byte, stated string, level rcacontract.Level, spared func(rcacontract.Lack) bool) (rcacontract.Document, error) {
	if rcacontract.ReadsAs07(stated) {
		return readAt07(data, level, spared)
	}
	doc, err := rcacontract.DecodeStrict(bytes.NewReader(data))
	if verr := (*rcacontract.VersionError)(nil); errors.As(err, &verr) {
		doc = verr.Document
	} else if err != nil {
		return rcacontract.Document{}, err
	}
	if serr := plainlySpelled(data); serr != nil {
		return rcacontract.Document{}, errors.Join(err, serr)
	}
	_, cerr := checked06(doc, level, spared, refusalBudget(err))
	if err := errors.Join(err, cerr); err != nil {
		return rcacontract.Document{}, err
	}

	up, rec := rcacontract.Upgrade(doc)
	return checked07(up, restoreStated(Pinned(up, &rec), doc, rec), level, spareAll, MaxRefusalBytes)
}

func spareAll(rcacontract.Lack) bool { return true }

func refusalBudget(err error) int {
	if err != nil {
		return MaxRefusalBytes - len(err.Error()) - 1
	}
	return MaxRefusalBytes
}

func WrittenAt07(data []byte) bool { return rcacontract.ReadsAs07(StatedVersion(data)) }

func PastAsked(data []byte, asked string) error {
	if rcacontract.ReadsAs07(asked) {
		return nil
	}
	if stated := StatedVersion(data); rcacontract.ReadsAs07(stated) {
		return fmt.Errorf("spec_version states %q, and it was asked under the %s schema", rcacontract.Clip(stated), asked)
	}
	return nil
}

func StatedVersion(data []byte) string {
	v, _ := rcacontract.StatedVersion(data)
	return v
}

func readAt07(data []byte, level rcacontract.Level, spared func(rcacontract.Lack) bool) (rcacontract.Document, error) {
	d, err := rcacontract.DecodeStrict07(bytes.NewReader(data))
	if verr := (*rcacontract.VersionError07)(nil); errors.As(err, &verr) {
		d = verr.Document
	} else if err != nil {
		return rcacontract.Document{}, err
	}
	if serr := plainlySpelled(data); serr != nil {
		return rcacontract.Document{}, errors.Join(err, serr)
	}
	doc, cerr := checked07(d, Pinned(d, nil), level, spared, refusalBudget(err))
	if err := errors.Join(err, cerr); err != nil {
		return rcacontract.Document{}, err
	}
	return doc, nil
}

func checked07(d rcacontract.Document07, pinned rcacontract.Document, level rcacontract.Level, spared func(rcacontract.Lack) bool, budget int) (rcacontract.Document, error) {
	errs := levelLacks(d.Lacks(level), d.Level(), level, spared, dialect07)
	return checked(pinned, errs, outcomeEvidence07(d), dialect07, budget, benchscore.ValidateStructured)
}

func outcomeEvidence07(d rcacontract.Document07) []func() error {
	held := map[string]bool{}
	for _, e := range d.Evidence {
		held[e.ID] = true
	}
	var refs []func() error
	for i, t := range d.Tests {
		for j, o := range t.Outcomes {
			for k, id := range o.Evidence {
				if id != "" && !held[id] {
					refs = append(refs, func() error {
						return fmt.Errorf("tests[%d].outcomes[%d].evidence[%d] names %q, which is no id the document states; this field names %s (see %s)",
							i, j, k, rcacontract.Clip(id), rcacontract.IDEvidence.Phrase(), rcacontract.IDEvidence.List())
					})
				}
			}
		}
	}
	return refs
}

func levelLacks(lacks []rcacontract.Lack, have, level rcacontract.Level, spared func(rcacontract.Lack) bool, d dialect) []error {
	if spared != nil {
		lacks = slices.DeleteFunc(lacks, spared)
	}
	if len(lacks) == 0 {
		return nil
	}
	return []error{fmt.Errorf("the document meets the %s level, not the %s level: %s; it lacks %s",
		have, level, d.describe(level), lacking(lacks))}
}

type escape struct {
	at, n int
	c     byte
}

func unneededEscapes(data []byte, spared string) iter.Seq[escape] {
	return func(yield func(escape) bool) {
		in := false
		for i := 0; i < len(data); i++ {
			switch c := data[i]; {
			case !in:
				in = c == '"'
			case c == '"':
				in = false
			case c != '\\' || i+1 >= len(data):
			case data[i+1] == '/':
				if !yield(escape{i, 2, '/'}) {
					return
				}
				i++
			case data[i+1] == 'u' && i+5 < len(data):
				r, err := strconv.ParseUint(string(data[i+2:i+6]), 16, 16)
				if err == nil && r >= 0x20 && r <= 0x7e && !strings.ContainsRune(spared, rune(r)) && !yield(escape{i, 6, byte(r)}) {
					return
				}
				i += 5
			default:
				i++
			}
		}
	}
}

func encoded(c byte) string {
	if c == '"' || c == '\\' {
		return `\` + string(c)
	}
	return string(c)
}

func plainlySpelled(data []byte) error {
	for e := range unneededEscapes(data, "<>&") {
		return fmt.Errorf("byte %d of the file writes %q as an escape; write it as %s", e.at, string(e.c), encoded(e.c))
	}
	return nil
}

func Respelled(data []byte) []byte {
	var out []byte
	last := 0
	for e := range unneededEscapes(data, "") {
		if out == nil {
			out = make([]byte, 0, len(data))
		}
		out = append(append(out, data[last:e.at]...), encoded(e.c)...)
		last = e.at + e.n
	}
	if out == nil {
		return data
	}
	return append(out, data[last:]...)
}

func Check(doc rcacontract.Document) error {
	_, err := checked06(doc, MinLevel, nil, MaxRefusalBytes)
	return err
}

func checked06(doc rcacontract.Document, level rcacontract.Level, spared func(rcacontract.Lack) bool, budget int) (rcacontract.Document, error) {
	return checked(doc, levelLacks(doc.Lacks(level), doc.Level(), level, spared, dialect06), nil, dialect06, budget, benchscore.ValidateStructured)
}

func lacking(lacks []rcacontract.Lack) string {
	parts := make([]string, len(lacks))
	for i, l := range lacks {
		parts[i] = l.Path + " (write " + l.Takes() + ")"
		if l.More > 0 {
			parts[i] += fmt.Sprintf(", as do %d more of its list", l.More)
		}
		if l.Note != "" {
			parts[i] += ": " + l.Note
		}
	}
	return strings.Join(parts, "; ")
}

func checked(doc rcacontract.Document, errs []error, refs []func() error, d dialect, budget int, validate func(*benchscore.Structured) error) (rcacontract.Document, error) {
	if err := bounds(doc, d); err != nil {
		return doc, stopped(errs, err, budget)
	}
	lists := idLists(&doc)
	known, err := idsOf(lists, d)
	if err != nil {
		return doc, stopped(errs, err, budget)
	}
	size := 0
	for _, e := range errs {
		size += len(e.Error()) + 1
	}
	members := MembersOf(doc)
	mark, more, full, tail := len(errs), 0, false, len(fmt.Sprintf(moreTail, math.MaxInt))
	refuse := func(e func() error) {
		if !full && len(errs)-mark < maxRefusals {
			if e := e(); size+len(e.Error())+1+tail <= budget {
				errs, size = append(errs, e), size+len(e.Error())+1
				return
			}
			full = true
		}
		more++
	}
	for _, e := range refs {
		refuse(e)
	}
	eachRef(&doc, func(at site, k refKind, id *string) {
		if *id == "" || d.pinned(at) {
			return
		}
		if k.step {
			if _, ok := members.Step(*id); ok {
				return
			}
		} else if known[k.id][*id] {
			return
		}
		refuse(func() error {
			named := refKind{id: d.kind(k.id), step: k.step}
			return fmt.Errorf("%s names %q, which is %s; this field names %s (see %s)",
				d.path(at.String()), rcacontract.Clip(*id), statedAs(*id, lists, known, members, d), named.phrase(), named.id.List())
		})
	})
	if more > 0 {
		errs = append(errs, fmt.Errorf(moreTail, more))
	}
	if len(errs) > mark {
		return doc, errors.Join(errs...)
	}
	out, err := Renumbered(doc)
	if err != nil {
		return doc, stopped(errs, err, budget)
	}

	s := StructuredOf(out)
	s.Chain, s.Fixes = nil, nil
	if err := validate(s); err != nil {
		return doc, stopped(errs, fmt.Errorf("the document's causes, claims, %s, tests, stops or figures exceed a bound: %w", d.lookups, err), budget)
	}
	if err := errors.Join(errs...); err != nil {
		return doc, err
	}
	return out, nil
}

func stopped(errs []error, err error, budget int) error {
	for _, e := range errs {
		budget -= len(e.Error()) + 1
	}
	return errors.Join(append(errs, errors.New(textcut.CutAtRune(err.Error(), max(budget, 0))))...)
}

func statedAs(value string, lists []idList, known map[rcacontract.IDKind]map[string]bool, members Members, d dialect) string {
	var as, texts []string
	for _, l := range lists {
		if known[l.kind][value] {
			as = append(as, d.kind(l.kind).Phrase())
		}
		if i := slices.IndexFunc(l.texts, func(t *string) bool { return *t == value }); i >= 0 {
			texts = append(texts, indexed(d.kind(l.kind).List(), i))
		}
	}
	if members.named(value) {
		as = append(as, article(d.member)+"'s "+nameOrLabel)
	}
	if len(texts) > 0 {
		whose := "its id"
		if len(texts) > 1 {
			whose = "their ids"
		}
		as = append(as, "the text of "+strings.Join(texts, " and of ")+", not "+whose)
	}
	if len(as) == 0 {
		return "no id the document states"
	}
	return strings.Join(as, " and ")
}

func bounds(doc rcacontract.Document, d dialect) error {
	looks, stops := len(doc.Absences), 0
	for _, t := range doc.Tests {
		if t.Look != nil {
			looks++
		}
	}
	for _, c := range doc.Coverage {
		stops += len(c.Stops)
	}
	for _, b := range []struct {
		what   string
		n, max int
	}{
		{"candidates", len(doc.Candidates), benchscore.MaxStructuredCandidates},
		{"claims", len(doc.Claims), benchscore.MaxStructuredClaims},
		{"tests", len(doc.Tests), benchscore.MaxStructuredTests},
		{d.looks, looks, benchscore.MaxStructuredLookups},
		{d.stops, stops, benchscore.MaxStructuredStops},
		{"figures", len(doc.Figures), benchscore.MaxStructuredItems},
	} {
		if b.n > b.max {
			return fmt.Errorf("the document states %d %s, at most %d", b.n, b.what, b.max)
		}
	}
	for i, m := range doc.Members {
		if len(m.Name) > benchscore.MaxLocusCoordinateBytes || len(m.Label) > benchscore.MaxLocusCoordinateBytes {
			return fmt.Errorf("%s states a name or label over %d bytes", d.path(indexed("members", i)), benchscore.MaxLocusCoordinateBytes)
		}
	}
	for i, c := range doc.Candidates {
		if err := benchscore.CheckRank(indexed("candidates", i), c.Rank, c.Tied); err != nil {
			return err
		}
		if len(c.Locus) > benchscore.MaxStructuredPlace {
			return fmt.Errorf("candidates[%d] locus has %d levels, at most %d", i, len(c.Locus), benchscore.MaxStructuredPlace)
		}
		for j, s := range c.Locus {
			if !benchscore.Stated(s.Value) || len(s.Value) > benchscore.MaxLocusCoordinateBytes {
				return fmt.Errorf("candidates[%d].locus[%d] states a value of at most %d bytes", i, j, benchscore.MaxLocusCoordinateBytes)
			}
		}
	}
	for i, c := range doc.Claims {
		if !benchscore.Stated(c.Text) {
			return fmt.Errorf("claims[%d] states no text", i)
		}
	}
	for i, t := range doc.Tests {
		if err := benchscore.CheckTestShapeIn(d.test, indexed("tests", i), t.Between, len(t.Results), func(j int) string { return t.Results[j].Candidate }); err != nil {
			return err
		}
		if err := lookBounds(d.path(indexed("tests", i)+".look"), t.Look, ""); err != nil {
			return err
		}
	}
	for i, a := range doc.Absences {
		if err := lookBounds(indexed("absences", i), &a.Look, a.Term); err != nil {
			return err
		}
	}
	for i, c := range doc.Coverage {
		for j, s := range c.Stops {
			if !benchscore.Stated(s) {
				return fmt.Errorf("%s states no text", d.stop(doc, c, i, j))
			}
		}
	}
	for i, f := range doc.Figures {
		if !benchscore.Stated(f.Value) && !benchscore.Stated(f.Qualifier) {
			return fmt.Errorf("figures[%d] states no value", i)
		}
	}
	for i, e := range doc.Evidence {
		if _, cites := CitationKindOf(e.At.Kind); cites && (!benchscore.Stated(e.At.Ref) || len(e.At.Ref) > benchscore.MaxCitationRefBytes) {
			return fmt.Errorf("evidence[%d].at states a ref of at most %d bytes", i, benchscore.MaxCitationRefBytes)
		}
	}
	if 1+len(doc.Candidates)+len(doc.Findings)+len(doc.Claims) > benchscore.MaxGradesPerReport {
		if n := len(GradedClaims(doc)); n > benchscore.MaxGradesPerReport {
			return fmt.Errorf("the document states %d claims to grade, at most %d", n, benchscore.MaxGradesPerReport)
		}
	}
	return answerBounds(doc.Answers, d.ask)
}

func answerBounds(answers []rcacontract.Answer, ask string) error {
	if len(answers) > benchscore.MaxFacts {
		return fmt.Errorf("the document states %d answers, at most %d", len(answers), benchscore.MaxFacts)
	}
	seen := map[string]bool{}
	for i, a := range answers {
		switch {
		case len(a.Ask) > benchscore.MaxFactIDBytes:
			return fmt.Errorf("answers[%d] names %s id over %d bytes", i, article(ask), benchscore.MaxFactIDBytes)
		case seen[a.Ask]:
			return fmt.Errorf("answers[%d] answers %s %q a second time; answer each %s once", i, ask, rcacontract.Clip(a.Ask), ask)
		case len(a.Value) > benchscore.MaxStatedFactBytes:
			return fmt.Errorf("answers[%d] states a value of %d bytes, at most %d", i, len(a.Value), benchscore.MaxStatedFactBytes)
		}
		seen[a.Ask] = true
	}
	return nil
}

func lookBounds(at string, l *rcacontract.Locator, term string) error {
	if l == nil {
		return nil
	}
	window := 0
	if l.Window != nil {
		window = len(l.Window.Start) + 1 + len(l.Window.End)
	}
	if len(term) > benchscore.MaxStructuredTextBytes || window > benchscore.MaxStructuredTextBytes {
		return fmt.Errorf("%s states a term or window over %d bytes", at, benchscore.MaxStructuredTextBytes)
	}
	return nil
}

type idList struct {
	kind  rcacontract.IDKind
	ids   []*string
	texts []*string
}

func idLists(d *rcacontract.Document) []idList {
	in := func(n int, at func(i int) *string) []*string {
		out := make([]*string, n)
		for i := range out {
			out[i] = at(i)
		}
		return out
	}
	var asks []rcacontract.Ask
	if d.Question != nil {
		asks = d.Question.Asks
	}
	var chain []rcacontract.ChainStep
	if d.Conclusion != nil {
		chain = d.Conclusion.Chain
	}
	return []idList{
		{rcacontract.IDMember, in(len(d.Members), func(i int) *string { return &d.Members[i].ID }), nil},
		{rcacontract.IDCandidate, in(len(d.Candidates), func(i int) *string { return &d.Candidates[i].ID }),
			in(len(d.Candidates), func(i int) *string { return &d.Candidates[i].Claim })},
		{rcacontract.IDTest, in(len(d.Tests), func(i int) *string { return &d.Tests[i].ID }), nil},
		{rcacontract.IDFinding, in(len(d.Findings), func(i int) *string { return &d.Findings[i].ID }),
			in(len(d.Findings), func(i int) *string { return &d.Findings[i].Claim })},
		{rcacontract.IDClaim, in(len(d.Claims), func(i int) *string { return &d.Claims[i].ID }),
			in(len(d.Claims), func(i int) *string { return &d.Claims[i].Text })},
		{rcacontract.IDEvidence, in(len(d.Evidence), func(i int) *string { return &d.Evidence[i].ID }), nil},
		{rcacontract.IDAbsence, in(len(d.Absences), func(i int) *string { return &d.Absences[i].ID }), nil},
		{rcacontract.IDAsk, in(len(asks), func(i int) *string { return &asks[i].ID }),
			in(len(asks), func(i int) *string { return &asks[i].Text })},
		{rcacontract.IDStep, in(len(chain), func(i int) *string { return &chain[i].ID }), nil},
	}
}

func idsOf(lists []idList, d dialect) (map[rcacontract.IDKind]map[string]bool, error) {
	out := map[rcacontract.IDKind]map[string]bool{}
	for _, l := range lists {
		set, err := benchscore.IDSet(d.kind(l.kind).List(), l.ids, func(id *string) string { return *id })
		if err != nil {
			return nil, err
		}
		out[l.kind] = set
	}
	return out, nil
}

func Renumbered(doc rcacontract.Document) (rcacontract.Document, error) {
	d, err := copied(doc)
	if err != nil {
		return doc, err
	}
	lists := idLists(&d)
	names := map[rcacontract.IDKind]rename{}
	for _, l := range lists {
		names[l.kind] = renames(l.ids, l.kind.Prefix())
	}
	members := MembersOf(d)
	eachRef(&d, func(_ site, k refKind, id *string) {
		if !k.step {
			*id = names[k.id].one(*id)
			return
		}
		if m, ok := members.Step(*id); ok && m.ID != "" {
			*id = names[rcacontract.IDMember].one(m.ID)
		}
	})
	for _, l := range lists {
		for _, id := range l.ids {
			*id = names[l.kind].one(*id)
		}
	}
	return d, nil
}

func copied(doc rcacontract.Document) (rcacontract.Document, error) {
	raw, err := json.Marshal(doc)
	if err != nil {
		return doc, fmt.Errorf("copying the document: %w", err)
	}
	var d rcacontract.Document
	if err := json.Unmarshal(raw, &d); err != nil {
		return doc, fmt.Errorf("copying the document: %w", err)
	}
	return d, nil
}

type rename map[string]string

func renames(ids []*string, prefix string) rename {
	out := rename{}
	if prefix == "" {
		return out
	}
	for _, id := range ids {
		if s := *id; s != "" {
			if _, seen := out[s]; !seen {
				out[s] = prefix + strconv.Itoa(len(out)+1)
			}
		}
	}
	return out
}

func (r rename) one(id string) string {
	if to, ok := r[id]; ok {
		return to
	}
	return id
}

const FlagStructuredNotCarried Flag = "structured_not_carried"

const FlagBesideNotCarried Flag = "beside_not_carried"

func ProjectStructured(doc rcacontract.Document, sh benchscore.Shape) Projection {
	return projectStructured(doc, sh, benchscore.MaxCauses-1)
}

func ProjectFor(doc rcacontract.Document, k benchscore.Key) Projection {
	return projectStructured(doc, k.Shape(), len(k.Further))
}

func projectStructured(doc rcacontract.Document, sh benchscore.Shape, further int) Projection {
	p := project(doc, sh, further)
	if p.Outcome != OutcomeProjected && p.Outcome != OutcomeNotStated {
		return p
	}
	s := StructuredOf(doc)
	if benchscore.ValidateBeside(s) != nil {
		s.Chain, s.Fixes, s.BesideNotCarried = nil, nil, true
		p.Flags = append(p.Flags, FlagBesideNotCarried)
	}
	if benchscore.ValidateStructured(s) == nil {
		p.Answer.Structured = atSurface(s, sh)
	} else {
		p.Flags = append(p.Flags, FlagStructuredNotCarried)
	}
	return p
}

func StructuredOf(doc rcacontract.Document) *benchscore.Structured {
	members := MembersOf(doc)
	s := &benchscore.Structured{}
	if c := doc.Conclusion; c != nil {
		s.Basis = word(c.Basis.String(), benchscore.AllBases())
	}
	cites := map[string]benchscore.Cite{}
	for _, e := range doc.Evidence {
		kind, ok := CitationKindOf(e.At.Kind)
		if !ok {
			continue
		}
		ct := benchscore.Cite{Kind: kind, Ref: e.At.Ref, Member: members.Name(e.At.Member)}
		if Quoted(e) {
			ct.Quote = textcut.CutAtRune(e.Quote, benchscore.MaxCitationClaimBytes)
		}
		cites[e.ID] = ct
	}
	for _, c := range doc.Claims {
		sc := benchscore.StructuredClaim{ID: c.ID, Text: text(c.Text), Cites: []benchscore.Cite{}}
		for _, id := range c.Evidence {
			if ct, ok := cites[id]; ok && len(sc.Cites) < benchscore.MaxCitesPerClaim {
				sc.Cites = append(sc.Cites, ct)
			}
		}
		s.Claims = append(s.Claims, sc)
	}
	citing := claimsCiting(doc.Claims)
	for _, c := range doc.Candidates {
		wc := benchscore.Candidate{ID: c.ID, Standing: word(c.Standing.String(), benchscore.AllStandings()),
			Place: placeOf(c.Locus, members), SupportedBy: supporting(c.Evidence, doc.Claims, citing)}
		if stands(c) {
			wc.Rank, wc.Tied = c.Rank, c.Tied
		}
		if m := benchscore.Mechanism(c.Mechanism.String()); benchscore.IsFault(m) {
			wc.Mechanism = m
		}
		s.Candidates = append(s.Candidates, wc)
	}
	look := func(id string, l rcacontract.Locator, term, claim string) benchscore.Lookup {
		lk := benchscore.Lookup{ID: id, Member: members.Name(l.Member), Term: term, Scope: word(l.Scope.String(), benchscore.AllLookScopes()),
			Outcome: word(l.Result.String(), benchscore.AllLookOutcomes()), Bounded: l.Bounded, Claim: claim}
		if l.Window != nil {
			lk.Window = l.Window.Start + "-" + l.Window.End
		}
		return lk
	}
	for _, a := range doc.Absences {
		s.Lookups = append(s.Lookups, look(a.ID, a.Look, a.Term, a.Claim))
	}
	for _, t := range doc.Tests {
		wt := benchscore.StructuredTest{ID: t.ID, Between: slices.Clone(t.Between)}
		for _, r := range t.Results {
			if res := word(r.Result.String(), benchscore.AllTestedOutcomes()); res != benchscore.TestedUnknown {
				wt.Results = append(wt.Results, benchscore.TestResult{Candidate: r.Candidate, Result: res})
			}
		}
		if t.Look != nil {
			wt.Lookup = t.ID + "-look"
			s.Lookups = append(s.Lookups, look(wt.Lookup, *t.Look, "", ""))
		}
		s.Tests = append(s.Tests, wt)
	}
	for _, c := range doc.Coverage {
		for _, stop := range c.Stops {
			s.Stops = append(s.Stops, benchscore.EvidenceStop{Text: text(stop), Member: members.Name(c.Member)})
		}
	}
	for _, f := range doc.Figures {
		value := f.Value
		if f.Qualifier != "" {
			value += " " + f.Qualifier
		}
		s.Observations = append(s.Observations, benchscore.Observation{Label: text(f.Label), Value: text(value), Member: members.Name(f.Member)})
	}
	if c := doc.Conclusion; c != nil {
		chain := slices.Clone(c.Chain)
		slices.SortStableFunc(chain, func(a, b rcacontract.ChainStep) int { return a.Order - b.Order })
		for _, st := range chain {
			ws := benchscore.StructuredStep{Role: word(st.Role.String(), benchscore.AllChainRoles()), Place: placeOf(st.Locus, members)}
			if m := benchscore.Mechanism(st.Mechanism.String()); benchscore.IsFault(m) {
				ws.Mechanism = m
			}
			s.Chain = append(s.Chain, ws)
		}
	}
	for _, f := range doc.Fixes {
		wf := benchscore.StructuredFix{}
		if t := f.Target; t != nil {
			wf.Target = &benchscore.StructuredFixTarget{Kind: word(t.Kind.String(), benchscore.AllChangeKinds()), Place: placeOf(t.Locus, members),
				Before: text(t.Before), After: text(t.After)}
			if wf.Target.Kind == benchscore.ChangeKindUnknown {
				wf.Target = nil
			}
		}
		for _, u := range f.Upstream {
			if k := word(u.Kind.String(), benchscore.AllUpstreamKinds()); k != benchscore.UpstreamKindUnknown {
				wf.Upstream = append(wf.Upstream, benchscore.UpstreamChange{Kind: k, Ref: textcut.CutAtRune(u.Ref, benchscore.MaxCitationRefBytes),
					Codebase: textcut.CutAtRune(u.Codebase, benchscore.MaxCitationRefBytes)})
			}
		}
		if wf.Target != nil || len(wf.Upstream) > 0 {
			s.Fixes = append(s.Fixes, wf)
		}
	}
	return s
}

func atSurface(s *benchscore.Structured, sh benchscore.Shape) *benchscore.Structured {
	at := func(p []benchscore.PlaceLevel) (read, report []benchscore.PlaceLevel) {
		read, _ = benchscore.AtSurfaceLevels(sh, p)
		if !slices.Equal(read, p) {
			report = p
		}
		return read, report
	}
	for i := range s.Candidates {
		s.Candidates[i].Place, s.Candidates[i].ReportPlace = at(s.Candidates[i].Place)
	}
	for i := range s.Chain {
		s.Chain[i].Place, s.Chain[i].ReportPlace = at(s.Chain[i].Place)
	}
	for _, f := range s.Fixes {
		if f.Target != nil {
			f.Target.Place, f.Target.ReportPlace = at(f.Target.Place)
		}
	}
	return s
}

func claimsCiting(claims []rcacontract.Claim) map[string][]int {
	out := map[string][]int{}
	for i, c := range claims {
		for _, id := range c.Evidence {
			if at := out[id]; len(at) == 0 || at[len(at)-1] != i {
				out[id] = append(at, i)
			}
		}
	}
	return out
}

func supporting(evidence []string, claims []rcacontract.Claim, citing map[string][]int) []string {
	var at []int
	seen := map[string]bool{}
	for _, id := range evidence {
		if !seen[id] {
			seen[id] = true
			at = append(at, citing[id]...)
		}
	}
	slices.Sort(at)
	var out []string
	for _, i := range slices.Compact(at) {
		out = append(out, claims[i].ID)
	}
	return out
}

func text(s string) string { return textcut.CutAtRune(s, benchscore.MaxStructuredTextBytes) }

func word[T ~string](w string, roster []T) T {
	if slices.Contains(roster, T(w)) {
		return T(w)
	}
	var zero T
	return zero
}
