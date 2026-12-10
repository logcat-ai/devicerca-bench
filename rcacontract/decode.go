package rcacontract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// ErrTooLarge is a document over MaxDocumentBytes.
var ErrTooLarge = errors.New("rcacontract: document exceeds MaxDocumentBytes")

// ErrTrailingJSON is trailing tokens after the first JSON value in a document.
var ErrTrailingJSON = errors.New("rcacontract: trailing data after the document")

// DecodeStrict reads one document as this version defines it: a root that is
// not a JSON object, a key it does
// not define, a key missing that it requires, a null where the schema takes a
// value, an extension key that is not a
// reverse domain name, an enum word it does not write (unknown included,
// except as a look's result), a $schema naming another schema, another major,
// anything after the document, a chain out of order (orderedAdditions) or an
// upstream ref outside its kind's grammar is refused. The version and $schema are
// judged once, off the decoded JSON: refused alone, they are a *VersionError
// carrying the decoded document; beside an earlier refusal, their line is
// joined to it. Every strict version refusal says the version to write. The
// document returned beside any error is empty.
func DecodeStrict(r io.Reader) (Document, error) { return decode(r, true) }

// DecodeLenient reads one document as a consumer must: keys this version
// does not define are ignored, unrecognised enum words read as unknown, a null
// field reads as not stated and a null in a list or map as an entry stating
// nothing. Another major, or anything after the document, is still refused; a
// refused version is a *VersionError carrying no document.
func DecodeLenient(r io.Reader) (Document, error) { return decode(r, false) }

func decode(r io.Reader, strict bool) (Document, error) {
	raw, err := readBounded(r)
	if err != nil {
		return Document{}, err
	}
	return decodeRaw(raw, strict)
}

// strictTree is a strict read's walk of the decoded JSON against t: a root that is not an object,
// or a refused key or word, is err, joined to the version refusal; version is that refusal alone,
// nil when the version and $schema are read.
func strictTree(raw []byte, t reflect.Type, why func(string) string, advice string) (version, err error) {
	vErr, sErr, err := strictTreeFor(raw, t, SpecMajor, SchemaID, retiredSchemaIDs, why, advice)
	return errors.Join(vErr, sErr), err
}

// strictTreeFor walks raw against t for major, checking spec_version with why and $schema against
// schemaID (plus any retiredSchemaIDs). It returns the version refusal and schema refusal separately
// so major-1 callers can distinguish them without a second decode.
func strictTreeFor(raw []byte, t reflect.Type, major int, schemaID string, retired []string, why func(string) string, advice string) (versionErr, schemaErr, err error) {
	var tree any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&tree); err != nil {
		return nil, nil, fmt.Errorf("rcacontract: decoding: %w", err)
	}
	root, ok := tree.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("rcacontract: the document is a JSON %s, not an object", jsonKind(tree))
	}
	versionErr, schemaErr = treeVersionFor(root, schemaID, retired, why, advice)
	combined := errors.Join(versionErr, schemaErr)
	// encoding/json matches keys case-insensitively, so the key check is
	// its own exact walk.
	if err := checkKeys(tree, t, statedVersionMajor(root, major)); err != nil {
		return versionErr, schemaErr, errors.Join(err, combined)
	}
	return versionErr, schemaErr, nil
}

// decodeRaw is decode over bytes already read and bounded.
func decodeRaw(raw []byte, strict bool) (Document, error) {
	var version error // strictly, the tree's version refusal
	if strict {
		var err error
		if version, err = strictTree(raw, reflect.TypeFor[Document](), versionWhy, versionAdvice); err != nil {
			return Document{}, err
		}
	}
	d, err := decodeOne[Document](raw)
	if err != nil {
		return Document{}, errors.Join(err, version)
	}
	if strict {
		if err := d.orderedAdditions(); err != nil {
			return Document{}, errors.Join(err, version)
		}
	}
	if strict && version != nil {
		return Document{}, &VersionError{versionRefusal: versionRefusal{why: version}, Document: d}
	}
	if w := versionWhy(d.SpecVersion); !strict && w != "" {
		return Document{}, &VersionError{versionRefusal: versionRefusal{why: errors.New("rcacontract: " + w)}}
	}
	return d, nil
}

