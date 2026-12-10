package rcacontract

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

//go:embed report.schema.json
var schemaJSON []byte

// schemaDigests pins the committed schema's SHA-256 to each spec version, the
// 0.7 line's (Schema07) beside the 0.x line's (Schema): a schema change without
// a version bump fails TestSchemaDigestIsPinned or TestSchema07DigestIsPinned.
var schemaDigests = map[string]string{
	"0.1.0": "sha256:11f4c6ad2aafac46d7938f828605233ff8d4459bf8162880aaf67502b00d5fb4",
	"0.1.1": "sha256:3f9252beade92d823f34c7b8ee337ad49e867514f6e3176edf41b313b0637e8a",
	"0.1.2": "sha256:dbed30d33289fb29c96446a51bcecb9f346f5d9e211211b7681e80ed8270bcb5",
	"0.1.3": "sha256:51377554fb936f75275e331503c83e30c16a5fbbcf3e58acd5d5854e91f69486",
	"0.1.4": "sha256:f4cecab7f5d482b4bf6a2dc786f1e2c01718d6955fc4a19649aef15a2753c29f",
	"0.1.5": "sha256:40f748fe95a0d557a966cdf3fee727b95d1ee898aeb2ec97632a6e7819f6cb78",
	"0.2.0": "sha256:da94a0085996d701ee39fc30f65b0d46196898f180417ab067ed86c3eaf6bb2e",
	"0.3.0": "sha256:ac77859692c5bb1e19a19ce5dd2f168e25032672a76d6e32b4ee59de4609010b",
	"0.4.0": "sha256:1da1220a9efc5130f2d4fbf733d81e44794e1d72096af9c3fb47e84e8826ba12",
	"0.5.0": "sha256:bc9348fefd80e85435a576178205610d842e1766aaa08ccc85870cee3bfd890e",
	"0.6.0": "sha256:7f12293627021966c58d7b5e405ee3a5d35f74e1464fb20e9ab375ff74f3f95a",
	"0.7.0": "sha256:441544bf210188e150e425f61b99d54fed9b76acd4869fd11d5e5de363a20412",
	"0.7.1": "sha256:b030fe64df1de1648fbb488bf82575fe370c27a2f669b32b5001005603611aa8",
	"1.0.0": "sha256:45fd188b9af721deb1007e3f71c6528e072488dd94633c709e63355eb0407249",
}

// Schema is the committed JSON Schema (2020-12) for SpecVersion.
func Schema() []byte { return bytes.Clone(schemaJSON) }

// SchemaDigest is the pinned digest of Schema.
func SchemaDigest() string { return schemaDigests[SpecVersion] }

// SchemaDigestOf is the digest pinned to version's schema; false for a
// version none is pinned to.
func SchemaDigestOf(version string) (string, bool) {
	d, ok := schemaDigests[version]
	return d, ok
}

// VersionOfSchemaDigest is the version digest d is pinned to, SchemaDigestOf read back; false for
// a digest no version is pinned to, the empty one included.
func VersionOfSchemaDigest(d string) (string, bool) {
	for _, v := range pinnedVersions {
		if d != "" && schemaDigests[v] == d {
			return v, true
		}
	}
	return "", false
}

// pinnedVersions is every spec version a schema digest is pinned to, oldest first; a pinned
// version CompareVersions refuses stops every binary at start, as a since tag naming no version does.
var pinnedVersions = slices.SortedFunc(maps.Keys(schemaDigests), func(a, b string) int {
	c, err := CompareVersions(a, b)
	if err != nil {
		panic(err.Error())
	}
	return c
})

// PinnedVersions is every spec version a schema digest is pinned to, oldest first, ordered as
// versions (CompareVersions), never as text: 0.10.0 comes after 0.9.0.
func PinnedVersions() []string { return slices.Clone(pinnedVersions) }

// CompareVersions orders two MAJOR.MINOR.PATCH versions by their numbers, part by part. It refuses
// a version semver does not read, and one carrying a pre-release or build suffix, which no pinned
// version carries and this order does not rank.
func CompareVersions(a, b string) (int, error) {
	x, err := plainVersion(a)
	if err != nil {
		return 0, err
	}
	y, err := plainVersion(b)
	if err != nil {
		return 0, err
	}
	return slices.Compare(x.numbers[:], y.numbers[:]), nil
}

