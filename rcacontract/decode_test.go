package rcacontract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fixtures are the synthetic documents: one per level, named level<n>-<level>,
// and one per conclusion word, named conclusion-<word>.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	return b
}

func levelFixtures() map[Level]string {
	out := map[Level]string{}
	for l := LevelAnswer; l <= LevelInvestigated; l++ {
		out[l] = fmt.Sprintf("level%d-%s", l, l)
	}
	return out
}

// sameJSON compares two encodings as values, so key order and spacing do not
// count but absent against [] does.
func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return reflect.DeepEqual(x, y)
}

func TestEveryFixtureDecodesStrictAtItsLevel(t *testing.T) {
	check := func(name string) Document {
		raw := fixture(t, name)
		d, err := DecodeStrict(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out, err := json.Marshal(d)
		if err != nil {
			t.Fatalf("%s: re-encoding: %v", name, err)
		}
		if !sameJSON(t, raw, out) {
			t.Errorf("%s does not survive a decode and re-encode:\n%s", name, out)
		}
		return d
	}
	for want, name := range levelFixtures() {
		if d := check(name); d.Level() != want || len(d.Lacks(want)) > 0 {
			t.Errorf("%s meets level %s lacking %+v, want %s", name, d.Level(), d.Lacks(want), want)
		}
	}
	for _, s := range Roster[ConclusionState]() {
		d := check("conclusion-" + s.String())
		if d.Conclusion.State != s || d.Level() < LevelAnswer {
			t.Errorf("conclusion-%s states %s at level %s", s, d.Conclusion.State, d.Level())
		}
	}
}

// Lacks names exactly the fields a document lost, each with what it takes.
func TestLacksNamesWhatTheNextLevelNeeds(t *testing.T) {
	d, err := DecodeStrict(bytes.NewReader(fixture(t, "level3-investigated")))
	if err != nil {
		t.Fatal(err)
	}
	d.Conclusion.Verified, d.Absences = VerificationUnknown, nil
	for i := range d.Evidence {
		d.Evidence[i].At.Kind = LocatorUnknown
	}
	var got []string
	for _, l := range d.Lacks(LevelEvidenced) {
		got = append(got, fmt.Sprintf("%s +%d: %s", l.Path, l.More, l.Takes()))
	}
	want := []string{"absences +0: a list, where [] states none",
		"conclusion.verified +0: " + OneOf(VerificationUnknown.vocabulary().words()),
		fmt.Sprintf("evidence[0].at.kind +%d: %s", len(d.Evidence)-1, OneOf(LocatorUnknown.vocabulary().words()))}
	if !slices.Equal(got, want) {
		t.Errorf("Lacks(evidenced) = %q, want %q", got, want)
	}
	if d.Level() != LevelAnswer {
		t.Errorf("a document lacking %q meets %s", want, d.Level())
	}
}

// Every path Lacks can name is a property the strict decoder reads, and a document with no
// conclusion still names the fields a conclusion owes.
func TestEveryLackIsAProperty(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range []Document{{}, {Conclusion: &Conclusion{State: ConclusionCause}, Candidates: []Candidate{{}}, Evidence: []Evidence{{}}}} {
		for _, l := range d.Lacks(LevelInvestigated) {
			seen[l.Path] = true
			if propertyType(l.Path) == nil {
				t.Errorf("%s names no property", l.Path)
			}
		}
	}
	for _, p := range []string{"evidence[0].at.kind", "conclusion.basis", "candidates[0].standing"} {
		if !seen[p] {
			t.Errorf("no document here lacks %s", p)
		}
	}
	var none []string
	for _, l := range (Document{}).Lacks(LevelEvidenced) {
		none = append(none, l.Path)
	}
	if want := []string{"conclusion.state", "candidates", "evidence", "claims", "absences", "coverage",
		"conclusion.verified", "conclusion.rests_on"}; !slices.Equal(none, want) {
		t.Errorf("an empty document lacks %q, want %q", none, want)
	}
}

// A refusal of a missing key, a wrong word, or a value of the wrong kind says what to write.
func TestAStrictRefusalSaysWhatToWrite(t *testing.T) {
	words := OneOf(VerificationUnknown.vocabulary().words())
	for name, c := range map[string]struct {
		change func(map[string]any)
		want   string
	}{
		"a wrong word":    {func(d map[string]any) { obj(d["conclusion"])["verified"] = "yes" }, `$.conclusion.verified: "yes" is not a verification word this version writes; write ` + words},
		"a non-word":      {func(d map[string]any) { obj(d["conclusion"])["verified"] = true }, "$.conclusion.verified: a JSON boolean is not a verification word; write " + words},
		"a missing word":  {func(d map[string]any) { delete(obj(obj(at(d["evidence"], 0))["at"]), "kind") }, `$.evidence[0].at: missing required key "kind"; write ` + OneOf(LocatorUnknown.vocabulary().words())},
		"a missing list":  {func(d map[string]any) { delete(obj(at(d["tests"], 0)), "between") }, `$.tests[0]: missing required key "between"; write a list`},
		"a string object": {func(d map[string]any) { d["conclusion"] = "the cause" }, "$.conclusion: a JSON string, not an object"},
		"a string list":   {func(d map[string]any) { d["claims"] = "none" }, "$.claims: a JSON string, not a list"},
	} {
		_, err := DecodeStrict(bytes.NewReader(edit(t, "level3-investigated", c.change)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: strict decode answered %v; want %q", name, err, c.want)
		}
	}
}

// edit decodes a fixture generically, applies f, and re-encodes it.
func edit(t *testing.T, name string, f func(doc map[string]any)) []byte {
	t.Helper()
	return editJSON(t, fixture(t, name), f)
}

// editJSON decodes raw generically, applies f, and re-encodes it.
func editJSON(t *testing.T, raw []byte, f func(doc map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	f(doc)
	return encode(t, doc)
}

func encode[T any](t *testing.T, v T) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func obj(v any) map[string]any { return v.(map[string]any) }

// at walks path through a decoded document: a string names an object's key, an int a list's item.
func at(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			v = obj(v)[k]
		case int:
			v = v.([]any)[k]
		}
	}
	return v
}

func TestAnUnknownCoreKeyIsRefusedStrictAndIgnoredLenient(t *testing.T) {
	base, err := DecodeStrict(bytes.NewReader(fixture(t, "level3-investigated")))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(map[string]any){
		"top level":      func(d map[string]any) { d["verdict"] = "a field this version does not define" },
		"nested":         func(d map[string]any) { obj(obj(at(d["evidence"], 0))["at"])["line"] = 120 },
		"case variant":   func(d map[string]any) { d["Disclosure"] = "full" },
		"in a candidate": func(d map[string]any) { obj(at(d["candidates"], 1))["status"] = "eliminated" },
	}
	for name, change := range cases {
		raw := edit(t, "level3-investigated", change)
		if _, err := DecodeStrict(bytes.NewReader(raw)); err == nil || !strings.Contains(err.Error(), "unknown key") {
			t.Errorf("%s: strict decode answered %v; want an unknown key refused", name, err)
		}
		d, err := DecodeLenient(bytes.NewReader(raw))
		if err != nil {
			t.Errorf("%s: lenient decode refused it: %v", name, err)
			continue
		}
		if !sameJSON(t, encode(t, d), encode(t, base)) {
			t.Errorf("%s: lenient decode changed the document", name)
		}
	}
}

// unrecognisedWords is the investigated fixture with an enum word this
// version does not define in three places.
func unrecognisedWords(t *testing.T) []byte {
	return edit(t, "level3-investigated", func(d map[string]any) {
		obj(d["conclusion"])["state"] = "proven_cause"
		obj(obj(at(d["tests"], 0))["look"])["result"] = "nothing_there"
		obj(at(d["candidates"], 0))["standing"] = "consistent"
	})
}

// Lenient decode reads an unrecognised enum word as unknown, and unknown is
// never the reassuring answer.
func TestAnUnrecognisedEnumWordReadsUnknownLenient(t *testing.T) {
	d, err := DecodeLenient(bytes.NewReader(unrecognisedWords(t)))
	if err != nil {
		t.Fatal(err)
	}
	if s := d.Conclusion.State; s != ConclusionUnknown || s.IsCause() {
		t.Errorf("an unrecognised conclusion read as %s", s)
	}
	if r := d.Tests[0].Look.Result; r != LookUnknown || r.AssertsAbsence() {
		t.Errorf("an unrecognised look read as %s", r)
	}
	if s := d.Candidates[0].Standing; s != StandingUnknown || s.IsConsistentWithTests() {
		t.Errorf("an unrecognised standing read as %s", s)
	}
	if d.Level() != LevelNone {
		t.Errorf("a document whose conclusion is unknown meets level %s", d.Level())
	}
}

// Strict decode refuses an enum word the schema does not list, naming where,
// unknown included except as a look's result; every word the schema lists
// passes.
func TestStrictRefusesAnEnumWordTheSchemaDoesNotList(t *testing.T) {
	_, err := DecodeStrict(bytes.NewReader(unrecognisedWords(t)))
	if err == nil || !strings.Contains(err.Error(), `$.candidates[0].standing: "consistent" is not a standing word`) {
		t.Errorf("strict decode answered %v; want the first unrecognised word refused with its path", err)
	}
	for name, change := range map[string]func(map[string]any){
		"unknown conclusion": func(d map[string]any) { obj(d["conclusion"])["state"] = "unknown" },
		"case variant":       func(d map[string]any) { obj(d["conclusion"])["state"] = "Cause" },
		"in an array":        func(d map[string]any) { obj(at(d["candidates"], 1))["standing"] = "" },
	} {
		if _, err := DecodeStrict(bytes.NewReader(edit(t, "level3-investigated", change))); err == nil || !strings.Contains(err.Error(), "word this version writes") {
			t.Errorf("%s: strict decode answered %v", name, err)
		}
	}
	unknownLook := edit(t, "level3-investigated", func(d map[string]any) { obj(obj(at(d["tests"], 0))["look"])["result"] = "unknown" })
	if d, err := DecodeStrict(bytes.NewReader(unknownLook)); err != nil || d.Tests[0].Look.Result != LookUnknown {
		t.Errorf("a look's unknown result: %v", err)
	}
	for _, s := range Roster[Standing]() {
		raw := edit(t, "level3-investigated", func(d map[string]any) { obj(at(d["candidates"], 0))["standing"] = s.String() })
		if d, err := DecodeStrict(bytes.NewReader(raw)); err != nil || d.Candidates[0].Standing != s {
			t.Errorf("the listed word %q: %v", s, err)
		}
	}
}

// A strict version refusal says what to write and carries the decoded document, so a reader
// can report its other refusals beside it; a lenient one does neither. Neither decoder returns
// a document beside an error.
func TestAVersionRefusalNamesTheVersionToWrite(t *testing.T) {
	write := fmt.Sprintf(`; write %q, the version the schema states`, SpecVersion)
	for version, want := range map[string]string{
		"1":               `spec_version "1" is not a MAJOR.MINOR.PATCH version without a leading v`,
		"v" + SpecVersion: fmt.Sprintf(`spec_version "v%s" is not a MAJOR.MINOR.PATCH version without a leading v`, SpecVersion),
		"1.0.0":           fmt.Sprintf(`spec_version "1.0.0" is major 1, and this reader reads major %d`, SpecMajor),
		// The fixture is a 0.1.0 document: a prerelease of its own version reads.
		"0.1.0-x.y": "",
	} {
		raw := edit(t, "level3-investigated", func(d map[string]any) { d["spec_version"] = version })
		for name, decode := range map[string]func(io.Reader) (Document, error){"strict": DecodeStrict, "lenient": DecodeLenient} {
			d, err := decode(bytes.NewReader(raw))
			var verr *VersionError
			strict := name == "strict"
			switch {
			case want == "" && err != nil:
				t.Errorf("%s %q: refused: %v", name, version, err)
			case want == "":
			case err == nil || !errors.As(err, &verr) || !strings.Contains(err.Error(), want):
				t.Errorf("%s %q: %v\nwant a version refusal saying: %s", name, version, err, want)
			case strings.Contains(err.Error(), write) != strict:
				t.Errorf("%s %q: %v\nwant the advice %q only when strict", name, version, err, write)
			case (len(verr.Document.Claims) > 0) != strict || len(d.Claims) > 0:
				t.Errorf("%s %q: the refusal carries %d claims, and %d are returned beside it", name, version, len(verr.Document.Claims), len(d.Claims))
			}
		}
	}
}

// A strict refusal made before the version is read still says what to write: the version is
// read off the decoded tree and its line joined to the refusal, which it never turns into an
// acceptance.
func TestStrictNamesTheVersionBesideAnEarlierRefusal(t *testing.T) {
	write := fmt.Sprintf(`; write %q`, SpecVersion)
	for name, c := range map[string]struct {
		change func(map[string]any)
		want   []string
	}{
		"no version": {func(d map[string]any) { delete(d, "spec_version") },
			[]string{"missing required key", "spec_version is missing" + write}},
		"a number": {func(d map[string]any) { d["spec_version"] = 1 },
			[]string{"decoding", "spec_version is a JSON number, not a string" + write}},
		"an unknown key and another major": {func(d map[string]any) { d["x-note"] = 1; d["spec_version"] = "1.0.0" },
			[]string{"unknown key", `spec_version "1.0.0" is major 1, and this reader reads major 0` + write}},
		"an unknown key": {func(d map[string]any) { d["x-note"] = 1 }, []string{"unknown key"}},
		"a null version": {func(d map[string]any) { d["spec_version"] = nil },
			[]string{"$.spec_version: a JSON null", "spec_version is a JSON null, not a string" + write}},
	} {
		raw := edit(t, "level3-investigated", c.change)
		_, err := DecodeStrict(bytes.NewReader(raw))
		for _, w := range c.want {
			if err == nil || !strings.Contains(err.Error(), w) {
				t.Errorf("%s: %v\nwant it to say: %s", name, err, w)
			}
		}
		if verr := (*VersionError)(nil); errors.As(err, &verr) {
			t.Errorf("%s: a refusal before the version reads as a version refusal, whose document a reader goes on to check", name)
		}
		if len(c.want) == 1 && strings.Contains(fmt.Sprint(err), "spec_version") {
			t.Errorf("%s: a fine version is named: %v", name, err)
		}
		if _, err := DecodeLenient(bytes.NewReader(raw)); strings.Contains(fmt.Sprint(err), "write ") {
			t.Errorf("%s: the lenient decoder advises: %v", name, err)
		}
	}
	// A null is named as one, never read as the empty version it decodes to.
	_, err := DecodeStrict(bytes.NewReader(edit(t, "level3-investigated", func(d map[string]any) { d["spec_version"] = nil })))
	if err == nil || !strings.Contains(err.Error(), "spec_version is a JSON null, not a string"+write) || strings.Contains(err.Error(), `spec_version ""`) {
		t.Errorf("a null version: %v", err)
	}
	long := strings.Repeat("9", 100) + ".0.0"
	raw := edit(t, "level3-investigated", func(d map[string]any) { d["spec_version"] = long })
	if _, err := DecodeStrict(bytes.NewReader(raw)); err == nil || strings.Contains(err.Error(), "major "+strings.Repeat("9", 100)) {
		t.Errorf("a long major is quoted whole: %v", err)
	}
}

// A null where the schema takes a value is refused by a strict reader, as the schema refuses it,
// saying how to mend it: an optional key may be left out, a required one or a list item may not.
// A lenient reader reads it, and inside an extension's value it is the producer's own.
func TestStrictRefusesNullWhereTheSchemaTakesAValue(t *testing.T) {
	const leaveOut = ", or leave the key out"
	const emptyList = "write a list, where [] states none"
	for path, c := range map[string]struct {
		change func(map[string]any)
		hint   string
	}{
		"$.$schema":                    {func(d map[string]any) { d["$schema"] = nil }, leaveOut},
		"$.conclusion":                 {func(d map[string]any) { d["conclusion"] = nil }, leaveOut},
		"$.conclusion.state":           {func(d map[string]any) { obj(at(d, "conclusion"))["state"] = nil }, "write one of"},
		"$.conclusion.rests_on":        {func(d map[string]any) { obj(at(d, "conclusion"))["rests_on"] = nil }, leaveOut},
		"$.conclusion.rests_on[0]":     {func(d map[string]any) { at(d, "conclusion", "rests_on").([]any)[0] = nil }, "write a string"},
		"$.claims[0].evidence":         {func(d map[string]any) { obj(at(d, "claims", 0))["evidence"] = nil }, emptyList},
		"$.evidence[0]":                {func(d map[string]any) { d["evidence"].([]any)[0] = nil }, "write an object"},
		"$.tests[0].results[0].value":  {func(d map[string]any) { obj(at(d, "tests", 0, "results", 0))["value"] = nil }, leaveOut},
		`$.tests[0].look.key["table"]`: {func(d map[string]any) { obj(at(d, "tests", 0, "look"))["key"] = map[string]any{"table": nil} }, "write a string"},
		"$.producer.extensions":        {func(d map[string]any) { obj(at(d, "producer"))["extensions"] = nil }, leaveOut},
	} {
		raw := edit(t, "level3-investigated", c.change)
		_, err := DecodeStrict(bytes.NewReader(raw))
		if err == nil || !strings.Contains(err.Error(), path+": a JSON null") || !strings.Contains(err.Error(), c.hint) {
			t.Errorf("%s: strict read: %v\nwant it to say: %s", path, err, c.hint)
		}
		if _, err := DecodeLenient(bytes.NewReader(raw)); err != nil {
			t.Errorf("%s: lenient read refused it: %v", path, err)
		}
	}
	raw := edit(t, "level3-investigated", func(d map[string]any) { obj(at(d, "producer", "extensions"))["com.example.build"] = nil })
	if _, err := DecodeStrict(bytes.NewReader(raw)); err != nil {
		t.Errorf("a null inside an extension's value is the producer's own: %v", err)
	}
	// A wrong-kind value under a map or extensions says what it is, with its path.
	for path, change := range map[string]func(map[string]any){
		"$.tests[0].look.key: a JSON string, not an object":   func(d map[string]any) { obj(at(d, "tests", 0, "look"))["key"] = "x" },
		"$.producer.extensions: a JSON number, not an object": func(d map[string]any) { obj(at(d, "producer"))["extensions"] = 5 },
	} {
		if _, err := DecodeStrict(bytes.NewReader(edit(t, "level3-investigated", change))); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%s: %v", path, err)
		}
	}
	// A producer-chosen map key is quoted through Clip: a line break does not start a new refusal line.
	raw = edit(t, "level3-investigated", func(d map[string]any) {
		obj(at(d, "tests", 0, "look"))["key"] = map[string]any{"a\nb" + strings.Repeat("z", 200): nil}
	})
	if _, err := DecodeStrict(bytes.NewReader(raw)); err == nil || strings.Contains(err.Error(), "\n") || len(err.Error()) > 300 {
		t.Errorf("a map key was not clipped and quoted: %v", err)
	}
}

