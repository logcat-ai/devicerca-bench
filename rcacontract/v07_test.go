package rcacontract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The committed 0.7 schema is the generator's output at SpecVersion07. Regenerate with
// go test . -run TestCommittedSchema07IsGenerated -update.
func TestCommittedSchema07IsGenerated(t *testing.T) {
	got, err := GenerateSchema07()
	if err != nil {
		t.Fatal(err)
	}
	if *updateSchema {
		if err := os.WriteFile("report-0.7.schema.json", got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !bytes.Equal(got, Schema07()) {
		t.Error("report-0.7.schema.json is not what the Go types generate; regenerate it with -update")
	}
}

func TestSchema07DigestIsPinned(t *testing.T) {
	if got := digestOf(Schema07()); got != SchemaDigest07() {
		t.Errorf("report-0.7.schema.json digests to %s, and the pin is %s", got, SchemaDigest07())
	}
}

// A published version is never changed: the generator at 0.7.0 is 0.7.0's schema as rcafile.org
// published it, byte for byte (its digest pinned since 2026-11), and only 0.7.1's adds the level path.
func TestEarlierPatchesOfThe07LineGenerateTheirPublishedSchema(t *testing.T) {
	t.Parallel()
	const published070 = "sha256:441544bf210188e150e425f61b99d54fed9b76acd4869fd11d5e5de363a20412"
	if got := schemaDigests["0.7.0"]; got != published070 {
		t.Errorf("0.7.0 pins %s, not the digest it was published at", got)
	}
	at070, err := GenerateSchema07At("0.7.0")
	if err != nil {
		t.Fatal(err)
	}
	if got := digestOf(at070); got != published070 {
		t.Errorf("the generator at 0.7.0 digests to %s, published %s", got, published070)
	}
	if bytes.Contains(at070, []byte(`"const": "path"`)) || !bytes.Contains(Schema07(), []byte(`"const": "path"`)) {
		t.Errorf("0.7.0's schema lists path, or %s's does not", SpecVersion07)
	}
}

// Both patches of the 0.7 line (0.7.0 and 0.7.1) and 1.0.0 are pinned versions;
// SpecVersion07 is the latest 0.7 patch, while SpecVersion stays 0.6.0.
func TestThe07LineIsPinned(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"0.7.0", SpecVersion07, SpecVersion1} {
		if !slices.Contains(PinnedVersions(), v) {
			t.Errorf("%s is not pinned", v)
		}
	}
	if got := PinnedVersions(); got[len(got)-1] != SpecVersion1 {
		t.Errorf("the latest pinned version is %s, not %s", got[len(got)-1], SpecVersion1)
	}
	if ReadsAs07(SpecVersion) {
		t.Errorf("SpecVersion %s is on the 0.7 line; it is the 0.x line's latest", SpecVersion)
	}
}

// 0.7.0's level 3 asks for no standing; the others read as 0.x's.
func TestLevelWordsAt07(t *testing.T) {
	for l := LevelNone; l <= LevelInvestigated; l++ {
		if changed := l.Describe07() != l.Describe(); changed != (l == LevelInvestigated) {
			t.Errorf("level %s: 0.7.0 %q, 0.x %q", l, l.Describe07(), l.Describe())
		}
	}
	if strings.Contains(LevelInvestigated.Describe07(), "standing") {
		t.Errorf("0.7.0 level 3 names a standing: %q", LevelInvestigated.Describe07())
	}
}

func schema07Defs(t *testing.T) map[string]map[string]any {
	t.Helper()
	var s struct {
		Defs map[string]map[string]any `json:"$defs"`
	}
	if err := json.Unmarshal(Schema07(), &s); err != nil {
		t.Fatal(err)
	}
	return s.Defs
}

// Each locator kind is its own closed definition with kind as a const, joined by oneOf.
func TestLocatorIsADiscriminatedUnion(t *testing.T) {
	defs := schema07Defs(t)
	if n := len(defs["Locator"]["oneOf"].([]any)); n != len(locatorTypes07) {
		t.Fatalf("Locator joins %d definitions, want %d", n, len(locatorTypes07))
	}
	for _, k := range locatorTypes07 {
		d := defs[k.typ.Name()]
		if d == nil {
			t.Fatalf("no definition %s", k.typ.Name())
		}
		if d["additionalProperties"] != false {
			t.Errorf("%s is not closed", k.typ.Name())
		}
		if c := d["properties"].(map[string]any)["kind"].(map[string]any)["const"]; c != k.kind.String() {
			t.Errorf("%s: kind const %v, want %s", k.typ.Name(), c, k.kind)
		}
		if !slices.Contains(d["required"].([]any), any("kind")) || !slices.Contains(d["required"].([]any), any("ref")) {
			t.Errorf("%s does not require kind and ref: %v", k.typ.Name(), d["required"])
		}
		if _, ok := d["properties"].(map[string]any)["artifact"]; !ok {
			t.Errorf("%s has no artifact", k.typ.Name())
		}
	}
}

// Each kind in the table reads to its own field and writes back: a kind the table lists and the
// union's Unmarshal misses would pass strict and then not encode.
func TestEveryLocatorKindReadsAndWrites(t *testing.T) {
	union := reflect.TypeFor[Locator07]()
	if n := union.NumField(); n != len(locatorTypes07) {
		t.Fatalf("Locator07 has %d fields, and the table %d kinds", n, len(locatorTypes07))
	}
	for i, k := range locatorTypes07 {
		if got := union.Field(i).Type.Elem(); got != k.typ {
			t.Errorf("row %d is %s, and field %d holds %s", i, k.typ, i, got)
		}
	}
	byKind := map[LocatorKind]Locator07{}
	for _, e := range valid07().Evidence {
		byKind[e.At.Kind()] = e.At
	}
	for _, k := range locatorTypes07 {
		var bare Locator07
		if err := json.Unmarshal([]byte(`{"kind":"`+k.kind.String()+`"}`), &bare); err != nil || bare.Kind() != k.kind {
			t.Errorf("%s reads as %s: %v", k.kind, bare.Kind(), err)
		}
		f, _ := k.typ.FieldByName("Kind")
		if got := bare.DescribeKind(); got == "" || got != f.Tag.Get("doc") {
			t.Errorf("%s describes as %q", k.kind, got)
		}
		l, ok := byKind[k.kind]
		if !ok {
			t.Errorf("valid07 states no %s locator", k.kind)
			continue
		}
		raw, err := json.Marshal(l)
		if err != nil {
			t.Errorf("%s does not write: %v", k.kind, err)
			continue
		}
		var back Locator07
		if err := json.Unmarshal(raw, &back); err != nil || back.Kind() != k.kind {
			t.Errorf("%s reads back as %s: %v", k.kind, back.Kind(), err)
		}
	}
	if got := (Locator07{}).DescribeKind(); got != LocatorUnknown.Describe() {
		t.Errorf("no kind describes as %q", got)
	}
}

// A defs name carrying the 0.7.0 suffix would publish a Go spelling.
func TestSchema07DefsCarryNoSuffix(t *testing.T) {
	for name := range schema07Defs(t) {
		if strings.HasSuffix(name, suffix07) {
			t.Errorf("$defs holds %s", name)
		}
	}
}

// The schema's prose names what a value means, in plain engineering terms.
func TestSchema07DescriptionsUseNoCoinedWords(t *testing.T) {
	coined := regexp.MustCompile(`(?i)told apart|tells? .* apart|\brivals?\b|\ba look\b|\bthe look\b|\bprint(ed|s)?\b|\bstanding\b|\bmembers?\b|\basks?\b|\bnot held\b|\bcould not look\b|\banswered in part\b|\brivals remain\b|[—–]`)
	var tree any
	if err := json.Unmarshal(Schema07(), &tree); err != nil {
		t.Fatal(err)
	}
	n := 0
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if d, ok := x["description"].(string); ok {
				n++
				// An underscore is a word character, so a wire word is read as its words.
				if m := coined.FindString(strings.ReplaceAll(d, "_", " ")); m != "" {
					t.Errorf("%q in: %s", m, d)
				}
			}
			for _, e := range x {
				walk(e)
			}
		case []any:
			for _, e := range x {
				walk(e)
			}
		}
	}
	walk(tree)
	if n < 300 {
		t.Fatalf("read %d descriptions; the walk is not reading the schema", n)
	}
}

// One rule says when an answer is stated: the stated term means it, the value's description
// carries it, and the schema publishes the same sentence.
func TestOneRuleSaysWhenA07AnswerIsStated(t *testing.T) {
	if !strings.Contains(AnswerState07Stated.Describe(), StatedAnswerRule07) {
		t.Errorf("the stated term means %q", AnswerState07Stated.Describe())
	}
	f, _ := reflect.TypeFor[Answer07]().FieldByName("Value")
	if !strings.Contains(f.Tag.Get("doc"), StatedAnswerRule07) {
		t.Errorf("the value's description is %q", f.Tag.Get("doc"))
	}
	value := schema07Defs(t)["Answer"]["properties"].(map[string]any)["value"].(map[string]any)
	if d, _ := value["description"].(string); !strings.Contains(d, StatedAnswerRule07) {
		t.Errorf("the schema's answer value is %q", d)
	}
}

// The 0.7.0 answer kinds line up with the 0.x kinds an upgrade casts from.
func TestAnswerKinds07AlignWithAnswerKinds(t *testing.T) {
	if len(answerKinds07.terms) != len(answerKinds.terms) {
		t.Fatalf("%d terms against %d", len(answerKinds07.terms), len(answerKinds.terms))
	}
	for i, term := range answerKinds.terms {
		if answerKinds07.terms[i].word != term.word {
			t.Errorf("%d is %s at 0.7.0 and %s at 0.x", i, answerKinds07.terms[i].word, term.word)
		}
	}
}

