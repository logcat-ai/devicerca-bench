package rcacontract

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
)

// kindWord is one locator kind as a type, so a kind's struct states its word by its field's type.
type kindWord interface{ locatorKind() LocatorKind }

type (
	linesWord    struct{}
	recordWord   struct{}
	regionWord   struct{}
	sourceWord   struct{}
	queryWord    struct{}
	webWord      struct{}
	computedWord struct{}
	derivedWord  struct{}
)

func (linesWord) locatorKind() LocatorKind    { return LocatorLines }
func (recordWord) locatorKind() LocatorKind   { return LocatorRecord }
func (regionWord) locatorKind() LocatorKind   { return LocatorRegion }
func (sourceWord) locatorKind() LocatorKind   { return LocatorSource }
func (queryWord) locatorKind() LocatorKind    { return LocatorQuery }
func (webWord) locatorKind() LocatorKind      { return LocatorWeb }
func (computedWord) locatorKind() LocatorKind { return LocatorComputed }
func (derivedWord) locatorKind() LocatorKind  { return LocatorDerived }

// KindConst is a locator kind's "kind" key: it holds nothing, always writes its word, and the
// strict reader refuses any other. A writer leaves the field zero.
type KindConst[K kindWord] struct{}

func (KindConst[K]) word() string {
	var k K
	return k.locatorKind().String()
}

// MarshalText writes the kind's word.
func (c KindConst[K]) MarshalText() ([]byte, error) { return []byte(c.word()), nil }

// UnmarshalText reads nothing: the union chose this type by the word.
func (*KindConst[K]) UnmarshalText([]byte) error { return nil }

func (c KindConst[K]) checkTree(v any, _ int64) *keyError {
	if v != c.word() {
		return &keyError{msg: fmt.Sprintf("%s is not this locator's kind; write %s", refusedWord(v), c.takes())}
	}
	return nil
}

// refusedWord is how a refusal names a producer's value where a word was taken.
func refusedWord(v any) string {
	if s, ok := v.(string); ok {
		return strconv.Quote(Clip(s))
	}
	return "a JSON " + jsonKind(v)
}

func (c KindConst[K]) takes() string { return strconv.Quote(c.word()) }

func (c KindConst[K]) inlineSchema() map[string]any { return map[string]any{"const": c.word()} }

// LinesLocator names lines of an artifact, numbered from 1 in the artifact as uploaded. End is at
// least Start, which the strict reader enforces and JSON Schema cannot state.
type LinesLocator struct {
	Kind       KindConst[linesWord] `json:"kind" doc:"Lines of an artifact as uploaded, numbered from 1."`
	Ref        string               `json:"ref" doc:"The position as one string a person can read and quote."`
	Artifact   string               `json:"artifact,omitzero" names:"artifacts"`
	Path       string               `json:"path,omitzero" doc:"The entry inside a container artifact."`
	Start      int                  `json:"start" min:"1" doc:"The first line, from 1."`
	End        int                  `json:"end" min:"1" doc:"The last line, at least start; equal to start for one line."`
	Time       string               `json:"time,omitzero" doc:"The time on the first line, where the records state one."`
	TimeEnd    string               `json:"time_end,omitzero" doc:"The time on the last line, where the records state one."`
	Extensions Extensions           `json:"extensions,omitzero"`
}

// RecordLocator names one record of an artifact in the artifact's own numbering.
type RecordLocator struct {
	Kind       KindConst[recordWord] `json:"kind" doc:"A record of an artifact, in the artifact's own numbering."`
	Ref        string                `json:"ref" doc:"The position as one string a person can read and quote."`
	Artifact   string                `json:"artifact,omitzero" names:"artifacts"`
	Record     int64                 `json:"record" doc:"The record's number under numbering."`
	Numbering  Numbering             `json:"numbering,omitzero" doc:"The numbering record is in."`
	Table      string                `json:"table,omitzero" doc:"The table the record is in, where the numbering needs one."`
	Topic      string                `json:"topic,omitzero" doc:"The topic the record is in, where the numbering needs one."`
	Key        map[string]string     `json:"key,omitzero" doc:"The record's key columns, where the numbering needs them."`
	Extensions Extensions            `json:"extensions,omitzero"`
}

// RegionLocator names a byte region of a memory image.
type RegionLocator struct {
	Kind       KindConst[regionWord] `json:"kind" doc:"A byte region of a memory image."`
	Ref        string                `json:"ref" doc:"The position as one string a person can read and quote."`
	Artifact   string                `json:"artifact,omitzero" names:"artifacts"`
	Space      AddressSpace          `json:"space" doc:"The address space address is in."`
	Address    string                `json:"address" pattern:"^0x[0-9a-fA-F]+$" doc:"The region's first address, in hexadecimal with a 0x prefix."`
	Length     int64                 `json:"length" min:"1" doc:"The region's length in bytes."`
	Offset     *int64                `json:"offset,omitzero" doc:"The region's offset in its file."`
	Path       string                `json:"path,omitzero" doc:"The region's file inside a container artifact."`
	Extensions Extensions            `json:"extensions,omitzero"`
}

