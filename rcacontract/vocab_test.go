package rcacontract

import (
	"reflect"
	"strings"
	"testing"
)

// enumTypes is every enum a document can carry, derived by walking the
// document's types so a new enum is graded without being listed.
func enumTypes(t *testing.T) []reflect.Type {
	t.Helper()
	seen := map[reflect.Type]bool{}
	var out []reflect.Type
	var walk func(reflect.Type)
	walk = func(rt reflect.Type) {
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice || rt.Kind() == reflect.Map {
			rt = rt.Elem()
		}
		if seen[rt] {
			return
		}
		seen[rt] = true
		if _, ok := reflect.Zero(rt).Interface().(vocabularied); ok {
			out = append(out, rt)
			return
		}
		if rt.Kind() == reflect.Struct {
			for _, f := range fieldsOf(rt).list {
				walk(f.typ)
			}
		}
	}
	walk(reflect.TypeFor[Document]())
	walk(reflect.TypeFor[Document07]())
	// Locator07 has no JSON-tagged fields to walk through.
	for _, k := range locatorTypes07 {
		walk(k.typ)
	}
	if len(out) < 20 {
		t.Fatalf("found %d enums; the walk is not reading the document", len(out))
	}
	return out
}

// textEnum is the surface every enum shares.
type textEnum interface {
	String() string
	Describe() string
	MarshalText() ([]byte, error)
}

func TestEveryEnumReadsAndWritesItsWords(t *testing.T) {
	for _, rt := range enumTypes(t) {
		voc := reflect.Zero(rt).Interface().(vocabularied).vocabulary()
		if voc.terms[0].word != "unknown" {
			t.Errorf("%s: zero word %q", rt.Name(), voc.terms[0].word)
			continue
		}
		seen := map[string]bool{}
		for i, term := range voc.terms {
			w := term.word
			v := reflect.New(rt)
			v.Elem().SetUint(uint64(i))
			e := v.Elem().Interface().(textEnum)
			if seen[w] {
				t.Errorf("%s: word %q twice", rt.Name(), w)
			}
			seen[w] = true
			if e.String() != w || e.Describe() == "" || strings.ContainsAny(e.Describe(), "—–") {
				t.Errorf("%s(%d): String %q, Describe %q", rt.Name(), i, e.String(), e.Describe())
			}
			b, err := e.MarshalText()
			switch {
			case i == 0 && !voc.writesUnknown:
				if err == nil {
					t.Errorf("%s: unknown was written as %q; producers never write it", rt.Name(), b)
				}
			case err != nil || string(b) != w:
				t.Errorf("%s(%d): wrote %q, %v; want %q", rt.Name(), i, b, err, w)
			}
			back := reflect.New(rt)
			if err := back.Interface().(interface{ UnmarshalText([]byte) error }).UnmarshalText([]byte(w)); err != nil || back.Elem().Uint() != uint64(i) {
				t.Errorf("%s: %q read back as %d, %v", rt.Name(), w, back.Elem().Uint(), err)
			}
		}
		// An unrecognised word, a case variant included, reads as unknown and
		// never errors.
		for _, w := range []string{"not_a_word_this_version_has", strings.ToUpper(voc.terms[1].word), ""} {
			back := reflect.New(rt)
			back.Elem().SetUint(1)
			if err := back.Interface().(interface{ UnmarshalText([]byte) error }).UnmarshalText([]byte(w)); err != nil || back.Elem().Uint() != 0 {
				t.Errorf("%s: unrecognised %q read as %d, %v; want unknown", rt.Name(), w, back.Elem().Uint(), err)
			}
		}
	}
}

// Unknown is never read as the reassuring answer, whatever word produced it.
func TestUnknownIsNeverTheReassuringAnswer(t *testing.T) {
	for _, w := range []string{"unknown", "Cause", "confirmed_cause", ""} {
		var s ConclusionState
		_ = s.UnmarshalText([]byte(w))
		if s.IsCause() {
			t.Errorf("conclusion %q reads as a cause", w)
		}
	}
	for _, w := range []string{"unknown", "NONE", "nothing_found", ""} {
		var r LookResult
		_ = r.UnmarshalText([]byte(w))
		if r.AssertsAbsence() {
			t.Errorf("look %q reads as nothing found", w)
		}
	}
	for _, w := range []string{"unknown", "consistent", "Consistent_With_Tests", ""} {
		var s Standing
		_ = s.UnmarshalText([]byte(w))
		if s.IsConsistentWithTests() {
			t.Errorf("standing %q reads as consistent with the tests", w)
		}
	}
	if !ConclusionCause.IsCause() || !LookNone.AssertsAbsence() || !StandingConsistentWithTests.IsConsistentWithTests() {
		t.Error("a predicate refuses its own word")
	}
}

// At 0.7.0 as at 0.x, only a predicate's own word reads as the reassuring answer.
func TestUnknownIsNeverTheReassuringAnswer07(t *testing.T) {
	for _, w := range []string{"unknown", "Cause", "candidates", "confirmed_cause", ""} {
		var s ConclusionState07
		_ = s.UnmarshalText([]byte(w))
		if s.IsCause() {
			t.Errorf("conclusion %q reads as a cause", w)
		}
	}
	for _, w := range []string{"unknown", "NO_MATCH", "match", "not_executed", "none", ""} {
		var r QueryResult
		_ = r.UnmarshalText([]byte(w))
		if r.AssertsAbsence() {
			t.Errorf("query result %q reads as nothing found", w)
		}
	}
	for _, w := range []string{"unknown", "Stated", "not_determined", "not_applicable", ""} {
		var s AnswerState07
		_ = s.UnmarshalText([]byte(w))
		if s.IsStated() {
			t.Errorf("answer state %q reads as stated", w)
		}
	}
	var cause ConclusionState07
	var noMatch QueryResult
	var stated AnswerState07
	_ = cause.UnmarshalText([]byte("cause"))
	_ = noMatch.UnmarshalText([]byte("no_match"))
	_ = stated.UnmarshalText([]byte("stated"))
	if !cause.IsCause() || !noMatch.AssertsAbsence() || !stated.IsStated() {
		t.Error("a predicate refuses its own word")
	}
}

// A level reads as its word and meaning; one past the last reads as its
// number and as meeting none.
func TestLevelWordsAndMeanings(t *testing.T) {
	for l, want := range map[Level][2]string{
		LevelNone:         {"none", "meets no conformance level"},
		LevelAnswer:       {"answer", "states a conclusion and its ranked causes"},
		LevelEvidenced:    {"evidenced", "also cites resolvable evidence for its claims and states what it could not read"},
		LevelInvestigated: {"investigated", "also states the tests run between candidate causes and each candidate's standing after them"},
		Level(9):          {"level(9)", "meets no conformance level"},
	} {
		if l.String() != want[0] || l.Describe() != want[1] {
			t.Errorf("level %d reads %q, %q", l, l.String(), l.Describe())
		}
	}
}

// The basis words are coarser than, and never spelled as, the commitment
// words the producer keeps to itself.
func TestBasisWordsAreNotInternalGateWords(t *testing.T) {
	internal := []string{"separated", "not_separated", "no_test_runnable", "sole_untested", "lead_contradicted",
		"not_recorded", "no_fault", "not_asked", "no_conclusion"}
	for _, b := range Roster[Basis]() {
		for _, w := range internal {
			if b.String() == w {
				t.Errorf("basis word %q is an internal gate word", w)
			}
		}
	}
	if n := len(Roster[Basis]()); n != 4 {
		t.Errorf("%d basis words; the published basis has four", n)
	}
}