// valid07 is a document meeting every level, written as a producer would.
func valid07() Document07 {
	return Document07{
		Schema: SchemaID, SpecVersion: SpecVersion07, Producer: Producer{Name: ExampleProducer}, Disclosure: DisclosureFull,
		Question:  &Question07{Text: "q", Subquestions: []Subquestion{{ID: "q1", Text: "how many", Kind: AnswerKind07(AnswerKindCount)}}},
		Artifacts: []Artifact{{ID: "a1", Label: "File 1", Coverage: &ArtifactCoverage{State: CoverageState07Complete}}},
		Conclusion: &Conclusion07{State: ConclusionState07Cause, Basis: BasisTestDecided, Verification: Verification07Checked, Candidate: "C1", RestsOn: []string{},
			Locus: []LocusStep07{{Level: LocusLevel07(locusLevels07.parse([]byte("artifact"))), Value: "a1", Provenance: ProvenanceMatched}}},
		Candidates: []Candidate07{{ID: "C1", Rank: 1, Hypothesis: "h1"}, {ID: "C2", Hypothesis: "h2"}},
		Tests: []Test07{{ID: "T1", Evaluates: []string{"C1", "C2"}, Observation: "o",
			Query:    &QueryLocator{Ref: "q", Artifact: "a1", Expression: "e", Scope: QueryScopeWholeArtifact},
			Outcomes: []Outcome{{Candidate: "C1", Verdict: VerdictConsistent, Value: "v"}, {Candidate: "C2", Verdict: VerdictFalsified, Value: "v", Reason: "r"}}}},
		Answers: []Answer07{{Subquestion: "q1", State: AnswerState07Stated, Value: "2", Basis: AnswerBasisMatched}},
		Claims:  []Claim{{ID: "K1", Text: "t", Evidence: []string{"E1"}}},
		Evidence: []Evidence07{
			{ID: "E1", At: Locator07{Lines: &LinesLocator{Ref: "f:1", Artifact: "a1", Start: 1, End: 1}}, Quote: "x", QuoteState: QuoteVerbatim},
			{ID: "E2", At: Locator07{Record: &RecordLocator{Ref: "r", Record: 0, Numbering: NumberingPacket}}, QuoteState: QuoteOmitted},
			{ID: "E3", At: Locator07{Region: &RegionLocator{Ref: "m", Space: AddressSpacePhysical, Address: "0xA0", Length: 8}}, QuoteState: QuoteOmitted},
			{ID: "E4", At: Locator07{Source: &SourceLocator{Ref: "s", Codebase: "c", Revision: "r", Path: "p", Start: 1, End: 2}}, QuoteState: QuoteOmitted},
			{ID: "E5", At: Locator07{Query: &QueryLocator{Ref: "q", Expression: "e", Scope: QueryScope07Read}}, QuoteState: QuoteOmitted},
			{ID: "E6", At: Locator07{Web: &WebLocator{Ref: "w", URL: "https://example.invalid"}}, QuoteState: QuoteOmitted},
			{ID: "E7", At: Locator07{Computed: &ComputedLocator{Ref: "c"}}, QuoteState: QuoteOmitted},
			{ID: "E8", At: Locator07{Derived: &DerivedLocator{Ref: "d"}}, QuoteState: QuoteOmitted},
		},
		Absences: []Absence07{{ID: "A1", Query: QueryLocator{Ref: "q", Expression: "e", Scope: QueryScope07Searched}, Result: QueryNoMatch}},
	}
}

// A document round-trips through the strict reader unchanged, and meets every level.
func TestA07DocumentRoundTrips(t *testing.T) {
	d := valid07()
	raw := encode(t, d)
	got, err := DecodeStrict07(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encode(t, got), raw) {
		t.Errorf("re-encoding differs:\n%s\n%s", encode(t, got), raw)
	}
	if got.Level() != LevelInvestigated {
		t.Errorf("level %s, lacks %+v", got.Level(), got.Lacks(LevelInvestigated))
	}
	for i, e := range got.Evidence {
		if want := d.Evidence[i].At.Kind(); e.At.Kind() != want || want == LocatorUnknown {
			t.Errorf("evidence %d reads as %s, want %s", i, e.At.Kind(), want)
		}
	}
}

// Each refusal names the rule it refuses by, so a broken input cannot pass for the rule.
func TestStrict07Refuses(t *testing.T) {
	for name, c := range map[string]struct {
		edit func(map[string]any)
		want string
	}{
		"a 0.6 key at the top":     {func(m map[string]any) { m["members"] = []any{} }, `unknown key "members"`},
		"a removed candidate key":  {func(m map[string]any) { obj(at(m, "candidates", 0))["standing"] = "untested" }, `unknown key "standing"`},
		"a retired word":           {func(m map[string]any) { m["conclusion"].(map[string]any)["basis"] = "decided_by_test" }, `"decided_by_test" is not a basis word`},
		"another kind's field":     {func(m map[string]any) { obj(at(m, "evidence", 0, "at"))["url"] = "https://example.invalid" }, `unknown key "url"`},
		"a region with no address": {func(m map[string]any) { delete(obj(at(m, "evidence", 2, "at")), "address") }, `missing required key "address"`},
		"an address with no 0x":    {func(m map[string]any) { obj(at(m, "evidence", 2, "at"))["address"] = "A0" }, `does not match`},
		"a line below 1":           {func(m map[string]any) { obj(at(m, "evidence", 0, "at"))["start"] = 0 }, `below the minimum`},
		"a zero-length region":     {func(m map[string]any) { obj(at(m, "evidence", 2, "at"))["length"] = 0 }, `below the minimum`},
		"an end before its start": {func(m map[string]any) {
			obj(at(m, "evidence", 3, "at"))["start"], obj(at(m, "evidence", 3, "at"))["end"] = 5, 4
		}, `is before start`},
		"a locator with no kind":     {func(m map[string]any) { delete(obj(at(m, "evidence", 0, "at")), "kind") }, `missing required key "kind"`},
		"a locator of no known kind": {func(m map[string]any) { obj(at(m, "evidence", 0, "at"))["kind"] = "unknown" }, `is not a locator kind`},
		"a test evaluating nothing":  {func(m map[string]any) { obj(at(m, "tests", 0))["evaluates"] = []any{} }, `at least 1`},
		"a test's query of another kind": {func(m map[string]any) {
			obj(at(m, "tests", 0, "query"))["kind"] = "lines"
		}, `not this locator's kind`},
		"a falsified outcome no reason": {func(m map[string]any) {
			delete(obj(at(m, "tests", 0, "outcomes", 1)), "reason")
		}, `a falsified outcome states its reason`},
		"a null":                    {func(m map[string]any) { m["conclusion"].(map[string]any)["statement"] = nil }, `a JSON null`},
		"a stated answer no basis":  {func(m map[string]any) { delete(obj(at(m, "answers", 0)), "basis") }, `states its basis`},
		"an absence with no result": {func(m map[string]any) { delete(obj(at(m, "absences", 0)), "result") }, `missing required key "result"`},
	} {
		if _, err := DecodeStrict07(bytes.NewReader(editJSON(t, encode(t, valid07()), c.edit))); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: the refusal is %v\nwant it to say: %s", name, err, c.want)
		}
	}
}

// A key stated twice is refused wherever it stands: encoding/json merges the two into a value
// the tree walk saw only the last of, so the earlier one would otherwise pass unchecked.
func TestStrict07RefusesADuplicateKey(t *testing.T) {
	raw := string(encode(t, valid07()))
	for name, c := range map[string]struct{ doc, want string }{
		"at the root":     {strings.Replace(raw, `"disclosure":"full"`, `"disclosure":"full","disclosure":"full"`, 1), `$: key "disclosure" is stated twice`},
		"in an object":    {strings.Replace(raw, `"verification":"checked"`, `"verification":"checked","verification":"unchecked"`, 1), `$.conclusion: key "verification" is stated twice`},
		"in a list entry": {strings.Replace(raw, `"verdict":"consistent"`, `"verdict":"falsified","reason":"r","verdict":"consistent"`, 1), `$.tests[0].outcomes[0]: key "verdict" is stated twice`},
	} {
		if c.doc == raw {
			t.Fatalf("%s: the edit changed nothing", name)
		}
		if _, err := DecodeStrict07(strings.NewReader(c.doc)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: the refusal is %v\nwant it to say: %s", name, err, c.want)
		}
	}
	long := strings.Repeat("k", 1000)
	doc := strings.Replace(raw, `"disclosure":"full"`, `"disclosure":"full","extensions":{"com.example.x":{"`+long+`":1,"`+long+`":2}}`, 1)
	_, err := DecodeStrict07(strings.NewReader(doc))
	if err == nil || !strings.Contains(err.Error(), "stated twice") || len(err.Error()) > 512 {
		t.Errorf("a long key: the refusal is %.600v", err)
	}
	deep := `{"spec_version":"0.7.0","producer":{"name":"p"},"disclosure":"full","extensions":{"com.example.x":` + strings.Repeat(`{"a":`, 100) + `{"k":1,"k":2}` + strings.Repeat("}", 100) + `}}`
	if _, err := DecodeStrict07(strings.NewReader(deep)); err == nil || !strings.Contains(err.Error(), "$…") || len(err.Error()) > 512 {
		t.Errorf("a deep key: the refusal is %.600v", err)
	}
	if _, err := DecodeLenient07(strings.NewReader(strings.Replace(raw, `"disclosure":"full"`, `"disclosure":"full","disclosure":"full"`, 1))); err != nil {
		t.Errorf("a lenient read refused a duplicate: %v", err)
	}
}

// A refusal quotes a hostile value clipped, and says what kind of value a non-word is.
func TestStrict07ClipsARefusedKind(t *testing.T) {
	long := strings.Repeat("x", 900_000)
	for name, c := range map[string]struct {
		edit func(map[string]any)
		want string
	}{
		"a union's long kind": {func(m map[string]any) { obj(at(m, "evidence", 0, "at"))["kind"] = long }, `is not a locator kind`},
		"a union's null kind": {func(m map[string]any) { obj(at(m, "evidence", 0, "at"))["kind"] = nil }, `a JSON null is not a locator kind`},
		"a query's long kind": {func(m map[string]any) {
			obj(at(m, "tests", 0, "query"))["kind"] = long
		}, `is not this locator's kind`},
		"a query's list kind": {func(m map[string]any) {
			obj(at(m, "tests", 0, "query"))["kind"] = []any{}
		}, `a JSON array is not this locator's kind`},
	} {
		_, err := DecodeStrict07(bytes.NewReader(editJSON(t, encode(t, valid07()), c.edit)))
		if err == nil || !strings.Contains(err.Error(), c.want) || len(err.Error()) > 512 {
			t.Errorf("%s: the refusal is %.600v\nwant it short and to say: %s", name, err, c.want)
		}
	}
}

// A document past the value bound is refused before either reader decodes it, and one at the
// bound reads on.
func TestReaders07RefuseTooManyValues(t *testing.T) {
	head := `{"spec_version":"0.7.0","producer":{"name":"p"},"disclosure":"full","extensions":{"com.example.x":[`
	build := func(n int) []byte {
		// The document's own values, the extension's list and its first element come to 8.
		return []byte(head + strings.TrimSuffix(strings.Repeat("0,", n-8+1), ",") + "]}}")
	}
	over := build(MaxDocumentValues + 1)
	if len(over) > MaxDocumentBytes {
		t.Fatalf("the crafted file is %d bytes; it must test the value bound alone", len(over))
	}
	if got := countValues(over); got != MaxDocumentValues+1 {
		t.Fatalf("the crafted file holds %d values", got)
	}
	for name, read := range map[string]func() error{
		"strict":  func() error { _, err := DecodeStrict07(bytes.NewReader(over)); return err },
		"lenient": func() error { _, err := DecodeLenient07(bytes.NewReader(over)); return err },
	} {
		if err := read(); !errors.Is(err, ErrTooManyValues) {
			t.Errorf("%s: %v", name, err)
		}
	}
	at := build(MaxDocumentValues)
	if err := CheckValues(at); err != nil {
		t.Errorf("a document at the bound: %v", err)
	}
	if _, err := DecodeStrict07(bytes.NewReader(at)); err != nil {
		t.Errorf("a document at the bound read strict: %v", err)
	}
}