// SourceLocator names lines of source code at a stated revision.
type SourceLocator struct {
	Kind       KindConst[sourceWord] `json:"kind" doc:"Lines of source code at a stated revision."`
	Ref        string                `json:"ref" doc:"The position as one string a person can read and quote."`
	Artifact   string                `json:"artifact,omitzero" names:"artifacts"`
	Codebase   string                `json:"codebase" doc:"The repository or project."`
	Revision   string                `json:"revision" doc:"The revision the lines are read at."`
	Path       string                `json:"path" doc:"The source file."`
	Start      int                   `json:"start" min:"1" doc:"The first line, from 1."`
	End        int                   `json:"end" min:"1" doc:"The last line, at least start; equal to start for one line."`
	Function   string                `json:"function,omitzero" doc:"The function the lines are in."`
	Extensions Extensions            `json:"extensions,omitzero"`
}

// QueryLocator names a search over an artifact: what was searched and how far. What it returned
// is stated by the absence that holds it, or by the test's outcomes.
type QueryLocator struct {
	Kind       KindConst[queryWord] `json:"kind" doc:"A search over an artifact: what was searched and how far."`
	Ref        string               `json:"ref" doc:"A name for the query. It states no position."`
	Artifact   string               `json:"artifact,omitzero" names:"artifacts"`
	Expression string               `json:"expression" doc:"What was searched for, stated so it can be repeated."`
	Scope      QueryScope07         `json:"scope" doc:"How much of the artifact the query covered."`
	Window     *Window              `json:"window,omitzero" doc:"The time range searched, where the query was limited to one."`
	Bounded    bool                 `json:"bounded,omitzero" doc:"The query stopped at a limit, so matches beyond it may exist."`
	MatchCount *int64               `json:"match_count,omitzero" doc:"How many matches the query returned."`
	Extensions Extensions           `json:"extensions,omitzero"`
}

// UnmarshalJSON reads a query; an object of another kind states no query, as a lenient reader
// reads any word it does not take.
func (q *QueryLocator) UnmarshalJSON(b []byte) error {
	kind, err := StatedLocatorKind(b)
	if err != nil {
		return err
	}
	if kind != LocatorQuery {
		*q = QueryLocator{}
		return nil
	}
	return json.Unmarshal(b, (*plain)(q))
}

// StatedLocatorKind is the kind a locator's JSON names, as the readers read it: unknown for a word
// that is no kind, or no "kind" key; an error where the JSON does not decode as an object.
func StatedLocatorKind(raw []byte) (LocatorKind, error) {
	var head struct {
		Kind LocatorKind `json:"kind"`
	}
	err := json.Unmarshal(raw, &head)
	return head.Kind, err
}

// plain decodes a query's fields without looking at its kind again. Its name reaches a type
// refusal's text.
type plain QueryLocator

// WebLocator names a web page.
type WebLocator struct {
	Kind       KindConst[webWord] `json:"kind" doc:"A web page."`
	Ref        string             `json:"ref" doc:"The page, as one string a person can read and quote."`
	Artifact   string             `json:"artifact,omitzero" names:"artifacts"`
	URL        string             `json:"url" doc:"The page's address."`
	Title      string             `json:"title,omitzero" doc:"The page's title."`
	Extensions Extensions         `json:"extensions,omitzero"`
}

// ComputedLocator names a value computed from other evidence. It is no position in an artifact.
type ComputedLocator struct {
	Kind          KindConst[computedWord] `json:"kind" doc:"A value computed from other evidence. It is no position in an artifact and is not verified."`
	Ref           string                  `json:"ref" doc:"A name for the computation. It states no position."`
	Artifact      string                  `json:"artifact,omitzero" names:"artifacts"`
	Purpose       string                  `json:"purpose,omitzero" doc:"What the computation measures."`
	Inputs        []string                `json:"inputs,omitzero" names:"evidence"`
	InputsUncited int                     `json:"inputs_uncited,omitzero" doc:"How many inputs no evidence item states."`
	Extensions    Extensions              `json:"extensions,omitzero"`
}

// DerivedLocator names a position the document cannot state in a form a reader can resolve.
type DerivedLocator struct {
	Kind       KindConst[derivedWord] `json:"kind" doc:"A position the document cannot state in a form a reader can resolve."`
	Ref        string                 `json:"ref" doc:"A name for the position. It states no position a reader can resolve."`
	Artifact   string                 `json:"artifact,omitzero" names:"artifacts"`
	Name       string                 `json:"name,omitzero" doc:"What the position is called."`
	Extensions Extensions             `json:"extensions,omitzero"`
}