// plainVersion is v read by parseVersion, refused where it is no version or carries a suffix.
func plainVersion(v string) (version, error) {
	p, ok := parseVersion(v)
	switch {
	case !ok:
		return version{}, fmt.Errorf("rcacontract: %q is not a MAJOR.MINOR.PATCH version without a leading v", Clip(v))
	case p.suffixed:
		return version{}, fmt.Errorf("rcacontract: version %q carries a pre-release or build suffix, which versions are not ordered by", Clip(v))
	}
	return p, nil
}

// GenerateSchema derives the JSON Schema from the Go types: every struct is
// closed except extensions, a field without omitzero is required, an enum
// lists the words a producer may write, each with its meaning, and a
// reference says what kind of id it names (describe).
func GenerateSchema() ([]byte, error) {
	root, err := schemaRoot(reflect.TypeFor[Document](), SpecMajor, SchemaID, Stability, versionPattern, SpecVersion, fmt.Sprintf(
		"The version of this report format the document follows: write %q. "+
			"Every reader refuses another major. A lenient reader of major %d reads any %d.x.y document; "+
			"a strict reader reads only the keys and words its own version defines, so a document of another minor may be refused.",
		SpecVersion, SpecMajor, SpecMajor))
	if err != nil {
		return nil, err
	}
	return encodeSchema(root)
}

// schemaRoot is the schema of document type t at version spec of major, whose spec_version takes pattern.
func schemaRoot(t reflect.Type, major int, schemaID, stability, pattern, spec, versionDescription string) (map[string]any, error) {
	at, ok := versionOrderMajor(spec, major)
	if !ok {
		return nil, fmt.Errorf("rcacontract: %q is no version of major %d", Clip(spec), major)
	}
	g := &schemaGen{defs: map[string]any{}, at: at}
	root := g.object(t)
	g.version(root["properties"].(map[string]any)["spec_version"].(map[string]any), pattern, spec, versionDescription)
	if len(g.unsupported) > 0 {
		return nil, fmt.Errorf("rcacontract: no schema for %v", g.unsupported)
	}
	root["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	root["$id"] = schemaID
	root["title"] = FormatName
	root["description"] = "An " + FormatName + ": one root-cause analysis report, version " + spec + " (" + stability + "), saved as a " + FileExtension + " file. " +
		"An absent field is not stated; an empty array states none. An unrecognised enum word reads as unknown."
	root["$defs"] = g.defs
	return root, nil
}

// encodeSchema is a schema as it is committed.
func encodeSchema(root map[string]any) ([]byte, error) {
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

type schemaGen struct {
	defs        map[string]any
	owners      map[string]reflect.Type
	unsupported []string
	// at is the version the schema is generated at (versionAtMajor): an enum word a later version
	// defines (vocab.since) is not listed, as a strict reader of that version refuses it.
	at int64
}

// define is a reference to t's definition, built once; the placeholder stops a type that reaches
// itself. A second type trimming to the same $defs key would be served the first's definition, so
// it has no schema.
func (g *schemaGen) define(t reflect.Type, build func() map[string]any) map[string]any {
	name := defName(t)
	if owner, owned := g.owners[name]; owned && owner != t {
		g.unsupported = append(g.unsupported, t.String()+" and "+owner.String()+" share the definition "+name)
		return g.ref(name)
	}
	if g.owners == nil {
		g.owners = map[string]reflect.Type{}
	}
	g.owners[name] = t
	if _, done := g.defs[name]; !done {
		g.defs[name] = nil
		g.defs[name] = build()
	}
	return g.ref(name)
}

func (g *schemaGen) ref(name string) map[string]any { return map[string]any{"$ref": "#/$defs/" + name} }

// selfSchemed is a type whose definition no struct walk states: the locator union, a test
// outcome's conditional key.
type selfSchemed interface {
	schemaDef(g *schemaGen) map[string]any
}

// inlineSchemed is a type stated in place, with no definition of its own: a locator kind's const.
type inlineSchemed interface {
	inlineSchema() map[string]any
}

// defName is the $defs key of t: its Go name, less the suffix that keeps a 0.7.0 type apart from
// the earlier type of the same name in this package.
func defName(t reflect.Type) string { return strings.TrimSuffix(t.Name(), suffix07) }

func (g *schemaGen) of(t reflect.Type) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if v, ok := reflect.Zero(t).Interface().(vocabularied); ok {
		return g.define(t, func() map[string]any {
			var oneOf []any
			for _, term := range v.vocabulary().wireTerms() {
				if v.vocabulary().carriedAt(term.word, g.at) {
					oneOf = append(oneOf, map[string]any{"const": term.word, "description": v.vocabulary().meaningAt(term, g.at)})
				}
			}
			return map[string]any{"type": "string", "oneOf": oneOf}
		})
	}
	if v, ok := reflect.Zero(t).Interface().(inlineSchemed); ok {
		return v.inlineSchema()
	}
	if v, ok := reflect.Zero(t).Interface().(selfSchemed); ok {
		return g.define(t, func() map[string]any { return v.schemaDef(g) })
	}
	switch {
	case t == extensionsType:
		return g.define(t, func() map[string]any {
			return map[string]any{
				"type":                 "object",
				"description":          "Additions beyond this version, keyed by reverse domain name. The " + LogcatExtensionKey + " prefix is reserved.",
				"propertyNames":        map[string]any{"pattern": reverseDNS.String()},
				"additionalProperties": true,
			}
		})
	case t.Kind() == reflect.Struct:
		return g.define(t, func() map[string]any { return g.object(t) })
	case t.Kind() == reflect.Slice:
		return map[string]any{"type": "array", "items": g.of(t.Elem())}
	case t.Kind() == reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": g.of(t.Elem())}
	case t.Kind() == reflect.String:
		return map[string]any{"type": "string"}
	case t.Kind() == reflect.Bool:
		return map[string]any{"type": "boolean"}
	case t.Kind() >= reflect.Int && t.Kind() <= reflect.Int64:
		return map[string]any{"type": "integer"}
	}
	g.unsupported = append(g.unsupported, t.String())
	return map[string]any{}
}

func (g *schemaGen) object(t reflect.Type) map[string]any {
	props := map[string]any{}
	required := []string{}
	for _, f := range fieldsOf(t).list {
		p := g.of(f.typ)
		if d := g.describe(t, f); d != "" {
			p["description"] = d
		}
		if f.minimum != nil {
			p["minimum"] = *f.minimum
		}
		if f.minItems > 0 {
			p["minItems"] = f.minItems
		}
		if f.pattern != nil {
			p["pattern"] = f.pattern.String()
		}
		props[f.name] = p
		if !f.optional {
			required = append(required, f.name)
		}
	}
	obj := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		obj["required"] = required
	}
	return obj
}

