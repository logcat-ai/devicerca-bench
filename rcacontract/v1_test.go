package rcacontract

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

// The committed 1.0 schema is the generator's output at SpecVersion1. Regenerate with
// go test . -run TestCommittedSchema1IsGenerated -update.
func TestCommittedSchema1IsGenerated(t *testing.T) {
	got, err := GenerateSchema1()
	if err != nil {
		t.Fatal(err)
	}
	if *updateSchema {
		if err := os.WriteFile("report-1.0.schema.json", got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !bytes.Equal(got, Schema1()) {
		t.Error("report-1.0.schema.json is not what the Go types generate; regenerate it with -update")
	}
	var parsed map[string]any
	if err := json.Unmarshal(got, &parsed); err != nil {
		t.Fatalf("schema is not JSON: %v", err)
	}
	if parsed["$id"] != SchemaID1 || parsed["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Errorf("schema identifies itself as %v under %v", parsed["$id"], parsed["$schema"])
	}
	if bytes.Contains(got, []byte("urn:rca-report:schema:0")) {
		t.Error("1.0 schema must not accept retired 0.x urn:rca-report:schema:0")
	}
	if !bytes.Contains(got, []byte("non-null dangling pointer")) || !bytes.Contains(got, []byte("returned null, or cleared to null")) {
		t.Error("1.0 schema missing null_dereference / use_after_free description clarification")
	}
}

func TestSchema1DigestIsPinned(t *testing.T) {
	if got := digestOf(Schema1()); got != SchemaDigest1() {
		t.Errorf("report-1.0.schema.json digests to %s, and the pin is %s", got, SchemaDigest1())
	}
}

func TestDecode1StrictAndLenient(t *testing.T) {
	t.Parallel()
	base := func(spec, schema, extra string) string {
		return `{
			"$schema": "` + schema + `",
			"spec_version": "` + spec + `",
			"producer": { "name": "test" },
			"disclosure": "full",
			"artifacts": [{ "id": "a1", "label": "log", "coverage": { "state": "complete" } }],
			"conclusion": { "state": "no_fault", "verification": "checked", "rests_on": [] },
			"candidates": [],
			"evidence": [],
			"claims": [],
			"absences": []` + extra + `
		}`
	}

	// Valid 1.0.0 non-cause report without tests reaches Level 3 (Investigated).
	d, err := DecodeStrict1(strings.NewReader(base(SpecVersion1, SchemaID1, "")))
	if err != nil {
		t.Fatalf("valid 1.0.0 non-cause document refused: %v", err)
	}
	if got := Level1(d); got != LevelInvestigated {
		t.Errorf("non-cause 1.0.0 doc without tests: Level1 = %s, want %s (lacks: %+v)", got, LevelInvestigated, Lacks1(d, LevelInvestigated))
	}
	// Historical 0.7 Level() still requires tests for non-cause docs (untouched behavior).
	if got := d.Level(); got != LevelEvidenced {
		t.Errorf("0.7 Level() on doc without tests = %s, want %s", got, LevelEvidenced)
	}

	// Cause conclusion at 1.0.0 without tests stays at Level 2 (Evidenced).
	causeDoc := `{
		"$schema": "` + SchemaID1 + `",
		"spec_version": "1.0.0",
		"producer": { "name": "test" },
		"disclosure": "full",
		"artifacts": [{ "id": "a1", "label": "log", "coverage": { "state": "complete" } }],
		"conclusion": { "state": "cause", "basis": "test_decided", "verification": "checked", "rests_on": [] },
		"candidates": [{ "id": "C1", "rank": 1, "hypothesis": "h" }],
		"evidence": [],
		"claims": [],
		"absences": []
	}`
	cd, err := DecodeStrict1(strings.NewReader(causeDoc))
	if err != nil {
		t.Fatalf("valid 1.0.0 cause document refused: %v", err)
	}
	if got := Level1(cd); got != LevelEvidenced {
		t.Errorf("cause 1.0.0 doc without tests: Level1 = %s, want %s", got, LevelEvidenced)
	}
	if lacks := Lacks1(cd, LevelInvestigated); len(lacks) != 1 || lacks[0].Path != "tests" {
		t.Errorf("cause 1.0.0 doc without tests: Lacks1 = %+v, want [tests]", lacks)
	}

	// Rule 2.4: both 0.7.1 and 2.0.0 are refused in BOTH strict and lenient modes.
	for _, tc := range []struct {
		spec, schema string
	}{
		{"0.7.1", SchemaID},
		{"2.0.0", "https://rcafile.org/schema/2/rcafile.schema.json"},
	} {
		raw := base(tc.spec, tc.schema, "")
		var ve *VersionError1
		if _, err := DecodeStrict1(strings.NewReader(raw)); !errors.As(err, &ve) || !ve.VersionRefused {
			t.Errorf("DecodeStrict1(%s): err = %v, want *VersionError1 with VersionRefused", tc.spec, err)
		}
		if _, err := DecodeLenient1(strings.NewReader(raw)); !errors.As(err, &ve) || !ve.VersionRefused {
			t.Errorf("DecodeLenient1(%s): err = %v, want *VersionError1 with VersionRefused", tc.spec, err)
		}
	}

	// Wrong $schema alone (including retired urn:rca-report:schema:0) sets SchemaRefused without VersionRefused.
	for _, badSchema := range []string{SchemaID, "urn:rca-report:schema:0", "https://example.invalid/schema.json"} {
		raw := base(SpecVersion1, badSchema, "")
		var ve *VersionError1
		if _, err := DecodeStrict1(strings.NewReader(raw)); !errors.As(err, &ve) || ve.VersionRefused || !ve.SchemaRefused {
			t.Errorf("DecodeStrict1(schema=%s): err = %v (ve=%+v), want SchemaRefused only", badSchema, err, ve)
		}
		if _, err := DecodeLenient1(strings.NewReader(raw)); err != nil {
			t.Errorf("DecodeLenient1(schema=%s) refused: %v", badSchema, err)
		}
	}

	// Newer minor 1.1.0 is refused strictly, accepted leniently.
	newer := base("1.1.0", SchemaID1, `, "future_field": true`)
	if _, err := DecodeStrict1(strings.NewReader(newer)); err == nil {
		t.Error("DecodeStrict1(1.1.0 + unknown key) accepted, want refusal")
	}
	if _, err := DecodeLenient1(strings.NewReader(newer)); err != nil {
		t.Errorf("DecodeLenient1(1.1.0 + unknown key) refused: %v", err)
	}

	// Trailing JSON tokens return ErrTrailingJSON (strict) or a JSON syntax/trailing error (lenient).
	trailing := base(SpecVersion1, SchemaID1, "") + " {}"
	if _, err := DecodeStrict1(strings.NewReader(trailing)); !errors.Is(err, ErrTrailingJSON) {
		t.Errorf("DecodeStrict1(trailing) = %v, want ErrTrailingJSON", err)
	}
	var syn *json.SyntaxError
	if _, err := DecodeLenient1(strings.NewReader(trailing)); !errors.Is(err, ErrTrailingJSON) && !errors.As(err, &syn) {
		t.Errorf("DecodeLenient1(trailing) = %v, want ErrTrailingJSON or *json.SyntaxError", err)
	}

	// UpgradeTo1 stamps 1.0.0 schema and version.
	d07 := d
	d07.Schema, d07.SpecVersion = SchemaID, SpecVersion07
	up := UpgradeTo1(d07)
	if up.Schema != SchemaID1 || up.SpecVersion != SpecVersion1 {
		t.Errorf("UpgradeTo1: got (%q, %q), want (%q, %q)", up.Schema, up.SpecVersion, SchemaID1, SpecVersion1)
	}

	// AllLevels returns 1..3 in ascending order.
	if got := AllLevels(); !slices.Equal(got, []Level{LevelAnswer, LevelEvidenced, LevelInvestigated}) {
		t.Errorf("AllLevels() = %v", got)
	}

	// Non-cause states undetermined and none also reach Level 3 without tests.
	for _, state := range []string{"undetermined", "none"} {
		raw := strings.Replace(base(SpecVersion1, SchemaID1, ""), `"no_fault"`, `"`+state+`"`, 1)
		doc, err := DecodeStrict1(strings.NewReader(raw))
		if err != nil {
			t.Fatalf("valid 1.0.0 %s document refused: %v", state, err)
		}
		if got := Level1(doc); got != LevelInvestigated {
			t.Errorf("%s 1.0.0 doc without tests: Level1 = %s, want %s", state, got, LevelInvestigated)
		}
	}

	// candidates conclusion without tests stays at Level 2 (requires tests).
	candDoc := strings.Replace(causeDoc, `"state": "cause"`, `"state": "candidates"`, 1)
	if doc, err := DecodeStrict1(strings.NewReader(candDoc)); err != nil {
		t.Fatalf("valid 1.0.0 candidates document refused: %v", err)
	} else if got := Level1(doc); got != LevelEvidenced {
		t.Errorf("candidates 1.0.0 doc without tests: Level1 = %s, want %s", got, LevelEvidenced)
	}

	// no_fault with tests carrying an unknown verdict stays at Level 2 (verdicts are still graded when tests are present).
	noFaultBadVerdict := base(SpecVersion1, SchemaID1, `, "tests": [{ "id": "T1", "evaluates": [], "observation": "o", "outcomes": [{ "candidate": "C1", "verdict": "future_verdict" }] }]`)
	if doc, err := DecodeLenient1(strings.NewReader(noFaultBadVerdict)); err != nil {
		t.Fatalf("DecodeLenient1(no_fault + unknown verdict) refused: %v", err)
	} else if got := Level1(doc); got != LevelEvidenced {
		t.Errorf("no_fault with unknown test verdict: Level1 = %s, want %s", got, LevelEvidenced)
	}

	// Newer minor 1.1.0 even without unknown keys is refused strictly with VersionRefused and accepted leniently.
	newerClean := base("1.1.0", SchemaID1, "")
	var veNewer *VersionError1
	if _, err := DecodeStrict1(strings.NewReader(newerClean)); !errors.As(err, &veNewer) || !veNewer.VersionRefused {
		t.Errorf("DecodeStrict1(1.1.0 clean): err = %v, want *VersionError1 with VersionRefused", err)
	}
	if _, err := DecodeLenient1(strings.NewReader(newerClean)); err != nil {
		t.Errorf("DecodeLenient1(1.1.0 clean) refused: %v", err)
	}
}