// locatorTypes07 is each kind's type, in the order the schema joins them and Locator07 declares
// them: a row's index is its field's.
var locatorTypes07 = []struct {
	kind LocatorKind
	typ  reflect.Type
}{
	{LocatorLines, reflect.TypeFor[LinesLocator]()},
	{LocatorRecord, reflect.TypeFor[RecordLocator]()},
	{LocatorRegion, reflect.TypeFor[RegionLocator]()},
	{LocatorSource, reflect.TypeFor[SourceLocator]()},
	{LocatorQuery, reflect.TypeFor[QueryLocator]()},
	{LocatorWeb, reflect.TypeFor[WebLocator]()},
	{LocatorComputed, reflect.TypeFor[ComputedLocator]()},
	{LocatorDerived, reflect.TypeFor[DerivedLocator]()},
}

// Locator07 says where something is: exactly one kind is set. The zero value is a locator of
// unknown kind, which a lenient reader yields for a kind it does not recognise; it resolves
// nowhere and is never written.
type Locator07 struct {
	Lines    *LinesLocator
	Record   *RecordLocator
	Region   *RegionLocator
	Source   *SourceLocator
	Query    *QueryLocator
	Web      *WebLocator
	Computed *ComputedLocator
	Derived  *DerivedLocator
}

// DescribeKind is what the kind set means at 0.7.0, its kind struct's own doc tag.
func (l Locator07) DescribeKind() string {
	k := l.Kind()
	for _, e := range locatorTypes07 {
		if e.kind == k {
			f, _ := e.typ.FieldByName("Kind")
			return f.Tag.Get("doc")
		}
	}
	return k.Describe()
}

// Kind is the kind set; LocatorUnknown when none is. LocatorKind is shared with 0.x for its words
// alone, so its Describe states 0.x's meanings; DescribeKind states this kind's.
func (l Locator07) Kind() LocatorKind {
	if i := l.setRow(); i >= 0 {
		return locatorTypes07[i].kind
	}
	return LocatorUnknown
}

// Extensions is the extensions of the kind set; nil when none is.
func (l Locator07) Extensions() Extensions {
	switch {
	case l.Lines != nil:
		return l.Lines.Extensions
	case l.Record != nil:
		return l.Record.Extensions
	case l.Region != nil:
		return l.Region.Extensions
	case l.Source != nil:
		return l.Source.Extensions
	case l.Query != nil:
		return l.Query.Extensions
	case l.Web != nil:
		return l.Web.Extensions
	case l.Computed != nil:
		return l.Computed.Extensions
	case l.Derived != nil:
		return l.Derived.Extensions
	}
	return nil
}

// setRow is the row of locatorTypes07 whose field is set; -1 when none is.
func (l Locator07) setRow() int {
	v := reflect.ValueOf(l)
	for i := range locatorTypes07 {
		if !v.Field(i).IsNil() {
			return i
		}
	}
	return -1
}

// MarshalJSON writes the kind set; a locator of no kind is refused, as unknown is read, never
// written.
func (l Locator07) MarshalJSON() ([]byte, error) {
	i := l.setRow()
	if i < 0 {
		return nil, errors.New("locator: unknown is read, never written")
	}
	return json.Marshal(reflect.ValueOf(l).Field(i).Interface())
}

// UnmarshalJSON reads the kind "kind" names; an unrecognised kind leaves the locator of unknown
// kind, and a null states nothing.
func (l *Locator07) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	kind, err := StatedLocatorKind(b)
	if err != nil {
		return err
	}
	*l = Locator07{}
	for i, k := range locatorTypes07 {
		if k.kind != kind {
			continue
		}
		set := reflect.New(k.typ)
		reflect.ValueOf(l).Elem().Field(i).Set(set)
		into := set.Interface()
		if q, ok := into.(*QueryLocator); ok {
			into = (*plain)(q)
		}
		return json.Unmarshal(b, into)
	}
	return nil
}

// checkTree walks the object against the type its kind names; a kind that is no word of the union
// is refused.
func (Locator07) checkTree(v any, stated int64) *keyError {
	obj, ok := v.(map[string]any)
	if !ok {
		return notAnObject(v)
	}
	word, present := obj["kind"]
	if !present {
		return &keyError{msg: "missing required key \"kind\"; write " + OneOf(locatorKindWords07())}
	}
	for _, k := range locatorTypes07 {
		if word == k.kind.String() {
			return checkKeys(v, k.typ, stated)
		}
	}
	return (&keyError{msg: fmt.Sprintf("%s is not a locator kind; write %s", refusedWord(word), OneOf(locatorKindWords07()))}).in(".kind")
}

func (Locator07) takes() string { return "an object" }

func locatorKindWords07() []string {
	out := make([]string, len(locatorTypes07))
	for i, k := range locatorTypes07 {
		out[i] = k.kind.String()
	}
	return out
}

// schemaDef joins every kind's definition by oneOf.
func (Locator07) schemaDef(g *schemaGen) map[string]any {
	var oneOf []any
	for _, k := range locatorTypes07 {
		oneOf = append(oneOf, g.of(k.typ))
	}
	return map[string]any{"description": "Where something is, in the artifact's own numbering. kind says which definition applies.", "oneOf": oneOf}
}