// A document is a JSON object: any other root is refused, saying what it is, by both decoders.
func TestARootThatIsNotAnObjectIsRefused(t *testing.T) {
	for raw, kind := range map[string]string{"null": "null", "1": "number", `"0.1.3"`: "string", "[]": "array", "true": "boolean"} {
		_, err := DecodeStrict(strings.NewReader(raw))
		if want := "the document is a JSON " + kind + ", not an object"; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("strict %s: %v, want it to say %q", raw, err, want)
		}
		if _, err := DecodeLenient(strings.NewReader(raw)); err == nil {
			t.Errorf("lenient %s: accepted", raw)
		}
	}
}

// A foreign $schema is a version refusal too: the document comes with it, and a wrong
// spec_version beside it is named in the same refusal.
func TestAForeignSchemaIsAVersionRefusal(t *testing.T) {
	foreign := func(d map[string]any) { d["$schema"] = "urn:rca-report:schema:9" }
	_, err := DecodeStrict(bytes.NewReader(edit(t, "level3-investigated", foreign)))
	if verr := (*VersionError)(nil); !errors.As(err, &verr) || len(verr.Document.Claims) == 0 || !strings.Contains(err.Error(), `$schema "urn:rca-report:schema:9"`) {
		t.Errorf("a foreign $schema: %v", err)
	}
	_, err = DecodeStrict(bytes.NewReader(edit(t, "level3-investigated", func(d map[string]any) { foreign(d); d["spec_version"] = "1.0.0" })))
	if err == nil || !strings.Contains(err.Error(), `$schema "urn:rca-report:schema:9"`) || !strings.Contains(err.Error(), `spec_version "1.0.0" is major 1`) {
		t.Errorf("a foreign $schema and another major: %v", err)
	}
}