// VersionError is a document that decoded and states a spec_version or $schema this reader
// does not read. From DecodeStrict it carries the document, so a reader can report what else
// it would refuse in the same answer.
type VersionError struct {
	versionRefusal
	Document Document
}

// versionRefusal is a version error's text and unwrapping, shared by every minor's: its text is
// the refusals it unwraps to, one line each.
type versionRefusal struct{ why error }

// Error is the refusals; one built outside this package states no why.
func (v versionRefusal) Error() string {
	if v.why == nil {
		return "rcacontract: the version is not one this reader reads"
	}
	return v.why.Error()
}

// Unwrap is the refusals, joined: a renderer that splits a refusal into lines splits it there.
func (v versionRefusal) Unwrap() error { return v.why }

// patchRest is a version after its minor, and semverRest after its major; semver is a whole
// version, and versionPattern the versions this reader reads, SpecMajor's (the schema's
// spec_version pattern).
const (
	patchRest  = `\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`
	semverRest = `\.(0|[1-9][0-9]*)` + patchRest
)

var (
	specMajor      = fmt.Sprint(SpecMajor)
	semver         = regexp.MustCompile(`^(0|[1-9][0-9]*)` + semverRest)
	versionPattern = "^" + specMajor + semverRest
)

// versionAdvice is what every strict version refusal ends with.
var versionAdvice = fmt.Sprintf("; write %q, the version the schema states", SpecVersion)

// versionWhy is why this reader does not read spec_version v, or "".
func versionWhy(v string) string {
	switch m := semver.FindStringSubmatch(v); {
	case m == nil:
		return fmt.Sprintf("spec_version %q is not a MAJOR.MINOR.PATCH version without a leading v", Clip(v))
	case m[1] != specMajor:
		return fmt.Sprintf("spec_version %q is major %s, and this reader reads major %s", Clip(v), Clip(m[1]), specMajor)
	}
	return ""
}

// treeVersionFor is the strict refusal of a decoded root's spec_version (missing, not a string,
// or a version why refuses, each with the advice) and $schema (a string naming another schema),
// returned separately so callers can distinguish them without re-decoding.
func treeVersionFor(root map[string]any, schemaID string, retired []string, versionWhy func(string) string, versionAdvice string) (versionErr, schemaErr error) {
	switch v, present := root["spec_version"]; t := v.(type) {
	case nil:
		w := "spec_version is missing"
		if present {
			w = "spec_version is a JSON null, not a string"
		}
		versionErr = errors.New("rcacontract: " + w + versionAdvice)
	case string:
		if w := versionWhy(t); w != "" {
			versionErr = errors.New("rcacontract: " + w + versionAdvice)
		}
	default:
		versionErr = errors.New("rcacontract: " + fmt.Sprintf("spec_version is a JSON %s, not a string", jsonKind(t)) + versionAdvice)
	}
	if s, ok := root["$schema"].(string); ok && s != "" && s != schemaID && !slices.Contains(retired, s) {
		schemaErr = errors.New("rcacontract: " + fmt.Sprintf("$schema %q is not %q", Clip(s), schemaID))
	}
	return versionErr, schemaErr
}

// version is a version as semver reads it: its major, minor and patch numbers, and whether it
// carries a pre-release or build suffix.
type version struct {
	numbers  [3]int
	suffixed bool
}

// parseVersion reads v by semver; false for no MAJOR.MINOR.PATCH version. A number too large to
// hold is held as the largest (math.MaxInt), so it still follows every version a since names.
func parseVersion(v string) (version, bool) {
	m := semver.FindStringSubmatch(v)
	if m == nil {
		return version{}, false
	}
	p := version{suffixed: m[4] != "" || m[5] != ""}
	for i := range p.numbers {
		n, err := strconv.Atoi(m[i+1])
		if errors.Is(err, strconv.ErrRange) {
			n = math.MaxInt
		} else if err != nil {
			return version{}, false
		}
		p.numbers[i] = n
	}
	return p, true
}

// minorOf is a version's minor; false for no version of this major.
func minorOf(v string) (int, bool) {
	p, ok := parseVersion(v)
	if !ok || p.numbers[0] != SpecMajor {
		return 0, false
	}
	return p.numbers[1], true
}

// versionAtMajor is version major.minor.patch's place in version order: what a since tag, a word's
// since/reworded entry and a document's stated version compare by across major lines.
func versionAtMajor(major, minor, patch int) int64 {
	return int64(major)<<32 | int64(minor)<<16 | int64(patch)
}