// A refused version alone carries the document and says what to write.
func TestStrict07VersionRefusals(t *testing.T) {
	for _, v := range []string{"0.6.0", "1.0.0"} {
		raw := editJSON(t, encode(t, valid07()), func(m map[string]any) { m["spec_version"] = v })
		d, err := DecodeStrict07(bytes.NewReader(raw))
		var ve *VersionError07
		if !errors.As(err, &ve) || !strings.Contains(err.Error(), `write "`+SpecVersion07+`"`) {
			t.Errorf("%s: the refusal is %v", v, err)
			continue
		}
		if ve.Document.Producer.Name != ExampleProducer || d.Producer.Name != "" {
			t.Errorf("%s: the error carries %q, and the return carries %q", v, ve.Document.Producer.Name, d.Producer.Name)
		}
	}
	if _, err := DecodeStrict07(strings.NewReader(`[]`)); err == nil || !strings.Contains(err.Error(), "not an object") {
		t.Errorf("a list: %v", err)
	}
	if _, err := DecodeStrict07(bytes.NewReader(append(encode(t, valid07()), []byte(`{}`)...))); err == nil {
		t.Error("trailing data was read")
	}
}

// The schema's version pattern admits what the strict reader reads.
func TestSchema07VersionPatternIsTheReaders(t *testing.T) {
	re := regexp.MustCompile(versionPattern07)
	for _, v := range []string{"0.7.0", "0.7.3", "0.8.0", "0.12.1-rc.1", "0.6.0", "0.1.0", "1.0.0", "v0.7.0", "0.07.0",
		"0.2.99999999999999999999", "0.7.99999999999999999999", "0.99999999999999999999.0"} {
		if re.MatchString(v) != (versionWhy07(v) == "") {
			t.Errorf("%s: the pattern admits %t, and the reader refuses with %q", v, re.MatchString(v), versionWhy07(v))
		}
	}
}

