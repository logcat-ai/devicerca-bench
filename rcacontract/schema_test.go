package rcacontract

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var updateSchema = flag.Bool("update", false, "rewrite report.schema.json from the Go types")

// The committed schema is the generator's output. Regenerate with
// go test . -run TestCommittedSchemaIsGenerated -update.
func TestCommittedSchemaIsGenerated(t *testing.T) {
	got, err := GenerateSchema()
	if err != nil {
		t.Fatal(err)
	}
	if *updateSchema {
		if err := os.WriteFile("report.schema.json", got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !bytes.Equal(got, Schema()) {
		t.Error("report.schema.json is not what the Go types generate; regenerate it with -update")
	}
	var parsed map[string]any
	if err := json.Unmarshal(got, &parsed); err != nil {
		t.Fatalf("the schema is not JSON: %v", err)
	}
	if parsed["$id"] != SchemaID || parsed["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Errorf("schema identifies itself as %v under %v", parsed["$id"], parsed["$schema"])
	}
}

func digestOf(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// A schema change is a spec_version change: the digest is pinned per version.
func TestSchemaDigestIsPinned(t *testing.T) {
	if got, want := digestOf(Schema()), SchemaDigest(); got != want {
		t.Errorf("report.schema.json digests to %s, but spec_version %s pins %s; bump SpecVersion and pin the new digest", got, SpecVersion, want)
	}
}

// A version runs were asked under keeps its digest, and a grader matches a run to the version by
// that digest.
func TestAnAskedVersionsDigestNeverMoves(t *testing.T) {
	if got := schemaDigests["0.2.0"]; got != "sha256:da94a0085996d701ee39fc30f65b0d46196898f180417ab067ed86c3eaf6bb2e" {
		t.Errorf("0.2.0 pins %s, not the digest its runs were asked under", got)
	}
}

// The pinned versions are listed oldest first by their numbers, the 0.7 line's latest last, and
// versions compare as numbers, never as text.
func TestThePinnedVersionsAreInVersionOrder(t *testing.T) {
	got := PinnedVersions()
	if len(got) != len(schemaDigests) || got[len(got)-1] != SpecVersion1 || got[0] != "0.1.0" {
		t.Errorf("pinned versions %v, want every pinned version from 0.1.0 to %s", got, SpecVersion1)
	}
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"0.10.0", "0.9.0", 1}, {"0.2.0", "0.10.0", -1}, {"0.1.5", "0.1.5", 0}, {"1.0.0", "0.99.99", 1},
		// a number too large to hold is held as the largest, still before the next minor
		{"0.1.99999999999999999999", "0.1.65536", 1}, {"0.1.99999999999999999999", "0.2.0", -1},
	} {
		if got, err := CompareVersions(c.a, c.b); err != nil || got != c.want {
			t.Errorf("CompareVersions(%s, %s) = %d, %v, want %d", c.a, c.b, got, err, c.want)
		}
	}
	// A malformed version is refused, never read as 0; a pre-release or build suffix is refused
	// rather than ranked beside its release, on either side.
	for _, off := range []string{"", "0.1", "0.1.0.0", "v0.1.0", "0.01.0", "0.x.0", "0.6.0-rc.1", "0.6.0+build.1"} {
		if _, err := CompareVersions(off, "0.6.0"); err == nil {
			t.Errorf("CompareVersions(%q, 0.6.0) was answered, want refused", off)
		}
		if _, err := CompareVersions("0.6.0", off); err == nil {
			t.Errorf("CompareVersions(0.6.0, %q) was answered, want refused", off)
		}
	}
}

// versionProperty is the committed schema's spec_version property.
type versionProperty struct {
	Const       *string  `json:"const"`
	Pattern     string   `json:"pattern"`
	Examples    []string `json:"examples"`
	Description string   `json:"description"`
}

func schemaVersion(t *testing.T) versionProperty {
	t.Helper()
	var s struct {
		Properties map[string]versionProperty `json:"properties"`
	}
	if err := json.Unmarshal(Schema(), &s); err != nil {
		t.Fatal(err)
	}
	return s.Properties["spec_version"]
}

// The schema admits every version this reader reads, by the decoder's own pattern, and names
// the one to write; no const narrows it to that one.
func TestTheSchemaStatesTheVersionToWrite(t *testing.T) {
	p := schemaVersion(t)
	if p.Const != nil || p.Pattern != versionPattern || !slices.Equal(p.Examples, []string{SpecVersion}) || !strings.Contains(p.Description, `write "`+SpecVersion+`"`) {
		t.Fatalf("spec_version is stated as %+v; want the pattern %s, the example %q and the advice to write it", p, versionPattern, SpecVersion)
	}
	re := regexp.MustCompile(p.Pattern)
	for v, admitted := range map[string]bool{SpecVersion: true, "0.1.0": true, "0.12.3-rc.1": true, "1.0.0": false, "v" + SpecVersion: false, "1": false} {
		if re.MatchString(v) != admitted {
			t.Errorf("the pattern %s admits %q: %t", p.Pattern, v, !admitted)
		}
	}
}

// The version's description is generated; one already on the field would be overwritten, so it
// has no schema.
func TestTheVersionsDescriptionIsTheGenerators(t *testing.T) {
	g := &schemaGen{defs: map[string]any{}}
	g.version(map[string]any{"type": "string", "description": "a doc tag's"}, versionPattern, SpecVersion, "generated")
	if len(g.unsupported) == 0 {
		t.Error("a described spec_version was overwritten")
	}
}

type (
	clashStruct   struct{}
	clashStruct07 struct{}
	clashWord     uint8
	clashWord07   uint8
	clashSelf     struct{}
	clashSelf07   struct{}
)

func (clashWord) vocabulary() *vocab   { return &answerKinds }
func (clashWord07) vocabulary() *vocab { return &answerKinds07 }
func (clashSelf) schemaDef(*schemaGen) map[string]any {
	return map[string]any{}
}
func (clashSelf07) schemaDef(*schemaGen) map[string]any {
	return map[string]any{}
}

// $defs drops the 0.7.0 suffix, so two types that trim to one key would share a definition; that
// has no schema, however the two reach the generator.
func TestTwoTypesCannotShareADefinition(t *testing.T) {
	for name, types := range map[string][2]reflect.Type{
		"structs":      {reflect.TypeFor[clashStruct](), reflect.TypeFor[clashStruct07]()},
		"vocabularies": {reflect.TypeFor[clashWord](), reflect.TypeFor[clashWord07]()},
		"self-schemed": {reflect.TypeFor[clashSelf](), reflect.TypeFor[clashSelf07]()},
	} {
		g := &schemaGen{defs: map[string]any{}}
		g.of(types[0])
		g.of(types[0])
		if len(g.unsupported) != 0 {
			t.Errorf("%s: a type read twice clashed with itself: %v", name, g.unsupported)
		}
		g.of(types[1])
		if len(g.unsupported) != 1 {
			t.Errorf("%s: unsupported %v", name, g.unsupported)
		}
	}
}

// A reference's description is generated from the list its names tag holds; a tag naming no
// list, or a field carrying a doc tag beside it (one description would silently win), has no
// schema.
func TestAReferenceTagIsOneDescription(t *testing.T) {
	type both struct {
		X string `json:"x" names:"claims" doc:"another description"`
	}
	type unknown struct {
		X string `json:"x" names:"nowhere"`
	}
	type fine struct {
		X []string `json:"x" names:"evidence"`
	}
	for name, typ := range map[string]reflect.Type{"doc beside names": reflect.TypeFor[both](), "an unknown list": reflect.TypeFor[unknown]()} {
		g := &schemaGen{defs: map[string]any{}}
		g.object(typ)
		if len(g.unsupported) == 0 {
			t.Errorf("%s: generated a schema", name)
		}
	}
	g := &schemaGen{defs: map[string]any{}}
	obj := g.object(reflect.TypeFor[fine]())
	want := "Each item is an evidence id: the id of one entry of evidence, never prose or another list's id."
	if got := obj["properties"].(map[string]any)["x"].(map[string]any)["description"]; got != want || len(g.unsupported) > 0 {
		t.Errorf("a reference reads %q (%v), want %q", got, g.unsupported, want)
	}
}

// SpecMajor is SpecVersion's major, so a reader never refuses its own
// documents.
func TestSpecMajorIsSpecVersionsMajor(t *testing.T) {
	if m := semver.FindStringSubmatch(SpecVersion); m == nil || m[1] != fmt.Sprint(SpecMajor) {
		t.Errorf("SpecVersion %q, SpecMajor %d", SpecVersion, SpecMajor)
	}
}