func TestStrictRefusesWhatThisVersionDoesNotDefine(t *testing.T) {
	cases := map[string]struct {
		change  func(map[string]any)
		lenient bool
	}{
		"another major":        {func(d map[string]any) { d["spec_version"] = "1.0.0" }, false},
		"a leading v":          {func(d map[string]any) { d["spec_version"] = "v0.1.0" }, false},
		"no version":           {func(d map[string]any) { delete(d, "spec_version") }, false},
		"a required key gone":  {func(d map[string]any) { delete(obj(at(d["evidence"], 0)), "quote_state") }, true},
		"an extension key":     {func(d map[string]any) { d["extensions"] = map[string]any{"Not A Domain": 1} }, true},
		"another schema":       {func(d map[string]any) { d["$schema"] = "urn:rca-report:schema:9" }, true},
		"an extension outside": {func(d map[string]any) { d["x-note"] = "free text" }, true},
	}
	for name, c := range cases {
		raw := edit(t, "level3-investigated", c.change)
		if _, err := DecodeStrict(bytes.NewReader(raw)); err == nil {
			t.Errorf("%s: strict decode accepted it", name)
		}
		if _, err := DecodeLenient(bytes.NewReader(raw)); (err == nil) != c.lenient {
			t.Errorf("%s: lenient decode answered %v", name, err)
		}
	}
	raw := fixture(t, "level1-answer")
	for name, b := range map[string][]byte{
		"trailing data": append(append([]byte{}, raw...), []byte(`{"spec_version":"0.1.0"}`)...),
		"oversized":     append(append([]byte{}, raw...), bytes.Repeat([]byte(" "), MaxDocumentBytes)...),
	} {
		for _, decode := range []func(*bytes.Reader) (Document, error){
			func(r *bytes.Reader) (Document, error) { return DecodeStrict(r) },
			func(r *bytes.Reader) (Document, error) { return DecodeLenient(r) },
		} {
			if _, err := decode(bytes.NewReader(b)); err == nil {
				t.Errorf("%s was accepted", name)
			}
		}
	}
	if _, err := DecodeLenient(bytes.NewReader(append(append([]byte{}, raw...), bytes.Repeat([]byte(" "), MaxDocumentBytes)...))); !errors.Is(err, ErrTooLarge) {
		t.Errorf("an oversized document answered %v, want ErrTooLarge", err)
	}
}