// versionAt is version 0.minor.patch's place in version order (major 0).
func versionAt(minor, patch int) int64 { return versionAtMajor(SpecMajor, minor, patch) }

// versionNamed is the version at a place versionAtMajor gives.
func versionNamed(at int64) string {
	return fmt.Sprintf("%d.%d.%d", at>>32, (at>>16)&0xffff, at&0xffff)
}

// versionOrderAny is v's place in version order across any major; false for no MAJOR.MINOR.PATCH.
func versionOrderAny(v string) (int64, bool) {
	p, ok := parseVersion(v)
	if !ok {
		return 0, false
	}
	return versionOrderMajor(v, p.numbers[0])
}

// versionOrderMajor is v's place in major's version order (versionAtMajor); false for no version
// of major. A minor or patch too large to place is placed at the largest, which still follows every
// version a since names. A pre-release or build suffix is read as its release, as minorOf read it.
func versionOrderMajor(v string, major int) (int64, bool) {
	p, ok := parseVersion(v)
	if !ok || p.numbers[0] != major {
		return 0, false
	}
	return versionAtMajor(major, min(p.numbers[1], 0x7fff), min(p.numbers[2], 0xffff)), true
}

// statedVersionMajor is the version the root's spec_version states for major (versionOrderMajor),
// which decides the keys and words a document must and may carry (a since tag or entry); -1 where
// it states none this reader reads, whose refusal treeVersionFor reports alone.
func statedVersionMajor(root map[string]any, major int) int64 {
	if v, ok := root["spec_version"].(string); ok {
		if at, ok := versionOrderMajor(v, major); ok {
			return at
		}
	}
	return -1
}

// jsonKind is the JSON kind of a value decoded with UseNumber.
func jsonKind(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case string:
		return "string"
	case json.Number:
		return "number"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return "value"
	}
}

// selfChecked is a type whose JSON shape no struct walk states: a locator, whose keys depend on
// its kind, and a kind's constant word. checkKeys hands it the decoded value; takes says what to
// write in a refusal.
type selfChecked interface {
	checkTree(v any, at int64) *keyError
	takes() string
}

var (
	extensionsType = reflect.TypeFor[Extensions]()
	reverseDNS     = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
)

// typeShape is what the strict walk needs of a type, read once: the type less its pointers, and
// its vocabulary or its own check where it has one.
type typeShape struct {
	t    reflect.Type
	voc  *vocab
	self selfChecked
}

// shapeCache holds shapeOf per type: the type graph is fixed.
var shapeCache sync.Map

func shapeOf(t reflect.Type) *typeShape {
	if s, ok := shapeCache.Load(t); ok {
		return s.(*typeShape)
	}
	s := &typeShape{t: deref(t)}
	zero := reflect.Zero(s.t).Interface()
	if v, ok := zero.(vocabularied); ok {
		s.voc = v.vocabulary()
	}
	s.self, _ = zero.(selfChecked)
	cached, _ := shapeCache.LoadOrStore(t, s)
	return cached.(*typeShape)
}

// keyError is a strict refusal and the path it was found at, built as the
// walk unwinds so a document that passes builds no path.
type keyError struct {
	at  []string // innermost segment first
	msg string
}

func (e *keyError) in(segment string) *keyError {
	e.at = append(e.at, segment)
	return e
}

func (e *keyError) Error() string {
	var path strings.Builder
	path.WriteString("$")
	for _, s := range slices.Backward(e.at) {
		path.WriteString(s)
	}
	return "rcacontract: " + path.String() + ": " + e.msg
}

