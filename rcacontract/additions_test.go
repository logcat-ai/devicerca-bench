package rcacontract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The 0.2.0 additions (asks and answers, a finding's mechanism, the claims a cause rests on,
// the chain, a fix's target and its upstream changes) decode strictly, survive a re-encode,
// and leave a document that answers every ask at the answer level.
func TestTheAdditionsDecodeStrictAndAnswerEveryAsk(t *testing.T) {
	raw := fixture(t, "v020-additions")
	d, err := DecodeStrict(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, raw, out) {
		t.Errorf("the additions do not survive a decode and re-encode:\n%s", out)
	}
	if d.Level() < LevelAnswer || len(d.Lacks(LevelAnswer)) > 0 {
		t.Errorf("meets %s lacking %+v", d.Level(), d.Lacks(LevelAnswer))
	}
	c := d.Conclusion
	if len(c.Chain) != 2 || !c.Chain[1].Role.IsRoot() || c.Chain[0].Role != ChainSymptom || c.Chain[1].Order != 2 {
		t.Errorf("chain read as %+v", c.Chain)
	}
	if !slices.Equal(c.Claims, []string{"K1"}) || !slices.Equal(d.Candidates[0].Claims, []string{"K1"}) || d.Findings[0].Mechanism != mechanismOf(t, "unclassified") {
		t.Errorf("claims %v / %v, finding mechanism %s", c.Claims, d.Candidates[0].Claims, d.Findings[0].Mechanism)
	}
	f := d.Fixes[0]
	if f.Target == nil || f.Target.Kind != ChangeConfigValue || f.Target.Before == "" || len(f.Upstream) != 3 || f.Upstream[0].Kind != UpstreamCommit {
		t.Errorf("fix read as %+v", f)
	}
	if !d.Answers[0].State.IsStated() || d.Answers[1].State != AnswerNotDetermined || d.Question.Asks[0].Kind != AnswerKindCount || d.Question.Asks[2].Kind != AnswerKindUnknown {
		t.Errorf("answers %+v, asks %+v", d.Answers, d.Question.Asks)
	}
}

// mechanismOf is the mechanism a word names, failing the test on a word it does not know.
func mechanismOf(t *testing.T, w string) Mechanism {
	t.Helper()
	var m Mechanism
	_ = m.UnmarshalText([]byte(w))
	if m == 0 {
		t.Fatalf("no mechanism %q", w)
	}
	return m
}

// An ask with no answer, an answer of unknown state and a stated answer with no value each
// keep a document from the answer level, naming the field to write; a question that asks
// nothing more asks for no answers.
func TestAnUnansweredAskIsLackedAtTheAnswerLevel(t *testing.T) {
	base := func(t *testing.T) Document {
		d, err := DecodeStrict(bytes.NewReader(fixture(t, "v020-additions")))
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	lacks := func(d Document) []string {
		var out []string
		for _, l := range d.Lacks(LevelAnswer) {
			s := fmt.Sprintf("%s +%d: %s", l.Path, l.More, l.Takes())
			if l.Note != "" {
				s += " | " + l.Note
			}
			out = append(out, s)
		}
		return out
	}
	states := OneOf(AnswerStateUnknown.vocabulary().words())
	allThree := `answers[0] +2: an object | no answer names the ask "q-count", "q-time", "q-other"`
	many := func(d *Document) {
		d.Answers = nil
		for i := range maxNotedAsks + 2 {
			d.Question.Asks = append(d.Question.Asks, Ask{ID: fmt.Sprint("q-", i), Text: "t"})
		}
	}
	for name, c := range map[string]struct {
		change func(*Document)
		want   []string
	}{
		"no answers":               {func(d *Document) { d.Answers = nil }, []string{allThree}},
		"no answers, stated []":    {func(d *Document) { d.Answers = []Answer{} }, []string{allThree}},
		"the last unanswered":      {func(d *Document) { d.Answers = d.Answers[:2] }, []string{`answers[2] +0: an object | no answer names the ask "q-other"`}},
		"an answer to another ask": {func(d *Document) { d.Answers[1].Ask = "q-elsewhere" }, []string{`answers[3] +0: an object | no answer names the ask "q-time"`}},
		"more asks than are named": {many, []string{`answers[0] +9: an object | no answer names the ask "q-count", "q-time", "q-other", "q-0", "q-1" or 5 more`}},
		"an unknown state":         {func(d *Document) { d.Answers[2].State = AnswerStateUnknown }, []string{"answers[2].state +0: " + states}},
		"stated with no value":     {func(d *Document) { d.Answers[0].Value = "" }, []string{"answers[0].value +0: a string"}},
		"no asks, no answers":      {func(d *Document) { d.Question.Asks, d.Answers = nil, nil }, nil},
		"no question":              {func(d *Document) { d.Question, d.Answers = nil, nil }, nil},
	} {
		t.Run(name, func(t *testing.T) {
			d := base(t)
			c.change(&d)
			if got := lacks(d); !slices.Equal(got, c.want) {
				t.Errorf("Lacks(answer) = %q, want %q", got, c.want)
			}
			if want := len(c.want) == 0; (d.Level() >= LevelAnswer) != want {
				t.Errorf("level %s with lacks %q", d.Level(), c.want)
			}
		})
	}
}

// Strictly, a key the additions do not define, a required key missing from one and a word
// they do not write (unknown included) are refused; leniently, the word reads as unknown and
// unknown is never the reassuring answer.
func TestTheAdditionsAreStrictAndUnknownIsNeverReassuring(t *testing.T) {
	type tree = map[string]any
	for name, c := range map[string]struct {
		change func(tree)
		want   string
	}{
		"an answer's unknown key":    {func(d tree) { at(d, "answers", 0).(tree)["confidence"] = "high" }, `$.answers[0]: unknown key "confidence"`},
		"an answer with no state":    {func(d tree) { delete(at(d, "answers", 1).(tree), "state") }, `$.answers[1]: missing required key "state"`},
		"an answer stated unknown":   {func(d tree) { at(d, "answers", 1).(tree)["state"] = "unknown" }, `$.answers[1].state: "unknown" is not a answer_state word`},
		"an ask with no text":        {func(d tree) { delete(at(d, "question", "asks", 0).(tree), "text") }, `$.question.asks[0]: missing required key "text"`},
		"an ask's kind unwritten":    {func(d tree) { at(d, "question", "asks", 0).(tree)["kind"] = "duration" }, `$.question.asks[0].kind: "duration" is not a answer_kind word`},
		"a step with no order":       {func(d tree) { delete(at(d, "conclusion", "chain", 0).(tree), "order") }, `$.conclusion.chain[0]: missing required key "order"`},
		"a step's role unwritten":    {func(d tree) { at(d, "conclusion", "chain", 0).(tree)["role"] = "trigger" }, `$.conclusion.chain[0].role: "trigger" is not a chain_role word`},
		"a target with no kind":      {func(d tree) { delete(at(d, "fixes", 0, "target").(tree), "kind") }, `$.fixes[0].target: missing required key "kind"`},
		"a target's unknown key":     {func(d tree) { at(d, "fixes", 0, "target").(tree)["diff"] = "x" }, `$.fixes[0].target: unknown key "diff"`},
		"an upstream with no ref":    {func(d tree) { delete(at(d, "fixes", 0, "upstream", 0).(tree), "ref") }, `$.fixes[0].upstream[0]: missing required key "ref"`},
		"an upstream kind unknown":   {func(d tree) { at(d, "fixes", 0, "upstream", 0).(tree)["kind"] = "unknown" }, `$.fixes[0].upstream[0].kind: "unknown" is not a upstream_kind word`},
		"a finding's mechanism":      {func(d tree) { at(d, "findings", 0).(tree)["mechanism"] = "crash" }, `$.findings[0].mechanism: "crash" is not a mechanism word`},
		"a conclusion's claims kind": {func(d tree) { at(d, "conclusion").(tree)["claims"] = "K1" }, `$.conclusion.claims: a JSON string, not a list`},
	} {
		t.Run(name, func(t *testing.T) {
			var d tree
			if err := json.Unmarshal(fixture(t, "v020-additions"), &d); err != nil {
				t.Fatal(err)
			}
			c.change(d)
			raw, _ := json.Marshal(d)
			_, err := DecodeStrict(bytes.NewReader(raw))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("DecodeStrict = %v, want a refusal containing %q", err, c.want)
			}
		})
	}

	var d tree
	if err := json.Unmarshal(fixture(t, "v020-additions"), &d); err != nil {
		t.Fatal(err)
	}
	at(d, "conclusion", "chain", 1).(tree)["role"] = "Root"
	at(d, "answers", 0).(tree)["state"] = "answered"
	at(d, "fixes", 0, "upstream", 0).(tree)["kind"] = "sha"
	at(d, "fixes", 0, "target").(tree)["kind"] = "code"
	raw, _ := json.Marshal(d)
	got, err := DecodeLenient(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got.Conclusion.Chain[1].Role.IsRoot() || got.Answers[0].State.IsStated() || got.Fixes[0].Upstream[0].Kind != UpstreamKindUnknown || got.Fixes[0].Target.Kind != ChangeKindUnknown {
		t.Errorf("unrecognised words read as %s, %s, %s, %s", got.Conclusion.Chain[1].Role, got.Answers[0].State, got.Fixes[0].Upstream[0].Kind, got.Fixes[0].Target.Kind)
	}
	for _, w := range []string{"unknown", "Stated", ""} {
		var s AnswerState
		_ = s.UnmarshalText([]byte(w))
		var r ChainRole
		_ = r.UnmarshalText([]byte(w))
		if s.IsStated() || r.IsRoot() {
			t.Errorf("%q reads as stated (%v) or the root (%v)", w, s.IsStated(), r.IsRoot())
		}
	}
	if !AnswerStated.IsStated() || !ChainRoot.IsRoot() {
		t.Error("a predicate refuses its own word")
	}
}

// A strict reader holds the chain to its order (1, 2, … in list order, one root, the last) and
// an upstream ref to its kind's grammar, saying what to write; a lenient one reads either.
func TestStrictHoldsTheChainsOrderAndTheRefsGrammar(t *testing.T) {
	type tree = map[string]any
	for name, c := range map[string]struct {
		change func(tree)
		want   string
	}{
		"an order out of place": {func(d tree) { d["conclusion"].(tree)["chain"].([]any)[1].(tree)["order"] = 3 }, `$.conclusion.chain[1].order: 3; write 2`},
		"a root not last": {func(d tree) { d["conclusion"].(tree)["chain"].([]any)[0].(tree)["role"] = "root" },
			`$.conclusion.chain[0].role: a root that is not the last step`},
		"a commit of no hex": {func(d tree) { d["fixes"].([]any)[0].(tree)["upstream"].([]any)[0].(tree)["ref"] = "HEAD~1" },
			`$.fixes[0].upstream[0].ref: "HEAD~1" is not a commit ref`},
		"an address with credentials": {func(d tree) {
			d["fixes"].([]any)[0].(tree)["upstream"].([]any)[1].(tree)["ref"] = "https://user:secret@example.com/c/1"
		}, `$.fixes[0].upstream[1].ref`},
		"a change number in words": {func(d tree) { d["fixes"].([]any)[0].(tree)["upstream"].([]any)[2].(tree)["ref"] = "CL 12" },
			`$.fixes[0].upstream[2].ref: "CL 12" is not a change_number ref`},
	} {
		t.Run(name, func(t *testing.T) {
			var d tree
			if err := json.Unmarshal(fixture(t, "v020-additions"), &d); err != nil {
				t.Fatal(err)
			}
			c.change(d)
			raw, _ := json.Marshal(d)
			if _, err := DecodeStrict(bytes.NewReader(raw)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("DecodeStrict = %v, want a refusal containing %q", err, c.want)
			}
			if _, err := DecodeLenient(bytes.NewReader(raw)); err != nil {
				t.Errorf("DecodeLenient = %v", err)
			}
		})
	}
}

// Each answer kind reads its value in its own grammar, and unknown kinds of ref fit nothing.
func TestAValueFitsItsKind(t *testing.T) {
	for kind, cases := range map[AnswerKind]map[string]bool{
		AnswerKindCount:      {"3": true, "731": true, "about 3": false, "3 times": false, "": false, "-1": false},
		AnswerKindTime:       {"10:00:00": true, "10:00:00.123Z": true, "10:00:00 UTC": true, "10:00": false, "around 10am": false},
		AnswerKindValue:      {"-97.5 dBm": true, "12": true, "0x1F": true, "about 12 ms": false, "12 ms or so": false},
		AnswerKindIdentifier: {"wlan0": true, "  ": false},
		AnswerKindUnknown:    {"anything at all": true, "": false},
	} {
		for v, want := range cases {
			if got := kind.ValueFits(v); got != want {
				t.Errorf("%s %q fits = %v, want %v", kind, v, got, want)
			}
		}
	}
	if UpstreamKindUnknown.RefFits("0123abc") || !UpstreamCommit.RefFits("0123abc") || UpstreamURL.RefFits("ftp://example.com/x") {
		t.Error("a ref fits the wrong kind")
	}
}

// A document an earlier 0.x version wrote, under the $schema it was written under before the
// format was named, still reads strictly: every addition is optional and a retired $id is
// read as the schema's. A producer writes the canonical $id alone.
func TestAnEarlierMinorStillReadsStrict(t *testing.T) {
	for _, name := range levelFixtures() {
		raw := fixture(t, name)
		if !bytes.Contains(raw, []byte(retiredSchemaIDs[0])) {
			t.Fatalf("%s no longer names the retired $schema; the test grades nothing", name)
		}
		d, err := DecodeStrict(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if d.SpecVersion == SpecVersion || d.Answers != nil || d.Conclusion.Chain != nil {
			t.Errorf("%s is not an earlier minor without the additions: %s", name, d.SpecVersion)
		}
	}
	if SchemaID != "https://rcafile.org/schema/0/rcafile.schema.json" || slices.Contains(retiredSchemaIDs, SchemaID) {
		t.Errorf("the canonical $id is %q", SchemaID)
	}
	var schema map[string]any
	if err := json.Unmarshal(Schema(), &schema); err != nil || schema["$id"] != SchemaID || schema["title"] != FormatName ||
		!strings.Contains(schema["description"].(string), FileExtension) {
		t.Errorf("the schema names itself %v, %v: %v", schema["$id"], schema["title"], err)
	}
}