// Absent is not stated and [] states none, both ways across the wire; a
// producer cannot write unknown where the contract only reads it.
func TestAbsentAndEmptyAreDifferentAndUnknownIsNeverWritten(t *testing.T) {
	d := Document{SpecVersion: SpecVersion, Producer: Producer{Name: "p"}, Disclosure: DisclosureFull,
		Conclusion: &Conclusion{State: ConclusionNone}, Candidates: []Candidate{}}
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"candidates":[]`) || strings.Contains(string(out), `"tests"`) {
		t.Errorf("stated-none and not-stated did not survive encoding: %s", out)
	}
	back, err := DecodeStrict(bytes.NewReader(out))
	if err != nil || back.Candidates == nil || back.Tests != nil {
		t.Errorf("decoded candidates %v (nil %v), tests nil %v, err %v", back.Candidates, back.Candidates == nil, back.Tests == nil, err)
	}

	d.Conclusion.State = ConclusionUnknown
	if _, err := json.Marshal(d); err == nil {
		t.Error("a document with an unknown conclusion was written")
	}
	d.Conclusion.State = ConclusionNone
	d.Absences = []Absence{{ID: "A1", Term: "t", Look: Locator{Kind: LocatorQuery, Ref: "q", Result: LookUnknown}}}
	if _, err := json.Marshal(d); err != nil {
		t.Errorf("a look whose result is unknown could not be written: %v", err)
	}
}
