package rcacontract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A word a later minor added is a word this version writes, so a document
// stating that minor or later carries it; one stating an earlier minor is
// refused it strictly, as a key a since tag adds is, and read leniently.
func TestAWordIsDefinedFromTheMinorThatAddedIt(t *testing.T) {
	raw := string(fixture(t, "v040-additions"))
	for _, s := range []string{`"spec_version": "0.4.0"`, `"mechanism": "unclassified"`} {
		if !strings.Contains(raw, s) {
			t.Fatalf("the fixture no longer spells %s as this test edits it", s)
		}
	}
	for word, minor := range map[string]int{"pointer_provenance_violation": 5, "binary_interface_mismatch": 5, "expensive_work_on_critical_path": 6, "type_mismatch": 6} {
		added := strings.Replace(raw, `"mechanism": "unclassified"`, `"mechanism": "`+word+`"`, 1)
		at := strings.Replace(added, `"spec_version": "0.4.0"`, fmt.Sprintf(`"spec_version": "0.%d.0"`, minor), 1)
		before := strings.Replace(added, `"spec_version": "0.4.0"`, fmt.Sprintf(`"spec_version": "0.%d.0"`, minor-1), 1)
		d, err := DecodeStrict(strings.NewReader(at))
		if err != nil {
			t.Fatalf("a 0.%d.0 document carrying the 0.%d.0 word %s: %v", minor, minor, word, err)
		}
		if got := d.Conclusion.Mechanism.String(); got != word {
			t.Errorf("the word %s reads as %q", word, got)
		}
		refusal := fmt.Sprintf(`mechanism word "%s" is defined from 0.%d.0, and this document states 0.%d`, word, minor, minor-1)
		if _, err := DecodeStrict(strings.NewReader(before)); err == nil || !strings.Contains(err.Error(), refusal) {
			t.Errorf("a 0.%d.0 document carrying the 0.%d.0 word %s, strictly: %v", minor-1, minor, word, err)
		}
		if d, err := DecodeLenient(bytes.NewReader([]byte(before))); err != nil || d.Conclusion.Mechanism.String() != word {
			t.Errorf("a 0.%d.0 document carrying the 0.%d.0 word %s, leniently: %v, %v", minor-1, minor, word, d.Conclusion, err)
		}
	}
}

// A document carries a mechanism word from the minor that added it on; a word of the first minor
// at every version; and a version this reader does not read, or a word that is no mechanism,
// asserts no gap.
func TestADocumentCarriesAMechanismFromTheMinorThatAddedIt(t *testing.T) {
	for _, c := range []struct {
		spec, word string
		want       bool
	}{
		{"0.5.0", "expensive_work_on_critical_path", false}, {"0.6.0", "expensive_work_on_critical_path", true},
		{"0.7.2", "type_mismatch", true}, {"0.4.0", "binary_interface_mismatch", false}, {"0.5.0", "binary_interface_mismatch", true},
		{"0.1.0", "deadlock", true}, {"", "expensive_work_on_critical_path", true}, {"9.0.0", "type_mismatch", true},
		{"0.5.0", "not_a_mechanism", true},
		{"0.5.70000", "type_mismatch", false}, {"0.40000.0", "type_mismatch", true}, {"0.5.0-rc.1", "type_mismatch", false},
	} {
		if got := CarriesMechanism(c.spec, c.word); got != c.want {
			t.Errorf("a %q document carrying %s: %t, want %t", c.spec, c.word, got, c.want)
		}
	}
}