// version states, in the generated spec_version property p, the versions this reader reads
// (pattern, the decoder's own) and the one to write; a description already there would be
// overwritten, so it is refused.
func (g *schemaGen) version(p map[string]any, pattern, spec, description string) {
	if _, described := p["description"]; described {
		g.unsupported = append(g.unsupported, "Document.spec_version carries a description of its own")
		return
	}
	p["pattern"] = pattern
	p["examples"] = []string{spec}
	p["description"] = description
}

// reference is the kind of id field f names: tagged reports a names tag, ok that it holds the
// list of a kind (IDKindOfList).
func (f field) reference() (k IDKind, tagged, ok bool) {
	list, tagged := f.tag.Lookup("names")
	k, ok = IDKindOfList(list)
	return k, tagged, ok
}

// ReferenceFields is every reference field of the document, as "Type.field" (the struct's Go
// name and the field's JSON name), with the kind of id it names: the fields describe writes a
// reference's description for.
func ReferenceFields() map[string]IDKind {
	out := map[string]IDKind{}
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct || seen[t] {
			return
		}
		seen[t] = true
		for _, f := range fieldsOf(t).list {
			if k, _, ok := f.reference(); ok {
				out[t.Name()+"."+f.name] = k
			}
			walk(f.typ)
		}
	}
	walk(reflect.TypeFor[Document]())
	return out
}

// describe is a field's description: its doc tag verbatim, or, for a reference (reference),
// what kind of id it holds; never both.
func (g *schemaGen) describe(t reflect.Type, f field) string {
	doc, hasDoc := f.tag.Lookup("doc")
	k, isRef, ok := f.reference()
	if !isRef {
		return doc
	}
	if !ok || hasDoc {
		g.unsupported = append(g.unsupported, t.Name()+"."+f.name+" names "+f.tag.Get("names")+" (a names tag is the field's one description)")
		return ""
	}
	what := fmt.Sprintf("%s: the id of one entry of %s, never prose or another list's id.", k.Phrase(), k.List())
	if deref(f.typ).Kind() == reflect.Slice {
		return "Each item is " + what
	}
	return strings.ToUpper(what[:1]) + what[1:]
}
