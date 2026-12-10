package rcacontract

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Level is the conformance level a document meets. Each level includes the
// one below.
type Level uint8

const (
	// LevelNone meets no level.
	LevelNone Level = iota
	// LevelAnswer: a conclusion with a known state, the ranked candidates
	// stated (an empty list states none), and where the question states asks,
	// an answer to each with a known state, a stated one with its value.
	LevelAnswer
	// LevelEvidenced: also evidence with known locators, claims, absences,
	// coverage, whether the report was verified and what the conclusion
	// rests on.
	LevelEvidenced
	// LevelInvestigated: also the tests, every candidate's standing, and the
	// basis wherever the conclusion is a cause or candidates.
	LevelInvestigated
)

// levels is Level's words and meanings. Level is not on the wire, so it has
// no vocabulary method and no schema definition.
var levels = vocab{kind: "level", terms: []term{
	{"none", "meets no conformance level"},
	{"answer", "states a conclusion and its ranked causes"},
	{"evidenced", "also cites resolvable evidence for its claims and states what it could not read"},
	{"investigated", "also states the tests run between candidate causes and each candidate's standing after them"},
}}

func (l Level) String() string { return levels.word(uint8(l)) }

// Describe is the level in a reader's words.
func (l Level) Describe() string { return levels.describe(uint8(l)) }

// A Lack is a field a document is missing for a level: its path, and for a list's elements the
// first element lacking it, with More counting the rest. Note says what the path alone cannot,
// such as which asks no answer names; "" for none.
type Lack struct {
	Path string
	More int
	Note string
	typ  reflect.Type
}

// Takes is what the field takes, as a refusal tells a producer to write it.
func (l Lack) Takes() string {
	if l.typ == nil {
		return "a value"
	}
	return takes(l.typ)
}

// answersList is the list the answer level's answer lacks are paths into.
const answersList = "answers"

// OfAnswers reports a lack of the answers: an ask listed and not answered, an answer of no
// known state, or a stated one with no value, each of which a reader of the facts reads as not
// stated.
func (l Lack) OfAnswers() bool { return strings.HasPrefix(l.Path, answersList+"[") }

// standingField is the candidate field 0.x asks for and 0.7.0 derives.
const standingField = "standing"

// OfRetiredAsk reports a lack 0.7.0 no longer asks for: a candidate's standing. An upgrade may
// raise a level past this lack and no other.
func (l Lack) OfRetiredAsk() bool { return strings.HasSuffix(l.Path, "."+standingField) }

// Level is the highest level d meets.
func (d Document) Level() Level { return levelOf(d.misses()) }

// Lacks is what d is missing to meet l, the lower levels' fields first; empty when d meets l.
func (d Document) Lacks(l Level) []Lack { return lacksOf(d.misses(), l, propertyType) }

// miss is a field d lacks and the level that asks for it.
type miss struct {
	at   Level
	path string
	more int
	note string
}

// levelOf is the highest level a document missing m meets; m is in level order.
func levelOf(m []miss) Level {
	if len(m) > 0 {
		return m[0].at - 1
	}
	return LevelInvestigated
}

// lacksOf is what m misses to meet l, each typed by typeOf.
func lacksOf(m []miss, l Level, typeOf func(string) reflect.Type) []Lack {
	var out []Lack
	for _, x := range m {
		if x.at <= l {
			out = append(out, Lack{Path: x.path, More: x.more, Note: x.note, typ: typeOf(x.path)})
		}
	}
	return out
}

// missList collects misses in level order.
type missList []miss

func (m *missList) lack(at Level, absent bool, path string) {
	if absent {
		*m = append(*m, miss{at: at, path: path})
	}
}

// lackEach is one miss for a list's elements: the first absent, and how many more are.
func (m *missList) lackEach(at Level, n int, absent func(int) bool, list, field string) {
	first, more := -1, 0
	for i := range n {
		switch {
		case !absent(i):
		case first < 0:
			first = i
		default:
			more++
		}
	}
	if first >= 0 {
		*m = append(*m, miss{at: at, path: fmt.Sprintf("%s[%d].%s", list, first, field), more: more})
	}
}