func TestLenient07(t *testing.T) {
	raw := editJSON(t, encode(t, valid07()), func(m map[string]any) {
		m["future"] = true
		m["conclusion"].(map[string]any)["basis"] = "a_new_word"
		m["conclusion"].(map[string]any)["statement"] = nil
		obj(at(m, "evidence", 0, "at"))["kind"] = "a_new_kind"
		obj(at(m, "evidence", 1, "at"))["future"] = 1
		obj(at(m, "tests", 0, "query"))["kind"] = "lines"
		obj(at(m, "absences", 0, "query"))["kind"] = "lines"
	})
	d, err := DecodeLenient07(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if d.Conclusion.Basis != Basis07Unknown || d.Conclusion.Statement != "" {
		t.Errorf("basis %s, statement %q", d.Conclusion.Basis, d.Conclusion.Statement)
	}
	if d.Evidence[0].At.Kind() != LocatorUnknown || d.Evidence[1].At.Kind() != LocatorRecord {
		t.Errorf("kinds %s, %s", d.Evidence[0].At.Kind(), d.Evidence[1].At.Kind())
	}
	if q := d.Tests[0].Query; q == nil || !reflect.DeepEqual(*q, QueryLocator{}) {
		t.Errorf("a test's query of another kind read as %+v", q)
	}
	if !reflect.DeepEqual(d.Absences[0].Query, QueryLocator{}) {
		t.Errorf("an absence's query of another kind read as %+v", d.Absences[0].Query)
	}
	if q := d.Evidence[4].At.Query; q == nil || q.Expression != "e" {
		t.Errorf("a query locator read as %+v", q)
	}
	if _, err := json.Marshal(d.Evidence[0].At); err == nil {
		t.Error("a locator of unknown kind was written")
	}
	var ve *VersionError07
	if _, err := DecodeLenient07(bytes.NewReader(editJSON(t, encode(t, valid07()), func(m map[string]any) { m["spec_version"] = "1.0.0" }))); !errors.As(err, &ve) {
		t.Errorf("another major: %v", err)
	}
	if _, err := DecodeLenient07(bytes.NewReader(append(encode(t, valid07()), []byte(`{}`)...))); err == nil {
		t.Error("trailing data was read")
	}
}

// An earlier minor is upgraded, never read with its renamed keys dropped.
func TestLenient07UpgradesAnEarlierMinor(t *testing.T) {
	raw, err := os.ReadFile("testdata/upgrade/v020.json")
	if err != nil {
		t.Fatal(err)
	}
	d, err := DecodeLenient07(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if d.SpecVersion != SpecVersion07 || len(d.Artifacts) != 1 || d.Question.Subquestions[0].ID != "q1" {
		t.Errorf("read %s with artifacts %+v and question %+v", d.SpecVersion, d.Artifacts, d.Question)
	}
	overflow := strings.Replace(string(raw), `"spec_version": "0.2.0"`, `"spec_version": "0.2.99999999999999999999"`, 1)
	if d, err := DecodeLenient07(strings.NewReader(overflow)); err != nil || len(d.Artifacts) != 1 {
		t.Errorf("a patch too large to hold read with artifacts %+v: %v", d.Artifacts, err)
	}
}

// The reading path is reported: a record for an upgrade, none for a direct read, and the record
// gates the kept-locator read so a producer's own key cannot pass for one.
func TestLenient07RecordSaysTheReadingPath(t *testing.T) {
	raw, err := os.ReadFile("testdata/upgrade/v040.json")
	if err != nil {
		t.Fatal(err)
	}
	up, rec, err := DecodeLenient07Record(bytes.NewReader(raw))
	if err != nil || rec == nil || rec.From != "0.4.0" {
		t.Fatalf("an upgrade's record %+v: %v", rec, err)
	}
	if orig, ok := rec.OriginalLocator(up.Evidence[0].At.Derived.Extensions); !ok || orig.Start != 7 {
		t.Errorf("the upgraded path kept %+v, %t", orig, ok)
	}
	v := valid07()
	v.Evidence[7].At.Derived.Extensions = Extensions{UpgradeExtensionKey: json.RawMessage(`{"kind":"lines","ref":"r","start":1,"end":1}`)}
	direct, rec, err := DecodeLenient07Record(bytes.NewReader(encode(t, v)))
	if err != nil || rec != nil {
		t.Fatalf("a direct read's record %+v: %v", rec, err)
	}
	if orig, ok := rec.OriginalLocator(direct.Evidence[7].At.Derived.Extensions); ok {
		t.Errorf("a producer's key read as kept: %+v", orig)
	}
}

func TestCandidateStatusIsDerived(t *testing.T) {
	test := func(outcomes ...Outcome) Test07 { return Test07{Outcomes: outcomes} }
	o := func(v Verdict) Outcome { return Outcome{Candidate: "C1", Verdict: v} }
	for name, c := range map[string]struct {
		tests []Test07
		want  CandidateStatus
	}{
		"no test":                         {nil, CandidateStatusUntested},
		"another candidate's outcome":     {[]Test07{test(Outcome{Candidate: "C2", Verdict: VerdictFalsified})}, CandidateStatusUntested},
		"inconclusive":                    {[]Test07{test(o(VerdictInconclusive))}, CandidateStatusUntested},
		"unknown is not consistent":       {[]Test07{test(o(VerdictUnknown))}, CandidateStatusUntested},
		"consistent":                      {[]Test07{test(o(VerdictConsistent))}, CandidateStatusConsistent},
		"consistent beside inconclusive":  {[]Test07{test(o(VerdictInconclusive)), test(o(VerdictConsistent))}, CandidateStatusConsistent},
		"falsified":                       {[]Test07{test(o(VerdictFalsified))}, CandidateStatusFalsified},
		"falsified after consistent":      {[]Test07{test(o(VerdictConsistent)), test(o(VerdictFalsified))}, CandidateStatusFalsified},
		"falsified before consistent":     {[]Test07{test(o(VerdictFalsified)), test(o(VerdictConsistent))}, CandidateStatusFalsified},
		"falsified in the same test list": {[]Test07{test(o(VerdictConsistent), o(VerdictFalsified))}, CandidateStatusFalsified},
	} {
		d := Document07{Candidates: []Candidate07{{ID: "C1"}}, Tests: c.tests}
		if got := d.CandidateStatuses()["C1"]; got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
	if got := (Document07{}).CandidateStatuses()["C9"]; got != CandidateStatusUnknown {
		t.Errorf("an unlisted candidate reads %s", got)
	}
}

// Every verdict word is weighed on purpose, and a verdict past the words reads unknown unless a
// falsification already decided the candidate.
func TestCandidateStatusWeighsEveryVerdict(t *testing.T) {
	want := map[string]CandidateStatus{"unknown": CandidateStatusUntested, "consistent": CandidateStatusConsistent, "falsified": CandidateStatusFalsified, "inconclusive": CandidateStatusUntested}
	status := func(verdicts ...Verdict) CandidateStatus {
		var outcomes []Outcome
		for _, v := range verdicts {
			outcomes = append(outcomes, Outcome{Candidate: "C1", Verdict: v})
		}
		return Document07{Candidates: []Candidate07{{ID: "C1"}}, Tests: []Test07{{Outcomes: outcomes}}}.CandidateStatuses()["C1"]
	}
	for i, term := range verdicts.terms {
		w, ok := want[term.word]
		if !ok {
			t.Errorf("no expectation for verdict %s: say what it does to a candidate", term.word)
			continue
		}
		if got := status(Verdict(i)); got != w {
			t.Errorf("%s reads %s, want %s", term.word, got, w)
		}
	}
	past := Verdict(len(verdicts.terms))
	if got := status(past); got != CandidateStatusUnknown {
		t.Errorf("a verdict past the words reads %s", got)
	}
	if got := status(past, VerdictConsistent); got != CandidateStatusUnknown {
		t.Errorf("consistent after a verdict past the words reads %s", got)
	}
	if got := status(VerdictFalsified, past); got != CandidateStatusFalsified {
		t.Errorf("a verdict past the words undid a falsification: %s", got)
	}
}

// FalsifiedBy names, for each listed candidate an outcome falsifies, the first such outcome by
// test order and then outcome order, and has an entry exactly where the status is falsified.
func TestFalsifiedByIsTheFirstFalsifyingOutcome(t *testing.T) {
	d := Document07{
		Candidates: []Candidate07{{ID: "C1"}, {ID: "C2"}, {ID: "C3"}},
		Tests: []Test07{
			{ID: "T1", Outcomes: []Outcome{{Candidate: "C1", Verdict: VerdictConsistent}, {Candidate: "C9", Verdict: VerdictFalsified, Reason: "unlisted"}}},
			{ID: "T2", Outcomes: []Outcome{{Candidate: "C2", Verdict: VerdictFalsified, Reason: "first"}, {Candidate: "C2", Verdict: VerdictFalsified, Reason: "second"}}},
			{ID: "T3", Outcomes: []Outcome{{Candidate: "C1", Verdict: VerdictFalsified, Reason: "late"}, {Candidate: "C2", Verdict: VerdictFalsified, Reason: "third"}}},
		},
	}
	want := map[string]Falsification{"C1": {Test: "T3", Reason: "late"}, "C2": {Test: "T2", Reason: "first"}}
	if got := d.FalsifiedBy(); !reflect.DeepEqual(got, want) {
		t.Errorf("falsified by %v, want %v", got, want)
	}
	statuses, by := d.DerivedStatuses()
	for id, s := range statuses {
		if _, named := by[id]; named != (s == CandidateStatusFalsified) {
			t.Errorf("%s is %s and named falsified: %t", id, s, named)
		}
	}
}

// The roster is every status but unknown, and any status the derivation gives a listed candidate
// is on it or unknown.
func TestCandidateStatusRoster(t *testing.T) {
	roster := CandidateStatusRoster()
	if slices.Contains(roster, CandidateStatusUnknown) || len(roster) != len(candidateStatuses.terms)-1 {
		t.Errorf("roster %v is not every status but unknown", roster)
	}
	for i := range len(verdicts.terms) + 1 {
		d := Document07{Candidates: []Candidate07{{ID: "C1"}}, Tests: []Test07{{Outcomes: []Outcome{{Candidate: "C1", Verdict: Verdict(i)}}}}}
		if got := d.CandidateStatuses()["C1"]; got != CandidateStatusUnknown && !slices.Contains(roster, got) {
			t.Errorf("verdict %d derives %s, which the roster lacks", i, got)
		}
	}
}

// upgradeFixture is one committed 0.x fixture, strict at its own minor.
func upgradeFixture(t *testing.T, name string) Document {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "upgrade", name))
	if err != nil {
		t.Fatal(err)
	}
	d, err := DecodeStrict(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return d
}

// upgraded is d upgraded, its encoding having passed the strict reader.
func upgraded(t *testing.T, d Document) (Document07, UpgradeRecord) {
	t.Helper()
	up, rec := Upgrade(d)
	raw, err := json.Marshal(up)
	if err != nil {
		t.Fatalf("the upgrade does not encode: %v", err)
	}
	if _, err := DecodeStrict07(bytes.NewReader(raw)); err != nil {
		t.Fatalf("the upgrade is refused: %v\n%s", err, raw)
	}
	return up, rec
}

// Every 0.x minor has a fixture, and each upgrades to a strict document with no entry lost.
func TestEveryMinorUpgrades(t *testing.T) {
	names, err := filepath.Glob("testdata/upgrade/*.json")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, p := range names {
		d := upgradeFixture(t, filepath.Base(p))
		seen[d.SpecVersion] = true
		up, _ := upgraded(t, d)
		if up.SpecVersion != SpecVersion07 || up.Schema != SchemaID {
			t.Errorf("%s: %s under %s", p, up.SpecVersion, up.Schema)
		}
		if len(up.Evidence) != len(d.Evidence) || len(up.Claims) != len(d.Claims) || len(up.Candidates) != len(d.Candidates) || len(up.Absences) != len(d.Absences) || len(up.Artifacts) != len(d.Members) {
			t.Errorf("%s: an entry was lost", p)
		}
		if up.Level() < d.Level() {
			t.Errorf("%s: level %s became %s", p, d.Level(), up.Level())
		}
		if raisedPastStanding(d, up) {
			t.Errorf("%s: level %s was raised to %s", p, d.Level(), up.Level())
		}
	}
	for _, v := range []string{"0.2.0", "0.3.0", "0.4.0", "0.5.0", "0.6.0"} {
		if !seen[v] {
			t.Errorf("no fixture states %s", v)
		}
	}
}

// raisedPastStanding says the upgrade raised d's level for more than a candidate's standing,
// which 0.7.0 derives and no longer asks for.
func raisedPastStanding(d Document, up Document07) bool {
	if up.Level() <= d.Level() {
		return false
	}
	for _, l := range d.Lacks(up.Level()) {
		if !l.OfRetiredAsk() {
			return true
		}
	}
	return false
}

// Of everything a level asks of a document, a candidate's standing alone is retired.
func TestOnlyStandingIsARetiredAsk(t *testing.T) {
	lacks := Document{Candidates: []Candidate{{ID: "C1"}}}.Lacks(LevelInvestigated)
	if len(lacks) < 5 {
		t.Fatalf("lacks %+v", lacks)
	}
	var retired []string
	for _, l := range lacks {
		if l.OfRetiredAsk() {
			retired = append(retired, l.Path)
		}
	}
	if !slices.Equal(retired, []string{"candidates[0].standing"}) {
		t.Errorf("retired %v of %+v", retired, lacks)
	}
}

// Words carried by name are the same words on both sides, so none reads as unknown in transit.
func TestCarriedEnumsShareTheirWords(t *testing.T) {
	for name, pair := range map[string][2]*vocab{
		"answer state":      {&answerStates, &answerStates07},
		"coverage state":    {&coverageStates, &coverageStates07},
		"hypothesis result": {&memberHypothesisResults, &artifactHypothesisResults},
		"conclusion state":  {&conclusionStates, &conclusionStates07},
	} {
		if !slices.Equal(pair[0].words(), pair[1].words()) {
			t.Errorf("%s: %v at 0.x and %v at 0.7.0", name, pair[0].words(), pair[1].words())
		}
	}
}

func TestUpgradeCarriesEveryRename(t *testing.T) {
	up, rec := upgraded(t, upgradeFixture(t, "v020.json"))
	if c := up.Conclusion; c.Basis != BasisTestDecided || c.Verification != Verification07Checked || c.Locus[0].Level.String() != "artifact" || c.Locus[0].Provenance != ProvenanceAsserted {
		t.Errorf("conclusion %+v", c)
	}
	if rec.ProvenanceFilled != 2 || rec.AnswerBasesFilled != 1 {
		t.Errorf("record %+v", rec)
	}
	if a := up.Artifacts[0]; a.Response != ArtifactResponseComplete || a.Coverage.State != CoverageState07Partial || len(a.Coverage.Unexamined) != 1 {
		t.Errorf("artifact %+v", a)
	}
	if up.Candidates[0].Hypothesis == "" || up.Findings[0].Artifacts[0] != "m1" || up.NextSteps[0].Artifact != "m1" || up.Figures[0].Artifact != "m1" {
		t.Errorf("candidates %+v, findings %+v", up.Candidates, up.Findings)
	}
	if up.Answers[0].Subquestion != "q1" || up.Answers[0].Basis != AnswerBasis07Unverified || !*up.Question.SubquestionsCause {
		t.Errorf("answers %+v", up.Answers)
	}
	if up.Evidence[0].QuoteState != QuoteVerbatim || up.Evidence[1].QuoteState != QuoteOmitted {
		t.Errorf("evidence %+v", up.Evidence)
	}
	a := up.Absences[0]
	if a.Result != QueryNoMatch || a.Query.Scope != QueryScopeWholeArtifact || a.Query.Expression != "ecc error" {
		t.Errorf("absence %+v", a)
	}
	q := up.Tests[0].Query
	if q == nil || q.Expression != "Read the fault record." || !q.Bounded || *q.MatchCount != 3 {
		t.Errorf("query %+v", q)
	}
	three, _ := upgraded(t, upgradeFixture(t, "v030.json"))
	if three.Conclusion.Basis != BasisCompetingHypotheses || three.Conclusion.Verification != Verification07Unchecked || three.Conclusion.Locus[0].Provenance != ProvenanceMatched || three.Conclusion.Locus[1].Provenance != ProvenanceAsserted {
		t.Errorf("conclusion %+v", three.Conclusion)
	}
	if three.Answers[0].Basis != AnswerBasisMatched || three.Absences[0].Result != QueryNotExecuted || three.Evidence[0].QuoteState != QuoteState07Truncated || three.Artifacts[0].Response != ArtifactResponsePartial {
		t.Errorf("0.3.0: %+v %+v", three.Answers, three.Absences)
	}
	four, _ := upgraded(t, upgradeFixture(t, "v040.json"))
	if four.Conclusion.Basis != Basis07Contradicted || len(four.Conclusion.ReportedAt) != 1 || four.ArtifactHypotheses[0].Artifact != "m1" || four.Artifacts[1].Response != ArtifactResponseUnavailable {
		t.Errorf("0.4.0: %+v", four)
	}
}

// A refuted standing and a ruling-out by observation become a test with one falsified outcome,
// and an elimination by a test stays in that test.
func TestUpgradeMakesTheTestsTheOnlyRecord(t *testing.T) {
	up, rec := upgraded(t, upgradeFixture(t, "v020.json"))
	s := up.CandidateStatuses()
	if s["C1"] != CandidateStatusConsistent || s["C2"] != CandidateStatusFalsified || s["C3"] != CandidateStatusFalsified {
		t.Errorf("statuses %v", s)
	}
	t1 := up.Tests[0]
	if o := t1.Outcomes[1]; o.Verdict != VerdictFalsified || o.Reason != "The faulting address lies inside the buffer." {
		t.Errorf("outcome %+v", o)
	}
	if len(up.Tests) != 2 || rec.TestsAdded != 1 {
		t.Fatalf("tests %+v, record %+v", up.Tests, rec)
	}
	added := up.Tests[1]
	if len(added.Evaluates) != 1 || added.Evaluates[0] != "C3" || len(added.Outcomes) != 1 || added.Outcomes[0].Verdict != VerdictFalsified || added.Outcomes[0].Reason != "No memory error is recorded." || added.Outcomes[0].Evidence[0] != "E2" {
		t.Errorf("added test %+v", added)
	}
	if added.ID == "T1" {
		t.Error("the added test reused an id")
	}
}

func TestUpgradeEliminationCases(t *testing.T) {
	base := func(c Candidate, tests ...Test) Document {
		return Document{SpecVersion: "0.6.0", Producer: Producer{Name: "p"}, Disclosure: DisclosureFull, Candidates: []Candidate{c}, Tests: tests}
	}
	test := func(results ...TestResult) Test {
		return Test{ID: "T1", Observation: "o", Between: []string{"C1"}, Results: results}
	}
	for name, c := range map[string]struct {
		d     Document
		tests int
		check func(Document07) bool
	}{
		"the named test has no result": {base(Candidate{ID: "C1", RuledOut: &RuledOut{By: "T1", Reason: "r"}}, test()), 1, func(d Document07) bool { return d.Tests[0].Outcomes[0].Reason == "r" }},
		"the named test says otherwise": {base(Candidate{ID: "C1", RuledOut: &RuledOut{By: "T1", Reason: "r"}}, test(TestResult{Candidate: "C1", Result: CandidateSupported})), 2, func(d Document07) bool {
			return d.Tests[0].Outcomes[0].Verdict == VerdictConsistent && d.Tests[1].Outcomes[0].Reason == "r"
		}},
		"the named test does not exist": {base(Candidate{ID: "C1", RuledOut: &RuledOut{By: "T9", Reason: "r"}}), 1, func(d Document07) bool { return d.Tests[0].ID == "T1" }},
		"a standing with no ruled_out":  {base(Candidate{ID: "C1", Standing: StandingRefuted}), 1, func(d Document07) bool { return d.Tests[0].Outcomes[0].Reason == upgradedRefutedReason }},
		"already falsified, no named test": {base(Candidate{ID: "C1", Standing: StandingRuledOutByTest}, test(TestResult{Candidate: "C1", Result: CandidateEliminated})), 1, func(d Document07) bool {
			return d.Tests[0].Outcomes[0].Reason == upgradedEliminatedReason
		}},
		"a ruled_out beside a consistent standing": {base(Candidate{ID: "C1", Standing: StandingConsistentWithTests, RuledOut: &RuledOut{Reason: "r"}}), 1, func(d Document07) bool { return d.Tests[0].Evaluates[0] == "C1" }},
	} {
		up, _ := upgraded(t, c.d)
		if len(up.Tests) != c.tests || !c.check(up) {
			t.Errorf("%s: tests %+v", name, up.Tests)
		}
		if got := up.CandidateStatuses()["C1"]; got != CandidateStatusFalsified {
			t.Errorf("%s: reads %s", name, got)
		}
	}
}

// doc06 is the smallest 0.x document a case edits.
func doc06(candidates []Candidate, tests ...Test) Document {
	return Document{SpecVersion: "0.6.0", Producer: Producer{Name: "p"}, Disclosure: DisclosureFull, Candidates: candidates, Tests: tests}
}

func testIDs(tests []Test07) []string {
	out := make([]string, len(tests))
	for i, t := range tests {
		out[i] = t.ID
	}
	return out
}

// A new test takes the first T<n> no test holds, counting from the tests there are, and a
// duplicate test id means the first of them.
func TestUpgradeTestIDs(t *testing.T) {
	c := func(id string) Candidate { return Candidate{ID: id, Standing: StandingRefuted} }
	held := func(id, candidate string) Test { return Test{ID: id, Observation: "o", Between: []string{candidate}} }
	up, _ := upgraded(t, doc06([]Candidate{c("C1"), c("C2"), c("C3")}, held("T3", "X"), held("T2", "Y"), held("T5", "Z")))
	if got, want := testIDs(up.Tests), []string{"T3", "T2", "T5", "T4", "T6", "T7"}; !slices.Equal(got, want) {
		t.Errorf("ids %v, want %v", got, want)
	}
	up, _ = upgraded(t, doc06([]Candidate{{ID: "C1", RuledOut: &RuledOut{By: "T1", Reason: "r"}}}, held("T1", "X"), held("T1", "Y")))
	if o := up.Tests[0].Outcomes; len(o) != 1 || o[0].Reason != "r" || len(up.Tests[1].Outcomes) != 0 {
		t.Errorf("a duplicate id: %+v", up.Tests)
	}
	// An added outcome becomes the candidate's first falsified one, in test order.
	up, rec := upgraded(t, doc06([]Candidate{
		{ID: "C1", RuledOut: &RuledOut{By: "T1", Reason: "r1"}},
		{ID: "C1", RuledOut: &RuledOut{Reason: "r2"}},
	}, held("T1", "X"), Test{ID: "T2", Observation: "o", Results: []TestResult{{Candidate: "C1", Result: CandidateEliminated}}}))
	if o := up.Tests[0].Outcomes[0]; o.Reason != "r2" || up.Tests[1].Outcomes[0].Reason != upgradedEliminatedReason || rec.ReasonsFilled != 1 {
		t.Errorf("first falsified: %+v, record %+v", up.Tests, rec)
	}
}

// wideCandidates and wideStops size wideDoc: its candidates and its coverage rows.
const wideCandidates, wideStops = 3000, 10_000

// wideDoc is a document whose shapes each took memory quadratic or worse in their length.
func wideDoc() Document {
	var candidates []Candidate
	var tests []Test
	for i := range wideCandidates {
		candidates = append(candidates, Candidate{ID: fmt.Sprintf("C%d", i), RuledOut: &RuledOut{Reason: "r"}})
		tests = append(tests, Test{ID: fmt.Sprintf("T%d", wideCandidates+1+i), Observation: "o", Between: []string{"X"}})
	}
	var results []TestResult
	for i := range 30 * wideCandidates {
		results = append(results, TestResult{Candidate: fmt.Sprintf("R%d", i), Result: CandidateSupported})
	}
	tests = append(tests, Test{ID: "wide", Observation: "o", Results: results})
	coverage := make([]Coverage, wideStops)
	for i := range coverage {
		coverage[i] = Coverage{Member: "m1", State: CoveragePartial, Stops: []string{"s"}}
	}
	d := doc06(candidates, tests...)
	d.Coverage = coverage
	return d
}

// A document's size bounds the upgrade's memory whatever its ids; its time is
// graded nightly in upgradecost/, beside this package because this one may
// import the standard library only.
func TestUpgradeIsLinearInItsInput(t *testing.T) {
	const n = wideCandidates
	var before, after runtime.MemStats
	d := wideDoc()
	runtime.ReadMemStats(&before)
	up, rec := Upgrade(d)
	runtime.ReadMemStats(&after)
	if len(up.Tests) != n+1+n || rec.TestsAdded != n || len(up.Artifacts[0].Coverage.Unexamined) != wideStops {
		t.Fatalf("tests %d, record %+v", len(up.Tests), rec)
	}
	if got := after.TotalAlloc - before.TotalAlloc; got > 128<<20 {
		t.Errorf("the upgrade allocated %d MiB", got>>20)
	}
}

// A test's between list keeps what it stated, and a result adds its candidate once.
func TestUpgradeEvaluatesEachResultOnce(t *testing.T) {
	up, _ := upgraded(t, doc06(nil, Test{ID: "T1", Observation: "o", Between: []string{"C1", "C1"}, Results: []TestResult{{Candidate: "C1"}, {Candidate: "C2"}, {Candidate: "C2"}}}))
	if got, want := up.Tests[0].Evaluates, []string{"C1", "C1", "C2"}; !slices.Equal(got, want) {
		t.Errorf("evaluates %v, want %v", got, want)
	}
}

// Merged coverage appends in place, leaves the input alone, and the first entry's extension wins.
func TestUpgradeMergesCoverage(t *testing.T) {
	stops := append(make([]string, 0, 4), "a") // room for a merge that appended in place to show
	d := Document{Members: []Member{{ID: "m1"}}, Coverage: []Coverage{
		{Member: "m1", State: CoveragePartial, Stops: stops, Extensions: Extensions{"com.example.a": json.RawMessage(`1`)}},
		{Member: "m1", State: CoveragePartial, Stops: []string{"b"}, Extensions: Extensions{"com.example.a": json.RawMessage(`2`), "com.example.b": json.RawMessage(`3`)}},
	}}
	up, rec := upgraded(t, d)
	c := up.Artifacts[0].Coverage
	if !slices.Equal(c.Unexamined, []string{"a", "b"}) || string(c.Extensions["com.example.a"]) != "1" || string(c.Extensions["com.example.b"]) != "3" || rec.ExtensionKeysDropped != 1 {
		t.Errorf("coverage %+v, record %+v", c, rec)
	}
	if stops[:2][1] != "" || len(d.Coverage[0].Extensions) != 1 {
		t.Errorf("the input changed: stops %q, entry %+v", stops[:2], d.Coverage[0])
	}
}

// What a locator states beyond its 0.7.0 kind, or a look's result no absence holds, is kept.
func TestUpgradeKeepsWhatAKindCannotHold(t *testing.T) {
	ev := func(l Locator) Evidence { return Evidence{ID: "E1", At: l, QuoteState: QuoteNotHeld} }
	for name, c := range map[string]struct {
		at    Locator
		field func(*UpgradeRecord) int
		ext   func(Locator07) Extensions
	}{
		"lines with a description": {Locator{Kind: LocatorLines, Ref: "r", Start: 1, End: 1, Description: "d"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Lines.Extensions }},
		"record with a path":       {Locator{Kind: LocatorRecord, Ref: "r", Record: 3, Path: "p"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Record.Extensions }},
		"region with a time":       {Locator{Kind: LocatorRegion, Ref: "r", Space: AddressSpacePhysical, Address: "0x1", Length: 1, Time: "t"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Region.Extensions }},
		"source with a time":       {Locator{Kind: LocatorSource, Ref: "r", Codebase: "c", Revision: "v", Path: "p", Start: 1, End: 1, Time: "t"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Source.Extensions }},
		"web with a path":          {Locator{Kind: LocatorWeb, Ref: "r", URL: "https://example.invalid", Path: "p"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Web.Extensions }},
		"computed with a path":     {Locator{Kind: LocatorComputed, Ref: "r", Path: "p"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Computed.Extensions }},
		"derived with a time":      {Locator{Kind: LocatorDerived, Ref: "r", Time: "t"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Derived.Extensions }},
		"query with a path":        {Locator{Kind: LocatorQuery, Ref: "r", Path: "p"}, func(r *UpgradeRecord) int { return r.LocatorFieldsKept }, func(l Locator07) Extensions { return l.Query.Extensions }},
		"query with a result":      {Locator{Kind: LocatorQuery, Ref: "r", Result: LookFound}, func(r *UpgradeRecord) int { return r.LookResultsKept }, func(l Locator07) Extensions { return l.Query.Extensions }},
	} {
		up, rec := upgraded(t, Document{Evidence: []Evidence{ev(c.at)}})
		if c.field(&rec) != 1 {
			t.Errorf("%s: record %+v", name, rec)
		}
		if orig, ok := rec.OriginalLocator(c.ext(up.Evidence[0].At)); !ok || orig.Kind != c.at.Kind || orig.Ref != "r" {
			t.Errorf("%s: kept %+v, %t", name, orig, ok)
		}
	}
	up, rec := upgraded(t, Document{Evidence: []Evidence{ev(Locator{Kind: LocatorLines, Ref: "r", Path: "p", Start: 1, End: 1, Time: "t", TimeEnd: "u", Member: "m"})}})
	if _, ok := rec.OriginalLocator(up.Evidence[0].At.Lines.Extensions); ok || rec.LocatorFieldsKept != 0 {
		t.Errorf("a locator stating only its kind's fields was kept: %+v", rec)
	}
	look := Locator{Kind: LocatorQuery, Ref: "r", Result: LookNone}
	up, rec = upgraded(t, doc06(nil, Test{ID: "T1", Observation: "o", Between: []string{"C1"}, Look: &look}))
	if orig, ok := rec.OriginalLocator(up.Tests[0].Query.Extensions); !ok || orig.Result != LookNone || rec.LookResultsKept != 1 {
		t.Errorf("a test's look kept %+v, record %+v", orig, rec)
	}
	up, rec = upgraded(t, Document{Absences: []Absence{{ID: "A1", Look: look}}})
	if _, ok := rec.OriginalLocator(up.Absences[0].Query.Extensions); ok || up.Absences[0].Result != QueryNoMatch || rec.LookResultsKept != 0 {
		t.Errorf("an absence, which holds its result, kept it again: %+v", rec)
	}
}

// A locator of no known kind is kept whole and counted apart, and points at no member.
func TestUpgradeKeepsAnUnknownKind(t *testing.T) {
	d := Document{Members: []Member{{ID: "m1"}}, Evidence: []Evidence{{ID: "E1", At: Locator{Ref: "r", Start: 7}, QuoteState: QuoteNotHeld}}}
	up, rec := upgraded(t, d)
	at := up.Evidence[0].At.Derived
	if at == nil || at.Artifact != "" || rec.LocatorsUnknownKind != 1 || rec.LocatorsDerived != 0 || rec.ArtifactsFilled != 0 {
		t.Fatalf("derived %+v, record %+v", at, rec)
	}
	if orig, ok := rec.OriginalLocator(at.Extensions); !ok || orig.Kind != LocatorUnknown || orig.Start != 7 {
		t.Errorf("kept %+v, %t", orig, ok)
	}
}

// A record of 0 is no record stated at 0.x, which omits a zero.
func TestUpgradeDerivesARecordOfNoNumber(t *testing.T) {
	up, rec := upgraded(t, Document{Evidence: []Evidence{{ID: "E1", At: Locator{Kind: LocatorRecord, Ref: "r", Numbering: NumberingPacket}, QuoteState: QuoteNotHeld}}})
	if up.Evidence[0].At.Derived == nil || rec.LocatorsDerived != 1 {
		t.Errorf("at %+v, record %+v", up.Evidence[0].At, rec)
	}
}

// A chain listed out of order is read by its stated orders; orders that are no ranking leave the
// list order.
func TestUpgradeChainOrder(t *testing.T) {
	chain := func(steps ...ChainStep) Document {
		return Document{Conclusion: &Conclusion{State: ConclusionCause, Chain: steps}}
	}
	up, rec := upgraded(t, chain(ChainStep{ID: "S2", Order: 2, Role: ChainRoot}, ChainStep{ID: "S1", Order: 1, Role: ChainSymptom}))
	got := up.Conclusion.Chain
	if got[0].ID != "S1" || got[0].Role != ChainSymptom || got[1].ID != "S2" || got[1].Role != ChainRoot || got[1].Order != 2 || rec.ChainsRepaired != 1 {
		t.Errorf("chain %+v, record %+v", got, rec)
	}
	up, rec = upgraded(t, chain(ChainStep{ID: "A", Order: 5}, ChainStep{ID: "B", Order: 2}, ChainStep{ID: "C", Order: 2}))
	if got := up.Conclusion.Chain; got[0].ID != "A" || got[1].ID != "B" || got[2].Order != 3 || rec.ChainsRepaired != 1 {
		t.Errorf("repeated orders: %+v", got)
	}
	up, _ = upgraded(t, chain(ChainStep{ID: "A", Order: 3}, ChainStep{ID: "B"}))
	if got := up.Conclusion.Chain; got[0].ID != "A" || got[1].Order != 2 {
		t.Errorf("an order not stated: %+v", got)
	}
	up, rec = upgraded(t, chain(ChainStep{ID: "A", Order: 1}, ChainStep{ID: "B", Order: 2}))
	if rec.ChainsRepaired != 0 || up.Conclusion.Chain[0].ID != "A" {
		t.Errorf("a chain in order was repaired: %+v", rec)
	}
}

// An empty ruled_out beside another standing states nothing, and what the tests derive beside
// what the document stated is counted, never reconciled.
func TestUpgradeCountsWhatTheTestsDerive(t *testing.T) {
	up, rec := upgraded(t, doc06([]Candidate{{ID: "C1", Standing: StandingConsistentWithTests, RuledOut: &RuledOut{}}}))
	// An empty ruled_out eliminates, as a 0.x reader grades it (Candidate.Eliminated): the stated
	// standing differs from what the added test derives.
	if len(up.Tests) != 1 || up.CandidateStatuses()["C1"] != CandidateStatusFalsified || rec.TestsAdded != 1 ||
		rec.RefutedReasonsFilled != 1 || rec.StandingsDiffering != 1 {
		t.Errorf("an empty ruled_out: tests %+v, record %+v", up.Tests, rec)
	}
	// The named test gave another verdict, and an earlier test falsifies the candidate: that outcome
	// carries the stated reason, and no test is added.
	up, rec = upgraded(t, doc06([]Candidate{{ID: "C1", Standing: StandingRuledOutByTest, RuledOut: &RuledOut{By: "T2", Reason: "R"}}},
		Test{ID: "T1", Observation: "o", Results: []TestResult{{Candidate: "C1", Result: CandidateEliminated}}},
		Test{ID: "T2", Observation: "o", Results: []TestResult{{Candidate: "C1", Result: CandidateSupported}}}))
	if f := up.FalsifiedBy()["C1"]; len(up.Tests) != 2 || rec.TestsAdded != 0 || f.Test != "T1" || f.Reason != "R" {
		t.Errorf("a named test with another verdict: tests %+v, record %+v", up.Tests, rec)
	}
	_, rec = upgraded(t, doc06([]Candidate{{ID: "C1", Standing: StandingUntested}}, Test{ID: "T1", Observation: "o", Results: []TestResult{{Candidate: "C1", Result: CandidateSupported}}}))
	if rec.StandingsDiffering != 1 {
		t.Errorf("untested beside a supported result: %+v", rec)
	}
	_, rec = upgraded(t, doc06([]Candidate{{ID: "C1", Standing: StandingUntested}, {ID: "C2"}}))
	if rec.StandingsDiffering != 0 {
		t.Errorf("a standing the tests bear out, and none stated: %+v", rec)
	}
	_, rec = upgraded(t, doc06([]Candidate{{ID: "C1", TestedBy: []string{"T1", "T2"}}}))
	if rec.TestedByDropped != 2 {
		t.Errorf("tested_by: %+v", rec)
	}
	for name, c := range map[string]struct {
		basis Basis
		tests []Test
		want  int
	}{
		"decided, no outcome":    {BasisDecidedByTest, nil, 1},
		"contradicted, none":     {BasisContradicted, nil, 1},
		"decided, consistent":    {BasisDecidedByTest, []Test{{ID: "T1", Observation: "o", Results: []TestResult{{Candidate: "C1", Result: CandidateSupported}}}}, 0},
		"contradicted, grounded": {BasisContradicted, []Test{{ID: "T1", Observation: "o", Results: []TestResult{{Candidate: "C1", Result: CandidateEliminated}}}}, 0},
		"unconfirmed, none":      {BasisUnconfirmed, nil, 0},
	} {
		d := doc06([]Candidate{{ID: "C1"}}, c.tests...)
		d.Conclusion = &Conclusion{State: ConclusionCause, Basis: c.basis, Candidate: "C1"}
		up, rec := upgraded(t, d)
		if rec.BasesWithoutOutcome != c.want || up.Conclusion.Basis == Basis07Unknown {
			t.Errorf("%s: basis %s, record %+v", name, up.Conclusion.Basis, rec)
		}
	}
}

// A test a candidate names survives an empty between, so its observation and look are kept and
// its id is not reused; one still evaluating nothing goes after the eliminations.
func TestUpgradeKeepsANamedTest(t *testing.T) {
	look := Locator{Kind: LocatorQuery, Ref: "q", Description: "d"}
	up, rec := upgraded(t, doc06([]Candidate{{ID: "C1", RuledOut: &RuledOut{By: "T1", Reason: "r"}}}, Test{ID: "T1", Observation: "seen", Look: &look, Evidence: []string{"E1"}}))
	if len(up.Tests) != 1 || up.Tests[0].Observation != "seen" || up.Tests[0].Query == nil || up.Tests[0].Evaluates[0] != "C1" || up.Tests[0].Outcomes[0].Reason != "r" || rec.TestsDropped != 0 || rec.TestsAdded != 0 {
		t.Errorf("tests %+v, record %+v", up.Tests, rec)
	}
	up, rec = upgraded(t, doc06([]Candidate{{ID: "C1", RuledOut: &RuledOut{By: "T1", Reason: "r"}}}, Test{ID: "T1", Observation: "first"}, Test{ID: "T1", Observation: "second"}))
	if len(up.Tests) != 1 || up.Tests[0].Observation != "first" || rec.TestsDropped != 1 {
		t.Errorf("a duplicate left empty: tests %+v, record %+v", up.Tests, rec)
	}
}

// The upgrade never raises a level past what 0.7.0 stopped asking for.
func TestUpgradeDoesNotRaiseALevel(t *testing.T) {
	d := Document{Candidates: []Candidate{}, Evidence: []Evidence{}, Claims: []Claim{}, Absences: []Absence{}, Tests: []Test{}, Members: []Member{},
		Conclusion: &Conclusion{State: ConclusionNone, Verified: VerificationChecked, RestsOn: []string{}}}
	up, _ := upgraded(t, d)
	if d.Level() != LevelAnswer || up.Level() != LevelAnswer || up.Artifacts != nil {
		t.Errorf("level %s became %s, artifacts %v", d.Level(), up.Level(), up.Artifacts)
	}
	d.Coverage = []Coverage{}
	up, _ = upgraded(t, d)
	if d.Level() != LevelInvestigated || up.Level() != LevelInvestigated {
		t.Errorf("stated empty coverage: %s became %s", d.Level(), up.Level())
	}
	// Standing is the one thing 0.7.0 stopped asking for, so its lack alone may rise.
	d.Candidates = []Candidate{{ID: "C1"}}
	up, _ = upgraded(t, d)
	if d.Level() != LevelEvidenced || up.Level() != LevelInvestigated || raisedPastStanding(d, up) {
		t.Errorf("an unstated standing: %s became %s", d.Level(), up.Level())
	}
	base := func() Document {
		return Document{Candidates: []Candidate{}, Evidence: []Evidence{}, Claims: []Claim{}, Absences: []Absence{}, Tests: []Test{}, Coverage: []Coverage{},
			Conclusion: &Conclusion{State: ConclusionNone, Verified: VerificationChecked, RestsOn: []string{}}}
	}
	for name, c := range map[string]struct {
		edit func(*Document)
		want Level
		path string
	}{
		"added tests, none stated": {func(d *Document) {
			d.Tests = nil
			d.Candidates = []Candidate{{ID: "C1", Standing: StandingRefuted}}
		}, LevelEvidenced, "tests"},
		"an answer of unknown state": {func(d *Document) { d.Answers = []Answer{{Ask: "q"}} }, LevelNone, "answers[0].state"},
		"a carried lack below a stated one": {func(d *Document) {
			d.Answers, d.Evidence = []Answer{{Ask: "q"}}, nil
		}, LevelNone, "answers[0].state"},
		"a locator of no known kind": {func(d *Document) {
			d.Evidence = []Evidence{{ID: "E1", At: Locator{Ref: "r"}, QuoteState: QuoteNotHeld}}
		}, LevelAnswer, "evidence[0].at.kind"},
	} {
		d := base()
		c.edit(&d)
		up, _ := upgraded(t, d)
		if d.Level() != c.want || up.Level() != c.want {
			t.Errorf("%s: level %s became %s, want %s", name, d.Level(), up.Level(), c.want)
		}
		if l := up.Lacks(LevelInvestigated); len(l) == 0 || l[0].Path != c.path {
			t.Errorf("%s: lacks %+v, want %s first", name, l, c.path)
		}
	}
	d = base()
	d.Answers = []Answer{{Ask: "q"}}
	up, _ = upgraded(t, d)
	if l := up.Lacks(LevelAnswer); len(l) != 1 || !l[0].OfAnswers() || l[0].Note == "" || !strings.Contains(l[0].Takes(), "stated") {
		t.Errorf("a dropped answer's lack: %+v", l)
	}
	// A stated empty list stays stated.
	d = base()
	d.Candidates = []Candidate{{ID: "C1", Standing: StandingRefuted}}
	up, _ = upgraded(t, d)
	if up.Level() != LevelInvestigated {
		t.Errorf("stated empty tests: %s", up.Level())
	}
	// Encoded and read back, an upgrade reads by what its file holds.
	d = base()
	d.Tests = nil
	d.Candidates = []Candidate{{ID: "C1", Standing: StandingRefuted}}
	up, _ = upgraded(t, d)
	back, err := DecodeStrict07(bytes.NewReader(encode(t, up)))
	if err != nil || up.Level() != LevelEvidenced || back.Level() != LevelInvestigated {
		t.Errorf("in memory %s, read back %s: %v", up.Level(), back.Level(), err)
	}
	if up.Extensions[UpgradeExtensionKey] != nil {
		t.Errorf("the lack reached the file: %s", up.Extensions[UpgradeExtensionKey])
	}
}

// A word this reader does not know meets no level that asks for it, and no extension moves a level.
func TestLevel07ReadsWhatIsStated(t *testing.T) {
	for name, c := range map[string]struct {
		edit func(map[string]any)
		want Level
	}{
		"a coverage state of a future word": {func(m map[string]any) {
			obj(at(m, "artifacts", 0, "coverage"))["state"] = "a_future_word"
		}, LevelAnswer},
		"a verdict of a future word": {func(m map[string]any) {
			obj(at(m, "tests", 0, "outcomes", 0))["verdict"] = "a_future_word"
		}, LevelEvidenced},
		"an extension claiming a list unstated": {func(m map[string]any) {
			m["extensions"] = map[string]any{UpgradeExtensionKey: map[string]any{"unstated": []any{"tests"}}}
		}, LevelInvestigated},
	} {
		d, err := DecodeLenient07(bytes.NewReader(editJSON(t, encode(t, valid07()), c.edit)))
		if err != nil {
			t.Fatal(err)
		}
		if got := d.Level(); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}

// An elimination names only a test the document stated: one the upgrade added for another
// candidate may hold that id by chance, and in either candidate order nothing attaches to it.
func TestUpgradeNamesOnlyStatedTests(t *testing.T) {
	refuted := Candidate{ID: "C1", Standing: StandingRefuted, RuledOut: &RuledOut{Reason: "r1"}}
	named := Candidate{ID: "C2", RuledOut: &RuledOut{By: "T1", Reason: "r2"}}
	for name, candidates := range map[string][]Candidate{"refuted first": {refuted, named}, "named first": {named, refuted}} {
		up, rec := upgraded(t, doc06(candidates))
		if len(up.Tests) != 2 || rec.TestsAdded != 2 || rec.OutcomesAdded != 0 {
			t.Fatalf("%s: tests %+v, record %+v", name, up.Tests, rec)
		}
		for _, test := range up.Tests {
			if len(test.Outcomes) != 1 || test.Observation != test.Outcomes[0].Reason {
				t.Errorf("%s: a test holds another candidate's outcome: %+v", name, test)
			}
		}
	}
}

// An entry of unknown state states nothing of its member, so it invents no artifact.
func TestUpgradeUnknownCoverageInventsNoArtifact(t *testing.T) {
	up, rec := upgraded(t, Document{Members: []Member{{ID: "m1"}}, Coverage: []Coverage{{Member: "m1", State: CoverageComplete}, {Member: "ghost"}}})
	if len(up.Artifacts) != 1 || rec.ArtifactsAdded != 0 || rec.CoverageDropped != 1 {
		t.Errorf("artifacts %+v, record %+v", up.Artifacts, rec)
	}
}

// A claim stating no evidence list becomes one citing none, which is a fill.
func TestUpgradeCountsAFilledClaimEvidence(t *testing.T) {
	_, rec := upgraded(t, Document{Claims: []Claim{{ID: "K1"}, {ID: "K2", Evidence: []string{}}}})
	if rec.ClaimEvidenceFilled != 1 {
		t.Errorf("record %+v", rec)
	}
}

// A producer's own value under the upgrade key is dropped and counted, so a kept locator is only
// ever Upgrade's.
func TestUpgradeOwnsItsExtensionKey(t *testing.T) {
	forged := Extensions{UpgradeExtensionKey: json.RawMessage(`{"kind":"lines","ref":"r","start":1,"end":1}`)}
	up, rec := upgraded(t, Document{Evidence: []Evidence{{ID: "E1", At: Locator{Kind: LocatorDerived, Ref: "d", Extensions: forged}, QuoteState: QuoteNotHeld}}, Extensions: forged})
	if orig, ok := rec.OriginalLocator(up.Evidence[0].At.Derived.Extensions); ok {
		t.Errorf("a forged key read as kept: %+v", orig)
	}
	if rec.ExtensionKeysDropped != 2 || up.Extensions[UpgradeExtensionKey] != nil {
		t.Errorf("record %+v, extensions %v", rec, up.Extensions)
	}
	up, rec = upgraded(t, Document{Evidence: []Evidence{{ID: "E1", At: Locator{Kind: LocatorLines, Ref: "r", Extensions: forged}, QuoteState: QuoteNotHeld}}})
	if orig, ok := rec.OriginalLocator(up.Evidence[0].At.Derived.Extensions); !ok || orig.Kind != LocatorLines || orig.Start != 0 || rec.ExtensionKeysDropped != 1 {
		t.Errorf("a positional arm over a forged key: %+v, record %+v", orig, rec)
	}
}

// Every filled word is counted at the arm that fills it, and a mapping is not a fill.
func TestUpgradeCountsEveryFill(t *testing.T) {
	d := doc06([]Candidate{{ID: "C1", Standing: StandingRefuted}}, Test{ID: "T1", Observation: "o", Results: []TestResult{{Candidate: "C2"}, {Candidate: "C3", Result: CandidateUntested}}, Look: &Locator{Kind: LocatorQuery, Ref: "q"}})
	d.Fixes = []Fix{{Target: &FixTarget{}}}
	up, rec := upgraded(t, d)
	if rec.ResultsFilled != 1 || rec.RefutedReasonsFilled != 1 || rec.FixKindsFilled != 1 || rec.ChangeKindsFilled != 1 || rec.ScopesFilled != 1 {
		t.Errorf("record %+v", rec)
	}
	if up.Tests[0].Outcomes[1].Verdict != VerdictInconclusive {
		t.Errorf("outcomes %+v", up.Tests[0].Outcomes)
	}
	_, rec = upgraded(t, Document{Absences: []Absence{{ID: "A1", Look: Locator{Kind: LocatorQuery, Ref: "q", Scope: QueryScopeRead}}}})
	if rec.ScopesFilled != 0 {
		t.Errorf("a stated read scope: %+v", rec)
	}
}

// Reasons are counted where filled, so a producer's reason that happens to read as the filler is
// no fill, and a filled one a ruling replaces is none either.
func TestUpgradeCountsFilledReasonsExactly(t *testing.T) {
	eliminatedBy := func(reason string) Document {
		return doc06([]Candidate{{ID: "C1", RuledOut: &RuledOut{By: "T1", Reason: reason}}}, Test{ID: "T1", Observation: "o", Results: []TestResult{{Candidate: "C1", Result: CandidateEliminated}}})
	}
	for name, c := range map[string]struct {
		reason string
		want   int
	}{"none stated": {"", 1}, "a producer's": {"r", 0}, "the filler's own words": {upgradedEliminatedReason, 0}} {
		if _, rec := upgraded(t, eliminatedBy(c.reason)); rec.ReasonsFilled != c.want {
			t.Errorf("%s: %+v", name, rec)
		}
	}
}

// Counts are of what reached the document: an answer, hypothesis or conclusion left out adds
// nothing for its children, and a conclusion's text is kept at the root.
func TestUpgradeCountsOnlyWhatItCarries(t *testing.T) {
	bad := Extensions{"not reverse dns": json.RawMessage(`1`)}
	_, rec := upgraded(t, Document{Answers: []Answer{{Ask: "q", Extensions: bad}}, MemberResults: []MemberHypothesis{{Member: "m", Extensions: bad}}})
	if rec.ExtensionKeysDropped != 0 || rec.AnswersDropped != 1 || rec.HypothesesDropped != 1 {
		t.Errorf("record %+v", rec)
	}
	up, rec := upgraded(t, Document{Members: []Member{{ID: "m1"}}, Conclusion: &Conclusion{Statement: "it broke", Candidate: "C1", RestsOn: []string{"F1"}, Locus: []LocusStep{{}, {Level: 1, Value: "v"}}, Chain: []ChainStep{{ID: "S1", Order: 1, Claim: "c"}}, ReportedAt: []LocusStep{}, Extensions: bad}})
	if up.Conclusion != nil || rec.ConclusionsDropped != 1 || rec.LocusStepsDropped != 0 || rec.ProvenanceFilled != 0 || rec.ExtensionKeysDropped != 0 {
		t.Fatalf("conclusion %+v, record %+v", up.Conclusion, rec)
	}
	var kept struct {
		Conclusion struct {
			State     *string  `json:"state"`
			Statement string   `json:"statement"`
			Candidate string   `json:"candidate"`
			RestsOn   []string `json:"rests_on"`
			Chain     []struct {
				Claim string `json:"claim"`
			} `json:"chain"`
		} `json:"conclusion"`
	}
	if err := json.Unmarshal(up.Extensions[UpgradeExtensionKey], &kept); err != nil {
		t.Fatalf("%v: %s", err, up.Extensions[UpgradeExtensionKey])
	}
	c := kept.Conclusion
	if c.State != nil || c.Statement != "it broke" || c.Candidate != "C1" || len(c.RestsOn) != 1 || c.Chain[0].Claim != "c" {
		t.Errorf("kept %s", up.Extensions[UpgradeExtensionKey])
	}
}

// An omission is filled in a one-member document, never in a multi-member one, and never on a kind
// that does not point into a member.
func TestUpgradeFillsOmittedMembers(t *testing.T) {
	one, rec := upgraded(t, upgradeFixture(t, "v020.json"))
	if one.Evidence[0].At.Lines.Artifact != "m1" || one.Evidence[1].At.Derived.Artifact != "m1" || one.Tests[0].Query.Artifact != "m1" || rec.ArtifactsFilled != 3 {
		t.Errorf("one member: %+v, record %+v", one.Evidence, rec)
	}
	if one.Evidence[2].At.Derived == nil || one.Evidence[2].At.Derived.Artifact != "" {
		t.Errorf("a source locator gained an artifact: %+v", one.Evidence[2].At)
	}
	two, _ := upgraded(t, upgradeFixture(t, "v040.json"))
	if two.Evidence[2].At.Web.Artifact != "" || two.Evidence[3].At.Computed.Artifact != "" {
		t.Errorf("two members: %+v", two.Evidence)
	}
	if a := two.Evidence[1].At.Region; a == nil || a.Artifact != "m2" || a.Address != "0x1000" || a.Length != 64 {
		t.Errorf("a stated region was not carried: %+v", a)
	}
}

// Each way a locator is not held as written counts once toward LocatorsNotHeld, and a filled
// artifact, which 0.7.0 holds, does not.
func TestLocatorsNotHeld(t *testing.T) {
	if n := (UpgradeRecord{ArtifactsFilled: 3}).LocatorsNotHeld(); n != 0 {
		t.Errorf("a filled artifact counts %d", n)
	}
	for name, r := range map[string]UpgradeRecord{
		"derived": {LocatorsDerived: 1}, "unknown kind": {LocatorsUnknownKind: 1}, "fields kept": {LocatorFieldsKept: 1},
		"look converted": {LooksConverted: 1}, "look result kept": {LookResultsKept: 1},
	} {
		if n := r.LocatorsNotHeld(); n != 1 {
			t.Errorf("%s counts %d", name, n)
		}
	}
}

// A locator that does not state what its kind requires is derived, and keeps what it did state.
func TestUpgradeKeepsAnUnstatableLocator(t *testing.T) {
	four, rec := upgraded(t, upgradeFixture(t, "v040.json"))
	d := four.Evidence[0].At.Derived
	if d == nil || d.Ref != "File 1:7" || rec.LocatorsDerived != 1 {
		t.Fatalf("a lines locator with no end: %+v, record %+v", four.Evidence[0].At, rec)
	}
	orig, ok := rec.OriginalLocator(d.Extensions)
	if !ok || orig.Kind != LocatorLines || orig.Start != 7 {
		t.Errorf("kept %+v, %t", orig, ok)
	}
	if four.Tests[0].Query == nil || rec.LooksConverted != 1 {
		t.Fatalf("a test's lines look: %+v, record %+v", four.Tests[0], rec)
	}
	if orig, ok := rec.OriginalLocator(four.Tests[0].Query.Extensions); !ok || orig.Start != 3 {
		t.Errorf("the look kept %+v, %t", orig, ok)
	}
	six, _ := upgraded(t, upgradeFixture(t, "v060.json"))
	if six.Evidence[0].At.Derived == nil || six.Evidence[1].At.Record == nil || six.Evidence[1].At.Record.Record != 9 {
		t.Errorf("0.6.0: %+v", six.Evidence)
	}
	if _, ok := rec.OriginalLocator(nil); ok {
		t.Error("nothing kept read as kept")
	}
}

// Whatever a lenient reader can decode, the upgrade writes a strict document: this one states
// every word as unknown and every structure out of place.
func TestUpgradeIsTotalOverAHostileDocument(t *testing.T) {
	bad := Extensions{"not reverse dns": json.RawMessage(`1`), "com.example.ok": json.RawMessage(`1`)}
	d := Document{
		Producer:   Producer{Extensions: bad},
		Question:   &Question{Asks: []Ask{{ID: "q"}}, Extensions: bad},
		Members:    []Member{{ID: "m1"}, {ID: "m1"}},
		Coverage:   []Coverage{{Member: "m1"}, {Member: "m1", State: CoverageComplete}, {Member: "m1", State: CoverageNotRead, Stops: []string{"x"}}, {Member: "ghost", State: CoverageComplete}},
		Conclusion: &Conclusion{State: ConclusionNoFault, ReportedAt: []LocusStep{}, Locus: []LocusStep{{}}, Chain: []ChainStep{{Order: 9, Role: ChainRoot}, {Order: 9, Role: ChainRoot}}},
		Candidates: []Candidate{{ID: "C1", Standing: StandingRefuted}, {ID: "C2", RuledOut: &RuledOut{By: "T9"}}},
		Tests:      []Test{{ID: "T1"}, {ID: "T2", Results: []TestResult{{Candidate: "C9"}}, Look: &Locator{}}},
		Answers:    []Answer{{Ask: "q"}, {Ask: "q", State: AnswerNotApplicable, Basis: AnswerBasisPrinted}, {Ask: "q", State: AnswerStated}},
		Claims:     []Claim{{ID: "K"}},
		Evidence: []Evidence{
			{At: Locator{}}, {At: Locator{Kind: LocatorLines, End: 5, Start: 9}}, {At: Locator{Kind: LocatorRegion, Address: "12", Length: 1, Space: AddressSpaceVirtual}},
			{At: Locator{Kind: LocatorSource, Start: 1, End: 1}}, {At: Locator{Kind: LocatorWeb}}, {At: Locator{Kind: LocatorRecord}},
			{At: Locator{Kind: LocatorQuery}, Quote: "q"}, {At: Locator{Kind: LocatorDerived, Extensions: bad}},
		},
		Absences:      []Absence{{Look: Locator{}}},
		MemberResults: []MemberHypothesis{{Member: "m1"}},
		Fixes:         []Fix{{At: &Locator{}, Target: &FixTarget{Locus: []LocusStep{{}}}, Upstream: []UpstreamChange{{Ref: "nope"}, {Kind: UpstreamCommit, Ref: "nope"}}}},
		Extensions:    bad,
	}
	up, rec := upgraded(t, d)
	if up.Conclusion == nil || rec.ChainsRepaired != 1 || rec.ReportedAtDropped != 1 || rec.CoverageMerged != 1 || rec.CoverageDropped != 1 || rec.ArtifactsAdded != 1 || rec.TestsDropped != 1 || rec.UpstreamDropped != 2 || rec.AnswersDropped != 1 || rec.HypothesesDropped != 1 || rec.DisclosureFilled != 1 {
		t.Errorf("record %+v", rec)
	}
	if c := up.Artifacts[0].Coverage; c == nil || c.State != CoverageState07Partial || len(c.Unexamined) != 1 {
		t.Errorf("merged coverage %+v", c)
	}
	if _, ok := up.Extensions["not reverse dns"]; ok || up.Extensions["com.example.ok"] == nil {
		t.Errorf("extensions %v", up.Extensions)
	}
	if up, _ := upgraded(t, Document{Conclusion: &Conclusion{}}); up.Conclusion != nil {
		t.Errorf("a conclusion of unknown state read as %+v", up.Conclusion)
	}
}

// A nil list stays not stated and an empty one stays stated.
func TestUpgradeKeepsAbsentAndEmptyApart(t *testing.T) {
	up, _ := upgraded(t, Document{Claims: []Claim{}})
	if up.Claims == nil || up.Evidence != nil || up.Artifacts != nil || up.Tests != nil {
		t.Errorf("claims %v, evidence %v, artifacts %v, tests %v", up.Claims, up.Evidence, up.Artifacts, up.Tests)
	}
	up, _ = upgraded(t, Document{Coverage: []Coverage{}})
	if up.Artifacts == nil {
		t.Error("a stated empty coverage read as no artifacts stated")
	}
	up, _ = upgraded(t, Document{Members: []Member{}})
	if up.Artifacts != nil {
		t.Error("an empty members list with no coverage read as artifacts stated")
	}
}

// Upgrade does not change its input.
func TestUpgradeLeavesItsInput(t *testing.T) {
	d := upgradeFixture(t, "v020.json")
	before, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	Upgrade(d)
	after, _ := json.Marshal(d)
	if !bytes.Equal(before, after) {
		t.Error("the input changed")
	}
}

func TestLevel07(t *testing.T) {
	for name, c := range map[string]struct {
		edit func(*Document07)
		want Level
	}{
		"complete":                 {func(*Document07) {}, LevelInvestigated},
		"no tests":                 {func(d *Document07) { d.Tests = nil }, LevelEvidenced},
		"no basis on a cause":      {func(d *Document07) { d.Conclusion.Basis = Basis07Unknown }, LevelEvidenced},
		"an artifact no coverage":  {func(d *Document07) { d.Artifacts[0].Coverage = nil }, LevelAnswer},
		"no artifacts":             {func(d *Document07) { d.Artifacts = nil }, LevelAnswer},
		"an unknown locator":       {func(d *Document07) { d.Evidence[0].At = Locator07{} }, LevelAnswer},
		"no candidates":            {func(d *Document07) { d.Candidates = nil }, LevelNone},
		"a subquestion unanswered": {func(d *Document07) { d.Answers = nil }, LevelNone},
	} {
		d := valid07()
		c.edit(&d)
		if got := d.Level(); got != c.want {
			t.Errorf("%s: %s, want %s (lacks %+v)", name, got, c.want, d.Lacks(LevelInvestigated))
		}
	}
	d := valid07()
	d.Artifacts = nil
	if l := d.Lacks(LevelEvidenced); len(l) != 1 || l[0].Path != "artifacts" || l[0].Takes() != "a list, where [] states none" {
		t.Errorf("lacks %+v", l)
	}
	d = valid07()
	d.Answers = nil
	if l := d.Lacks(LevelAnswer); len(l) != 1 || !strings.Contains(l[0].Note, "subquestion") || strings.Contains(l[0].Note, " ask ") {
		t.Errorf("an unanswered subquestion's note: %+v", l)
	}
	d = valid07()
	d.Evidence[0].At = Locator07{}
	if l := d.Lacks(LevelEvidenced); len(l) != 1 || !strings.Contains(l[0].Takes(), "lines") {
		t.Errorf("a locator's kind takes %q", l[0].Takes())
	}
}

// A kind's const is written whatever the writer left the field as.
func TestKindConstIsAlwaysWritten(t *testing.T) {
	b, err := json.Marshal(LinesLocator{Ref: "r", Start: 1, End: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(b), `{"kind":"lines"`) {
		t.Errorf("%s", b)
	}
}
