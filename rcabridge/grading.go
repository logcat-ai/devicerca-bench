// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcabridge

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

const FlagCandidateApart Flag = "candidate_apart"

func creditedCandidate(doc rcacontract.Document) (at int, ok, apart bool) {
	c := doc.Conclusion
	if c == nil {
		return -1, false, false
	}
	named := slices.IndexFunc(doc.Candidates, func(k rcacontract.Candidate) bool { return c.Candidate != "" && k.ID == c.Candidate })
	top, tied := rankOne(doc.Candidates)
	first := len(top) == 1 && !tied
	switch c.State {
	case rcacontract.ConclusionCandidates:
		if !first {
			return -1, false, false
		}
		return top[0], true, named >= 0 && named != top[0]
	case rcacontract.ConclusionCause:
		at := named
		if at < 0 && first {
			at = top[0]
		}
		if at < 0 {
			return -1, false, false
		}

		if k := doc.Candidates[at]; k.Mechanism != c.Mechanism || len(k.Locus) > 0 && !slices.Equal(k.Locus, c.Locus) {
			return -1, false, true
		}
		return at, true, false
	case rcacontract.ConclusionUndetermined:
		if named < 0 || !stands(doc.Candidates[named]) {
			return -1, false, false
		}
		return named, true, false
	default:
		return -1, false, false
	}
}

func captured(doc rcacontract.Document) map[string]bool {
	out := map[string]bool{}
	for _, e := range doc.Evidence {
		if _, capture := CitationKindOf(e.At.Kind); capture {
			out[e.ID] = true
		}
	}
	return out
}

