package rcacontract

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// 0.3.0 states, on a stated answer, how its value is known: printed in a
// passage its evidence addresses, computed from values the files print, or
// neither (unverified). A stated answer must say; no other answer may; and an
// earlier document carries none.
func TestAStatedAnswerStatesItsBasisFrom030(t *testing.T) {
	raw := string(fixture(t, "v030-additions"))
	d, err := DecodeStrict(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("the 0.3.0 fixture: %v", err)
	}
	if d.Answers[0].Basis != AnswerBasisComputed || d.Answers[1].Basis != AnswerBasisUnknown {
		t.Errorf("answers read %+v", d.Answers)
	}
	for name, c := range map[string]struct{ doc, want string }{
		"a stated answer stating none": {strings.Replace(raw, `"basis": "computed", `, "", 1), "a stated answer states its basis"},
		"an answer not stated stating one": {strings.Replace(raw, `{ "ask": "q-time", "state": "not_determined" }`,
			`{ "ask": "q-time", "state": "not_determined", "basis": "unverified" }`, 1), "basis is stated with a stated answer alone"},
		"a 0.2.0 document stating one": {strings.Replace(string(fixture(t, "v020-additions")), `"value": "3", `, `"value": "3", "basis": "printed", `, 1),
			"basis is defined from 0.3.0"},
	} {
		if _, err := DecodeStrict(strings.NewReader(c.doc)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to say %q", name, err, c.want)
		}
	}
	if _, err := DecodeStrict(bytes.NewReader(fixture(t, "v020-additions"))); err != nil {
		t.Errorf("a 0.2.0 document's stated answer, which states no basis: %v", err)
	}
}

// One rule says when an answer is stated: the stated term means it, the
// value's description carries it, and every surface that asks for answers
// renders this same sentence.
func TestOneRuleSaysWhenAnAnswerIsStated(t *testing.T) {
	if !strings.Contains(AnswerStated.Describe(), StatedAnswerRule) {
		t.Errorf("the stated term means %q", AnswerStated.Describe())
	}
	f, _ := reflect.TypeFor[Answer]().FieldByName("Value")
	if !strings.Contains(f.Tag.Get("doc"), StatedAnswerRule) {
		t.Errorf("the value's description is %q", f.Tag.Get("doc"))
	}
	var s struct {
		Defs map[string]struct {
			Properties map[string]struct {
				Description string `json:"description"`
			} `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(Schema(), &s); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.Defs["Answer"].Properties["value"].Description, StatedAnswerRule) {
		t.Error("the schema's answer value does not carry the rule")
	}
}