// checkKeys walks a decoded JSON tree against t, refusing a key t does not
// define, a required key absent, an extension key that is not a reverse
// domain name, an enum value that is not a word the schema lists
// (vocab.wireTerms), a null where the schema takes a value, and an object or
// list of the wrong JSON kind, each saying what to write (takes). A scalar of
// the wrong kind is the typed decode's to refuse. A key a since tag adds is
// required of a document whose stated version (statedVersion) is the tag's or later, and refused on an
// earlier one, as is a word a later version added (vocab.since).
// An object's keys are walked in any order; a refusal walks them again in
// sorted order, so the refusal reported is the same for every run.
func checkKeys(v any, t reflect.Type, stated int64) *keyError {
	s := shapeOf(t)
	t = s.t
	switch {
	case v == nil:
		return &keyError{msg: "a JSON null; write " + takes(t)}
	case s.voc != nil:
		voc := s.voc
		word, ok := v.(string)
		switch {
		case ok && voc.has(word) && !voc.carriedAt(word, stated):
			return &keyError{msg: fmt.Sprintf("%s word %q is defined from %s, and this document states %s", voc.kind, Clip(word), versionNamed(voc.since[word]), versionNamed(stated))}
		case ok && voc.has(word):
		case ok:
			return &keyError{msg: fmt.Sprintf("%q is not a %s word this version writes; write %s", Clip(word), voc.kind, takes(t))}
		default:
			return &keyError{msg: fmt.Sprintf("a JSON %s is not a %s word; write %s", jsonKind(v), voc.kind, takes(t))}
		}
	case s.self != nil:
		return s.self.checkTree(v, stated)
	case t == extensionsType:
		obj, ok := v.(map[string]any)
		if !ok {
			return notAnObject(v)
		}
		if checkExtensions(maps.Keys(obj)) != nil {
			return checkExtensions(slices.Values(slices.Sorted(maps.Keys(obj))))
		}
	case t.Kind() == reflect.Struct:
		obj, ok := v.(map[string]any)
		if !ok {
			return notAnObject(v)
		}
		fs := fieldsOf(t)
		if checkObject(obj, fs, maps.Keys(obj), stated) != nil {
			return checkObject(obj, fs, slices.Values(slices.Sorted(maps.Keys(obj))), stated)
		}
	case t.Kind() == reflect.Slice:
		arr, ok := v.([]any)
		if !ok {
			return &keyError{msg: fmt.Sprintf("a JSON %s, not a list", jsonKind(v))}
		}
		for i, e := range arr {
			if err := checkKeys(e, t.Elem(), stated); err != nil {
				return err.in(fmt.Sprintf("[%d]", i))
			}
		}
	case t.Kind() == reflect.Map:
		obj, ok := v.(map[string]any)
		if !ok {
			return notAnObject(v)
		}
		// A map's keys are the producer's own: quoted through Clip, and scanned for the smallest
		// refused key rather than sorted, since only an element's refusal needs an order.
		var first *keyError
		var at string
		for k, e := range obj {
			if first != nil && k >= at {
				continue
			}
			if err := checkKeys(e, t.Elem(), stated); err != nil {
				first, at = err, k
			}
		}
		if first != nil {
			return first.in(fmt.Sprintf("[%q]", Clip(at)))
		}
	}
	return nil
}

// notAnObject is the refusal of a value of another JSON kind where an object is taken.
func notAnObject(v any) *keyError {
	return &keyError{msg: fmt.Sprintf("a JSON %s, not an object", jsonKind(v))}
}

// takes is what a value of t is, as a refusal tells a producer to write it.
func takes(t reflect.Type) string {
	s := shapeOf(t)
	t = s.t
	switch {
	case s.voc != nil:
		return OneOf(s.voc.words())
	case s.self != nil:
		return s.self.takes()
	case t == extensionsType || t.Kind() == reflect.Struct || t.Kind() == reflect.Map:
		return "an object"
	case t.Kind() == reflect.Slice:
		return "a list, where [] states none"
	case t.Kind() == reflect.String:
		return "a string"
	case t.Kind() == reflect.Bool:
		return "true or false"
	default:
		return "a number"
	}
}

func checkExtensions(keys iter.Seq[string]) *keyError {
	for k := range keys {
		if !reverseDNS.MatchString(k) {
			return &keyError{msg: fmt.Sprintf("extension key %q is not a reverse domain name", Clip(k))}
		}
	}
	return nil
}

func checkObject(obj map[string]any, fs *fields, keys iter.Seq[string], stated int64) *keyError {
	for k := range keys {
		i, ok := fs.index[k]
		if !ok {
			return &keyError{msg: fmt.Sprintf("unknown key %q", Clip(k))}
		}
		f := fs.list[i]
		if stated >= 0 && f.since > stated {
			return &keyError{msg: fmt.Sprintf("key %q is defined from %s, and this document states %s", Clip(k), versionNamed(f.since), versionNamed(stated))}
		}
		if err := checkKeys(obj[k], f.typ, stated); err != nil {
			if obj[k] == nil && f.optional {
				err.msg += ", or leave the key out"
			}
			return err.in("." + k)
		}
		if err := f.checkBounds(obj[k]); err != nil {
			return err.in("." + k)
		}
	}
	for _, f := range fs.list {
		if _, ok := obj[f.name]; !ok && !f.optional && (f.since == 0 || f.since <= stated) {
			return &keyError{msg: fmt.Sprintf("missing required key %q; write %s", f.name, takes(f.typ))}
		}
	}
	return nil
}