// misses is each field d lacks for any level, in level order. A missing conclusion lacks each
// field a level asks of one.
func (d Document) misses() []miss {
	c := d.Conclusion
	if c == nil {
		c = &Conclusion{}
	}
	var m missList
	m.lack(LevelAnswer, c.State == ConclusionUnknown, "conclusion.state")
	m.lack(LevelAnswer, d.Candidates == nil, "candidates")
	if ids := d.unanswered(); len(ids) > 0 {
		// The slot the next answer is written in, naming the asks no answer names.
		m = append(m, miss{at: LevelAnswer, path: fmt.Sprintf("%s[%d]", answersList, len(d.Answers)), more: len(ids) - 1, note: unansweredNote(IDAsk, ids)})
	}
	m.lackEach(LevelAnswer, len(d.Answers), func(i int) bool { return d.Answers[i].State == AnswerStateUnknown }, answersList, "state")
	// A value of whitespace alone states nothing, as a reader of the facts reads it.
	m.lackEach(LevelAnswer, len(d.Answers), func(i int) bool { return d.Answers[i].State.IsStated() && strings.TrimSpace(d.Answers[i].Value) == "" }, answersList, "value")
	m.lack(LevelEvidenced, d.Evidence == nil, "evidence")
	m.lack(LevelEvidenced, d.Claims == nil, "claims")
	m.lack(LevelEvidenced, d.Absences == nil, "absences")
	m.lack(LevelEvidenced, d.Coverage == nil, "coverage")
	m.lack(LevelEvidenced, c.Verified == VerificationUnknown, "conclusion.verified")
	m.lack(LevelEvidenced, c.RestsOn == nil, "conclusion.rests_on")
	m.lackEach(LevelEvidenced, len(d.Evidence), func(i int) bool { return d.Evidence[i].At.Kind == LocatorUnknown }, "evidence", "at.kind")
	m.lack(LevelInvestigated, d.Tests == nil, "tests")
	m.lack(LevelInvestigated, (c.State == ConclusionCause || c.State == ConclusionCandidates) && c.Basis == BasisUnknown, "conclusion.basis")
	m.lackEach(LevelInvestigated, len(d.Candidates), func(i int) bool { return d.Candidates[i].Standing == StandingUnknown }, "candidates", standingField)
	return m
}

// unanswered is the ids of the question's asks no answer names, in ask order; a question
// stating no asks asks nothing more.
func (d Document) unanswered() []string {
	if d.Question == nil {
		return nil
	}
	answered := map[string]bool{}
	for _, a := range d.Answers {
		answered[a.Ask] = true
	}
	var out []string
	for _, a := range d.Question.Asks {
		if !answered[a.ID] {
			out = append(out, a.ID)
		}
	}
	return out
}

// maxNotedAsks is how many unanswered ask ids a lack's note names before counting the rest.
const maxNotedAsks = 5

// unansweredNote names the entries of kind k no answer names, each quoted as Clip quotes a value.
func unansweredNote(k IDKind, ids []string) string {
	shown := ids[:min(len(ids), maxNotedAsks)]
	quoted := make([]string, len(shown))
	for i, id := range shown {
		quoted[i] = strconv.Quote(Clip(id))
	}
	note := "no answer names the " + k.row().noun + " " + strings.Join(quoted, ", ")
	if rest := len(ids) - len(shown); rest > 0 {
		note += fmt.Sprintf(" or %d more", rest)
	}
	return note
}

// propertyType is the type of the property a path names ("evidence[0].at.kind"), read through
// the struct tags; nil when it names none.
func propertyType(path string) reflect.Type { return propertyTypeIn(reflect.TypeOf(Document{}), path) }

// propertyTypeIn is propertyType from the root type t.
func propertyTypeIn(t reflect.Type, path string) reflect.Type {
	for seg := range strings.SplitSeq(path, ".") {
		name, indexed := strings.CutSuffix(seg, "]")
		name, _, _ = strings.Cut(name, "[")
		t = deref(t)
		if t.Kind() != reflect.Struct {
			return nil
		}
		fs := fieldsOf(t)
		i, ok := fs.index[name]
		if !ok {
			return nil
		}
		if t = fs.list[i].typ; indexed {
			t = t.Elem()
		}
	}
	return deref(t)
}