// A minor or patch too large to place is placed at the largest rather than read as no version: a
// 0.5 document with a huge patch is still before the 0.6.0 word type_mismatch and refused it
// strictly, and a huge minor follows every since.
func TestAVersionTooLargeToPlaceIsPlacedAtTheLargest(t *testing.T) {
	raw := string(fixture(t, "v040-additions"))
	added := strings.Replace(raw, `"mechanism": "unclassified"`, `"mechanism": "type_mismatch"`, 1)
	if added == raw {
		t.Fatal("the fixture no longer spells its mechanism as this test edits it")
	}
	at := func(v string) string {
		return strings.Replace(added, `"spec_version": "0.4.0"`, `"spec_version": "`+v+`"`, 1)
	}
	if _, err := DecodeStrict(strings.NewReader(at("0.5.70000"))); err == nil || !strings.Contains(err.Error(), `mechanism word "type_mismatch" is defined from 0.6.0`) {
		t.Errorf("a 0.5.70000 document carrying the 0.6.0 word type_mismatch, strictly: %v", err)
	}
	if got, ok := versionOrderMajor("0.40000.0", SpecMajor); !ok || got != versionAt(0x7fff, 0) || got <= versionAt(7, 0) {
		t.Errorf("0.40000.0 is placed at %s (%t), want the largest minor", versionNamed(got), ok)
	}
	if got, ok := versionOrderMajor("0.5.70000", SpecMajor); !ok || got != versionAt(5, 0xffff) || got >= versionAt(6, 0) {
		t.Errorf("0.5.70000 is placed at %s (%t), want 0.5 at its largest patch", versionNamed(got), ok)
	}
	// A number past int range is held as the largest too, never read as no version, which would
	// require and refuse no since-tagged key or word.
	const huge = "0.6.99999999999999999999"
	if got, ok := versionOrderMajor(huge, SpecMajor); !ok || got != versionAt(6, 0xffff) || got >= versionAt(7, 1) {
		t.Errorf("%s is placed at %s (%t), want 0.6 at its largest patch", huge, versionNamed(got), ok)
	}
	hugeAt := func(doc string) string {
		return strings.Replace(doc, `"spec_version": "0.4.0"`, `"spec_version": "`+huge+`"`, 1)
	}
	withPath := strings.Replace(raw, `"level": "process"`, `"level": "path"`, 1)
	if _, err := DecodeStrict(strings.NewReader(hugeAt(withPath))); err == nil || !strings.Contains(err.Error(), `locus_level word "path" is defined from 0.7.1`) {
		t.Errorf("a %s document carrying the 0.7.1 word path, strictly: %v", huge, err)
	}
	noProvenance := strings.Replace(raw, `, "provenance": "printed" }`, ` }`, 1)
	if noProvenance == raw {
		t.Fatal("the fixture no longer spells its locus provenance as this test edits it")
	}
	if _, err := DecodeStrict(strings.NewReader(hugeAt(noProvenance))); err == nil || !strings.Contains(err.Error(), `missing required key "provenance"`) {
		t.Errorf("a %s document missing a locus step's provenance, strictly: %v", huge, err)
	}
}

// Every word a since entry names is a word of its enum, added by a version after
// the first and no later than the latest version: a misspelt or future entry would
// otherwise gate nothing, silently.
func TestEverySinceNamesAWordOfItsEnum(t *testing.T) {
	latest, _ := versionOrderMajor(SpecVersion07, SpecMajor)
	for _, rt := range enumTypes(t) {
		voc := reflect.Zero(rt).Interface().(vocabularied).vocabulary()
		for word, since := range voc.since {
			if !voc.has(word) || since <= versionAt(1, 0) || since > latest {
				t.Errorf("%s: since names %q from %s; it must be a word this enum writes, added after 0.1.0 and by %s", voc.kind, word, versionNamed(since), SpecVersion07)
			}
		}
	}
}