func deref(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// field is one JSON property of a struct, in declaration order. since is the
// version that added it (its since tag, versionAt; 0 for none): a field a since tag adds is
// required from that version, so a producer always writes it. minimum (a min tag),
// minItems (a minItems tag) and pattern (a pattern tag) are the value's bounds,
// which the schema states and the strict reader enforces from the same tags.
type field struct {
	name     string
	at       int // its index in the struct
	typ      reflect.Type
	optional bool
	since    int64
	tag      reflect.StructTag
	minimum  *int64
	minItems int
	pattern  *regexp.Regexp
}

// checkBounds refuses a value outside the field's bounds; a value of the wrong kind is another
// check's to refuse.
func (f field) checkBounds(v any) *keyError {
	switch t := v.(type) {
	case json.Number:
		if n, err := t.Int64(); err == nil && f.minimum != nil && n < *f.minimum {
			return &keyError{msg: fmt.Sprintf("%d is below the minimum of %d", n, *f.minimum)}
		}
	case string:
		if f.pattern != nil && !f.pattern.MatchString(t) {
			return &keyError{msg: fmt.Sprintf("%q does not match %s", Clip(t), f.pattern)}
		}
	case []any:
		if len(t) < f.minItems {
			return &keyError{msg: fmt.Sprintf("a list of %d, and this field takes at least %d", len(t), f.minItems)}
		}
	}
	return nil
}

// withBounds reads the field's min, minItems and pattern tags; a tag that does not parse stops
// every binary at start, as a since tag naming no version does.
func (f field) withBounds(owner string) field {
	if s, ok := f.tag.Lookup("min"); ok {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			panic("rcacontract: " + owner + "." + f.name + ": min " + s + " is not a number")
		}
		f.minimum = &n
	}
	if s, ok := f.tag.Lookup("minItems"); ok {
		n, err := strconv.Atoi(s)
		if err != nil {
			panic("rcacontract: " + owner + "." + f.name + ": minItems " + s + " is not a number")
		}
		f.minItems = n
	}
	if s, ok := f.tag.Lookup("pattern"); ok {
		f.pattern = regexp.MustCompile(s)
	}
	return f
}

// fields is a struct's properties in declaration order, and each one's
// index by name.
type fields struct {
	list  []field
	index map[string]int
}

// fieldCache holds fieldsOf per struct type: the type graph is fixed.
var fieldCache sync.Map

// fieldsOf is the one reading of the struct tags, shared by the strict
// decoder and the schema.
func fieldsOf(t reflect.Type) *fields {
	if fs, ok := fieldCache.Load(t); ok {
		return fs.(*fields)
	}
	fs := &fields{index: map[string]int{}}
	for i := range t.NumField() {
		f := t.Field(i)
		tag, ok := f.Tag.Lookup("json")
		if !ok || tag == "-" || !f.IsExported() {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		var since int64
		if s, tagged := f.Tag.Lookup("since"); tagged {
			at, ok := versionOrderAny(s)
			if !ok {
				panic("rcacontract: " + t.Name() + "." + name + ": since " + s + " is not a MAJOR.MINOR.PATCH version")
			}
			since = at
		}
		fs.index[name] = len(fs.list)
		fs.list = append(fs.list, field{name: name, at: i, typ: f.Type, optional: strings.Contains(opts, "omitzero") && since == 0, since: since, tag: f.Tag}.withBounds(t.Name()))
	}
	cached, _ := fieldCache.LoadOrStore(t, fs)
	return cached.(*fields)
}

// Clip is how a refusal quotes a producer's value: at most its first 64 bytes, cut on a rune
// boundary, and "…" where it was cut.
func Clip(s string) string {
	const max = 64
	if len(s) <= max {
		return s
	}
	i := max
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	return s[:i] + "…"
}
