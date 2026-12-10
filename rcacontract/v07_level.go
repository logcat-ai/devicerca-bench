package rcacontract

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Level is the highest conformance level d meets. Level 2 asks every artifact to state its
// coverage in a word this reader knows. Level 3 asks for tests, each outcome's verdict in a word
// this reader knows, and a basis; a candidate's status is derived, so nothing is asked of it. An
// upgraded document also lacks what its 0.x form lacked and the upgrade's own work would hide
// (Document07.carried); encoded and read back, it reads by what the file holds.
func (d Document07) Level() Level { return levelOf(d.misses()) }

// levels07 is Level's words and meanings at 0.7.0, where level 3 asks for no candidate's standing.
// Describe stays 0.x's: refusals already written read it.
var levels07 = vocab{kind: "level", terms: replacingTerm(levels.terms, "investigated",
	term{"investigated", "also states the tests run against the candidate causes and the verdict each gave"})}

// Describe07 is the level in a reader's words at 0.7.0.
func (l Level) Describe07() string { return levels07.describe(uint8(l)) }

// Lacks is what d is missing to meet l, the lower levels' fields first; empty when d meets l.
func (d Document07) Lacks(l Level) []Lack { return lacksOf(d.misses(), l, propertyType07) }

// propertyType07 is the type of the property a path names. A locator's kind sits on no struct of
// the union, so it is the word list the union takes.
func propertyType07(path string) reflect.Type {
	if strings.HasSuffix(path, ".at.kind") {
		return reflect.TypeFor[LocatorKind]()
	}
	return propertyTypeIn(reflect.TypeFor[Document07](), path)
}

func (d Document07) misses() []miss { return d.missesWith(true) }

func (d Document07) missesWith(requireNonCauseTests bool) []miss {
	c := d.Conclusion
	if c == nil {
		c = &Conclusion07{}
	}
	var m missList
	m.lack(LevelAnswer, c.State == ConclusionState07Unknown, "conclusion.state")
	m.lack(LevelAnswer, d.Candidates == nil, "candidates")
	if ids := d.unanswered(); len(ids) > 0 {
		m = append(m, miss{at: LevelAnswer, path: fmt.Sprintf("%s[%d]", answersList, len(d.Answers)), more: len(ids) - 1, note: unansweredNote(IDSubquestion, ids)})
	}
	m.lackEach(LevelAnswer, len(d.Answers), func(i int) bool { return d.Answers[i].State == AnswerState07Unknown }, answersList, "state")
	m.lackEach(LevelAnswer, len(d.Answers), func(i int) bool { return d.Answers[i].State.IsStated() && strings.TrimSpace(d.Answers[i].Value) == "" }, answersList, "value")
	m.lack(LevelEvidenced, d.Evidence == nil, "evidence")
	m.lack(LevelEvidenced, d.Claims == nil, "claims")
	m.lack(LevelEvidenced, d.Absences == nil, "absences")
	m.lack(LevelEvidenced, d.Artifacts == nil, "artifacts")
	m.lackEach(LevelEvidenced, len(d.Artifacts), func(i int) bool {
		return d.Artifacts[i].Coverage == nil || d.Artifacts[i].Coverage.State == CoverageState07Unknown
	}, "artifacts", "coverage")
	m.lack(LevelEvidenced, c.Verification == Verification07Unknown, "conclusion.verification")
	m.lack(LevelEvidenced, c.RestsOn == nil, "conclusion.rests_on")
	m.lackEach(LevelEvidenced, len(d.Evidence), func(i int) bool { return d.Evidence[i].At.Kind() == LocatorUnknown }, "evidence", "at.kind")
	needsCause := c.State == ConclusionState07Cause || c.State == ConclusionState07Candidates
	m.lack(LevelInvestigated, (requireNonCauseTests || needsCause) && d.Tests == nil, "tests")
	m.lackEach(LevelInvestigated, len(d.Tests), func(i int) bool {
		return slices.ContainsFunc(d.Tests[i].Outcomes, func(o Outcome) bool { return o.Verdict == VerdictUnknown })
	}, "tests", "outcomes")
	m.lack(LevelInvestigated, needsCause && c.Basis == Basis07Unknown, "conclusion.basis")
	m = append(m, d.carried...)
	slices.SortStableFunc(m, func(a, b miss) int { return cmp.Compare(a.at, b.at) })
	return m
}

// unanswered is the ids of the question's subquestions no answer names, in order.
func (d Document07) unanswered() []string {
	if d.Question == nil {
		return nil
	}
	answered := map[string]bool{}
	for _, a := range d.Answers {
		answered[a.Subquestion] = true
	}
	var out []string
	for _, q := range d.Question.Subquestions {
		if !answered[q.ID] {
			out = append(out, q.ID)
		}
	}
	return out
}