// A word a patch added is defined from that patch: the locus level path, from 0.7.1, is carried
// strictly by a 0.7.1 document and refused in one stating 0.7.0 or any 0.x version, and neither the
// 0.6.0 schema nor 0.7.0's lists it. The upgrade of a 0.x document carries a path step it was given
// to 0.7.1, where it is defined, and drops nothing.
func TestAWordIsDefinedFromThePatchThatAddedIt(t *testing.T) {
	raw := string(fixture(t, "v040-additions"))
	const step = `"level": "process"`
	if !strings.Contains(raw, step) || !strings.Contains(raw, `"spec_version": "0.4.0"`) {
		t.Fatalf("the fixture no longer spells %s as this test edits it", step)
	}
	withPath := strings.Replace(raw, step, `"level": "path"`, 1)
	at := func(v string) string {
		return strings.Replace(withPath, `"spec_version": "0.4.0"`, `"spec_version": "`+v+`"`, 1)
	}
	for _, v := range []string{"0.6.0", "0.6.9"} {
		refusal := `locus_level word "path" is defined from 0.7.1, and this document states ` + v
		if _, err := DecodeStrict(strings.NewReader(at(v))); err == nil || !strings.Contains(err.Error(), refusal) {
			t.Errorf("a %s document carrying the 0.7.1 word path, strictly: %v", v, err)
		}
	}
	if CarriesLocusLevel(SpecVersion070, "path") || !CarriesLocusLevel(SpecVersion07, "path") || !CarriesLocusLevel(SpecVersion070, "process") {
		t.Errorf("CarriesLocusLevel: path at %s %t, at %s %t; process at %s %t", SpecVersion070, CarriesLocusLevel(SpecVersion070, "path"),
			SpecVersion07, CarriesLocusLevel(SpecVersion07, "path"), SpecVersion070, CarriesLocusLevel(SpecVersion070, "process"))
	}
	if bytes.Contains(Schema(), []byte(`"const": "path"`)) {
		t.Errorf("the %s schema lists the locus level path, which 0.7.1 defines", SpecVersion)
	}
	if len(locusLevels07.terms) != len(locusLevels.terms) {
		t.Errorf("0.7 has %d locus levels, 0.x %d: they no longer line up", len(locusLevels07.terms), len(locusLevels.terms))
	}
	d, err := DecodeLenient(bytes.NewReader([]byte(at("0.6.0"))))
	if err != nil || !slices.ContainsFunc(d.Conclusion.Locus, func(s LocusStep) bool { return s.Level.String() == "path" }) {
		t.Fatalf("a 0.6.0 document carrying path, leniently: %v, %v", d.Conclusion, err)
	}
	up, rec := Upgrade(d)
	if rec.LocusStepsDropped != 0 || len(up.Conclusion.Locus) != len(d.Conclusion.Locus) || up.SpecVersion != SpecVersion07 {
		t.Errorf("the upgrade of a path step: dropped %d, %d of %d steps kept, at %s", rec.LocusStepsDropped, len(up.Conclusion.Locus), len(d.Conclusion.Locus), up.SpecVersion)
	}
	b, err := json.Marshal(up)
	if err != nil {
		t.Fatalf("the upgraded document does not marshal: %v", err)
	}
	read, err := DecodeStrict07(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("the upgraded document, strictly at %s: %v", SpecVersion07, err)
	}
	if !slices.ContainsFunc(read.Conclusion.Locus, func(s LocusStep07) bool { return s.Level.String() == "path" }) {
		t.Errorf("the word path does not read as itself at %s: %+v", SpecVersion07, read.Conclusion.Locus)
	}
	at070 := bytes.Replace(b, []byte(`"spec_version":"`+SpecVersion07+`"`), []byte(`"spec_version":"0.7.0"`), 1)
	if bytes.Equal(at070, b) {
		t.Fatalf("the upgraded document no longer spells its version as this test edits it: %s", b)
	}
	refusal := `locus_level word "path" is defined from 0.7.1, and this document states 0.7.0`
	if _, err := DecodeStrict07(bytes.NewReader(at070)); err == nil || !strings.Contains(err.Error(), refusal) {
		t.Errorf("a 0.7.0 document carrying the 0.7.1 word path, strictly: %v", err)
	}
}