func set(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func causeEvidence(doc rcacontract.Document) []string {
	var out []string
	if at, ok, _ := creditedCandidate(doc); ok {
		out = append(out, doc.Candidates[at].Evidence...)
	}
	if c := doc.Conclusion; c != nil {
		rests := set(c.RestsOn)
		for _, f := range doc.Findings {
			if rests[f.ID] {
				out = append(out, f.Evidence...)
				delete(rests, f.ID)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func causeSupport(doc rcacontract.Document) *benchscore.CauseGrounding {
	c := doc.Conclusion
	if c == nil {
		return nil
	}
	at, credited, _ := creditedCandidate(doc)
	switch {
	case c.State == rcacontract.ConclusionCause:

	case c.State == rcacontract.ConclusionCandidates || c.State == rcacontract.ConclusionUndetermined:
		if !credited {
			return nil
		}
	default:
		return nil
	}
	links := slices.Clone(c.Claims)
	if credited {
		links = append(links, doc.Candidates[at].Claims...)
	}
	linked, capture, rests := set(links), captured(doc), set(causeEvidence(doc))
	g := &benchscore.CauseGrounding{Claims: []string{}, Linked: len(links) > 0}
	cites := map[string]bool{}
	for id := range rests {
		cites[id] = true
	}
	cited := false
	for _, cl := range doc.Claims {
		in := linked[cl.ID]
		if !g.Linked {
			in = slices.ContainsFunc(cl.Evidence, func(id string) bool { return rests[id] })
		}
		if !in {
			continue
		}
		g.Claims = append(g.Claims, cl.ID)
		for _, id := range cl.Evidence {
			cites[id] = true
			cited = cited || capture[id]
		}
	}
	if g.Linked {
		g.Uncited = !cited
	} else {
		g.Uncited = !slices.ContainsFunc(causeEvidence(doc), func(id string) bool { return capture[id] })
	}
	claims := set(g.Claims)
	for _, cl := range doc.Claims {
		if !claims[cl.ID] && slices.ContainsFunc(cl.Evidence, func(id string) bool { return cites[id] }) {
			g.Evidence = append(g.Evidence, cl.ID)
		}
	}
	return g
}

func causeUncited(doc rcacontract.Document) bool {
	g := causeSupport(doc)
	return g != nil && g.Uncited
}

const ConclusionClaimID = "conclusion"

type GradedClaim struct {
	ID, Field, Text string
	Evidence        []string
}

func GradedClaims(doc rcacontract.Document) []GradedClaim {
	var listed []string
	for _, c := range doc.Claims {
		if t := strings.TrimSpace(c.Text); t != "" {
			listed = append(listed, t)
		}
	}
	var out []GradedClaim
	field := func(id, at, text string, evidence []string) {
		if t := strings.TrimSpace(text); t != "" && !slices.ContainsFunc(listed, func(c string) bool { return strings.Contains(t, c) }) {
			out = append(out, GradedClaim{ID: id, Field: at, Text: t, Evidence: evidence})
		}
	}
	if c := doc.Conclusion; c != nil {
		field(ConclusionClaimID, "conclusion.statement", c.Statement, causeEvidence(doc))
	}
	for i, k := range doc.Candidates {
		field(k.ID, indexed("candidates", i)+".claim", k.Claim, k.Evidence)
	}
	for i, f := range doc.Findings {
		field(f.ID, indexed("findings", i)+".claim", f.Claim, f.Evidence)
	}
	for i, c := range doc.Claims {
		out = append(out, GradedClaim{ID: c.ID, Field: indexed("claims", i), Text: c.Text, Evidence: c.Evidence})
	}
	return out
}

func ClaimGrid(doc rcacontract.Document) *benchscore.ClaimGrid {
	g := &benchscore.ClaimGrid{Listed: []string{}, Absences: []string{}, Cited: []string{}}
	capture := captured(doc)
	for _, c := range GradedClaims(doc) {
		g.Listed = append(g.Listed, c.ID)
		if slices.ContainsFunc(c.Evidence, func(id string) bool { return capture[id] }) {
			g.Cited = append(g.Cited, c.ID)
		}
	}
	listed, absent := set(g.Listed), map[string]bool{}
	for _, a := range doc.Absences {
		if a.Claim != "" && listed[a.Claim] && !absent[a.Claim] {
			absent[a.Claim] = true
			g.Absences = append(g.Absences, a.Claim)
		}
	}
	return g
}

func Grounding(doc rcacontract.Document) *benchscore.CauseGrounding {
	if c := doc.Conclusion; c == nil || c.State == rcacontract.ConclusionUndetermined {
		return nil
	}
	return causeSupport(doc)
}

func Text(doc rcacontract.Document) []byte {
	var lines []string
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			lines = append(lines, s)
		}
	}
	if c := doc.Conclusion; c != nil {
		add(c.Statement)
	}
	for _, k := range doc.Candidates {
		add(k.Claim)
	}
	for _, f := range doc.Findings {
		add(f.Claim)
	}
	for _, k := range doc.Claims {
		add(k.Text)
	}
	for _, e := range doc.Evidence {
		add(e.Quote)
		add(e.Description)
	}
	return []byte(strings.Join(lines, "\n"))
}

func KindsCarried(doc rcacontract.Document, asked string) func(benchscore.Mechanism) bool {
	spec := cmp.Or(asked, doc.SpecVersion)
	return func(m benchscore.Mechanism) bool { return rcacontract.CarriesMechanism(spec, string(m)) }
}

func ConclusionText(doc rcacontract.Document) []string {
	c := doc.Conclusion
	if c == nil {
		return nil
	}
	text := map[string]string{}
	for _, k := range doc.Claims {
		text[k.ID] = k.Text
	}
	var lines []string
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			lines = append(lines, s)
		}
	}
	add(c.Statement)
	for _, s := range c.Chain {
		add(s.Claim)
	}
	for _, id := range c.Claims {
		add(text[id])
	}
	rests, noFault := set(c.RestsOn), c.State == rcacontract.ConclusionNoFault
	for _, f := range doc.Findings {
		if noFault || rests[f.ID] {
			add(f.Claim)
		}
	}
	if at, ok, _ := creditedCandidate(doc); ok {
		k := doc.Candidates[at]
		add(k.Claim)
		for _, id := range k.Claims {
			add(text[id])
		}
	}
	return lines
}

func CheckAsks(doc rcacontract.Document, asked []string) error {
	return checkAsks(doc, asked, dialect06)
}

func checkAsks(doc rcacontract.Document, asked []string, d dialect) error {
	var listed []string
	if doc.Question != nil {
		for _, a := range doc.Question.Asks {
			listed = append(listed, a.ID)
		}
	}
	var missing []string
	for _, id := range asked {
		if !slices.Contains(listed, id) {
			missing = append(missing, strconv.Quote(rcacontract.Clip(id)))
		}
	}
	if len(missing) == 0 {
		return nil
	}
	list := d.path("question.asks")
	return fmt.Errorf("%s does not list %s, given to it; list every %s given under %s by its id, and answer each in answers",
		list, strings.Join(missing, ", "), d.ask, list)
}

func ReadAsked(data []byte, asked []string) (rcacontract.Document, error) {
	stated, d := StatedVersion(data), dialect06
	at07 := rcacontract.ReadsAs07(stated)
	if at07 {
		d = dialect07
	}
	doc, err := readAtPath(data, stated, MinLevel, nil)
	if err == nil {
		return doc, checkAsks(doc, asked, d)
	}
	decoded, ok := decodedAsIs(data, at07)
	if !ok {
		return doc, err
	}
	return doc, errors.Join(err, checkAsks(decoded, asked, d))
}

func decodedAsIs(data []byte, at07 bool) (rcacontract.Document, bool) {
	if at07 {
		doc, err := rcacontract.DecodeStrict07(bytes.NewReader(data))
		if verr := (*rcacontract.VersionError07)(nil); errors.As(err, &verr) {
			doc, err = verr.Document, nil
		}
		return Pinned(doc, nil), err == nil
	}
	doc, err := rcacontract.DecodeStrict(bytes.NewReader(data))
	if verr := (*rcacontract.VersionError)(nil); errors.As(err, &verr) {
		doc, err = verr.Document, nil
	}
	return doc, err == nil
}

func AsksNamed(doc rcacontract.Document, to map[string]string) (rcacontract.Document, error) {
	if to == nil {
		return doc, nil
	}
	d, err := copied(doc)
	if err != nil {
		return doc, err
	}
	unposted := func(id string) bool { _, ok := to[id]; return !ok }
	rename := func(id *string) {
		if fact, ok := to[*id]; ok {
			*id = fact
		}
	}
	if d.Question != nil {
		d.Question.Asks = slices.DeleteFunc(d.Question.Asks, func(a rcacontract.Ask) bool { return unposted(a.ID) })
		for i := range d.Question.Asks {
			rename(&d.Question.Asks[i].ID)
		}
	}
	d.Answers = slices.DeleteFunc(d.Answers, func(a rcacontract.Answer) bool { return unposted(a.Ask) })

	eachRef(&d, func(_ site, k refKind, id *string) {
		if k == refAsk {
			rename(id)
		}
	})
	return d, nil
}

func factsOf(doc rcacontract.Document) []benchscore.StatedFact {
	var out []benchscore.StatedFact
	for _, a := range doc.Answers {
		if a.State.IsStated() && strings.TrimSpace(a.Value) != "" {
			out = append(out, benchscore.StatedFact{ID: a.Ask, Value: a.Value})
		}
	}
	return out
}
