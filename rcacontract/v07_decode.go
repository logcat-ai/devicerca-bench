package rcacontract

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
)

// DecodeStrict07 reads one document as 0.7.0 defines it, by the rules DecodeStrict applies to
// 0.x: a key or word 0.7.0 does not define, a required key missing, a null where the schema takes
// a value, a value outside its bounds, another major, a version before 0.7.0, a key stated twice in
// one object or anything after the document is refused (rules07 says what else). The version and
// $schema are judged once: refused alone, they are a *VersionError07 carrying the decoded document.
// The document returned beside any other error is empty.
func DecodeStrict07(r io.Reader) (Document07, error) {
	raw, err := readBounded07(r)
	if err != nil {
		return Document07{}, err
	}
	version, err := strictTree(raw, reflect.TypeFor[Document07](), versionWhy07, versionAdvice07)
	if err != nil {
		return Document07{}, err
	}
	if err := refuseDuplicateKeys(raw); err != nil {
		return Document07{}, errors.Join(err, version)
	}
	d, err := decodeOne[Document07](raw)
	if err != nil {
		return Document07{}, errors.Join(err, version)
	}
	if err := d.rules07(); err != nil {
		return Document07{}, errors.Join(err, version)
	}
	if version != nil {
		return Document07{}, &VersionError07{versionRefusal: versionRefusal{why: version}, Document: d}
	}
	return d, nil
}

// DecodeLenient07 reads any 0.x document as a consumer must: a document before 0.7.0 is read by
// DecodeLenient and upgraded (Upgrade), so its renamed fields are carried rather than dropped; one
// of 0.7.0 or later ignores keys it does not define, reads an unrecognised word as unknown, a null
// field as not stated and a null in a list or map as an entry stating nothing. Another major, or
// anything after the document, is refused; a refused version is a *VersionError07 carrying no
// document.
func DecodeLenient07(r io.Reader) (Document07, error) {
	d, _, err := DecodeLenient07Record(r)
	return d, err
}

// DecodeLenient07Record is DecodeLenient07 saying which path read the document: what the upgrade
// did to one before 0.7.0, nil for one read directly.
func DecodeLenient07Record(r io.Reader) (Document07, *UpgradeRecord, error) {
	raw, err := readBounded07(r)
	if err != nil {
		return Document07{}, nil, err
	}
	stated, err := StatedVersion(raw)
	if err != nil {
		return Document07{}, nil, err
	}
	if w := versionWhy(stated); w != "" {
		return Document07{}, nil, &VersionError07{versionRefusal: versionRefusal{why: errors.New("rcacontract: " + w)}}
	}
	if before07(stated) {
		old, err := decodeRaw(raw, false)
		if err != nil {
			return Document07{}, nil, err
		}
		up, rec := Upgrade(old)
		return up, &rec, nil
	}
	d, err := decodeOne[Document07](raw)
	return d, nil, err
}

// ReadsAs07 says a document stating spec_version v is read as 0.7.0: of this major, and not
// before 0.7.0. The one answer every reader choosing between the 0.x and 0.7.0 shapes asks.
func ReadsAs07(v string) bool { return versionWhy(v) == "" && !before07(v) }

// StatedVersion is the spec_version raw states, as written, empty where it states none; an error
// where raw is not JSON or the value is no string.
func StatedVersion(raw []byte) (string, error) {
	var head struct {
		SpecVersion string `json:"spec_version"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return "", fmt.Errorf("rcacontract: decoding: %w", err)
	}
	return head.SpecVersion, nil
}

// before07 says a version of this major states a minor before 0.7.0, whatever its patch (minorOf,
// which holds a number too large to hold as the largest).
func before07(v string) bool {
	n, ok := minorOf(v)
	return ok && n < minor07
}

// ErrTooManyValues is a document over MaxDocumentValues.
var ErrTooManyValues = errors.New("rcacontract: document exceeds MaxDocumentValues")

// CheckValues refuses a document over MaxDocumentValues, counting without decoding.
func CheckValues(raw []byte) error {
	if countValues(raw) > MaxDocumentValues {
		return ErrTooManyValues
	}
	return nil
}

// countValues counts b's JSON values outside strings: one, plus one per object or list opened and
// per comma. It reads JSON that is not valid too, and never counts low.
func countValues(b []byte) int {
	n, inString, escaped := 1, false, false
	for _, c := range b {
		switch {
		case inString:
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
		case c == '"':
			inString = true
		case c == '{', c == '[', c == ',':
			n++
		}
	}
	return n
}

// readBounded07 reads one document within both of 0.7.0's bounds.
func readBounded07(r io.Reader) ([]byte, error) {
	raw, err := readBounded(r)
	if err != nil {
		return nil, err
	}
	if err := CheckValues(raw); err != nil {
		return nil, err
	}
	return raw, nil
}

// maxPathSteps is how many of the innermost steps a duplicate key's refusal names.
const maxPathSteps = 7

// pathStep is one step down to the value a keyWalk is reading: a key, or a list index with
// inList set.
type pathStep struct {
	key    string
	index  int
	inList bool
}

// keyWalk reads a document's tokens, holding the path to the value it is in.
type keyWalk struct {
	dec  *json.Decoder
	path []pathStep
}

// refuseDuplicateKeys refuses a key stated twice in one object, which encoding/json merges into
// one value the tree walk sees only the last of. It runs after the tree decode, whose depth limit
// bounds its recursion.
func refuseDuplicateKeys(raw []byte) error {
	w := keyWalk{dec: json.NewDecoder(bytes.NewReader(raw))}
	return w.value()
}

func (w *keyWalk) token() (json.Token, error) {
	tok, err := w.dec.Token()
	if err != nil {
		return nil, fmt.Errorf("rcacontract: decoding: %w", err)
	}
	return tok, nil
}

func (w *keyWalk) value() error {
	tok, err := w.token()
	if err != nil {
		return err
	}
	switch tok {
	case json.Delim('{'):
		return w.object()
	case json.Delim('['):
		return w.list()
	}
	return nil
}

func (w *keyWalk) object() error {
	var keys map[string]bool
	for w.dec.More() {
		tok, err := w.token()
		if err != nil {
			return err
		}
		key := tok.(string)
		if keys[key] {
			return fmt.Errorf("rcacontract: %s: key %q is stated twice", w.at(), Clip(key))
		}
		if keys == nil {
			keys = map[string]bool{}
		}
		keys[key] = true
		if err := w.within(pathStep{key: key}); err != nil {
			return err
		}
	}
	_, err := w.token()
	return err
}

func (w *keyWalk) list() error {
	for i := 0; w.dec.More(); i++ {
		if err := w.within(pathStep{index: i, inList: true}); err != nil {
			return err
		}
	}
	_, err := w.token()
	return err
}

// within reads the next value one step further down.
func (w *keyWalk) within(s pathStep) error {
	w.path = append(w.path, s)
	err := w.value()
	w.path = w.path[:len(w.path)-1]
	return err
}

// at is where the walk stands, naming at most its innermost maxPathSteps steps.
func (w *keyWalk) at() string {
	var b strings.Builder
	b.WriteString("$")
	steps := w.path
	if len(steps) > maxPathSteps {
		b.WriteString("…")
		steps = steps[len(steps)-maxPathSteps:]
	}
	for _, s := range steps {
		if s.inList {
			fmt.Fprintf(&b, "[%d]", s.index)
		} else {
			b.WriteString("." + Clip(s.key))
		}
	}
	return b.String()
}

// readBounded reads one document, refusing one over MaxDocumentBytes.
func readBounded(r io.Reader) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxDocumentBytes+1))
	if err != nil {
		return nil, fmt.Errorf("rcacontract: reading: %w", err)
	}
	if len(raw) > MaxDocumentBytes {
		return nil, ErrTooLarge
	}
	return raw, nil
}

// decodeOne decodes raw into T, refusing anything after the document.
func decodeOne[T any](raw []byte) (T, error) {
	var d, none T
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&d); err != nil {
		return none, fmt.Errorf("rcacontract: decoding: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return none, ErrTrailingJSON
	}
	return d, nil
}

// VersionError07 is a document that decoded and states a spec_version or $schema the 0.7.0 reader
// does not read. From DecodeStrict07 it carries the document.
type VersionError07 struct {
	versionRefusal
	Document Document07
}

var versionAdvice07 = fmt.Sprintf("; write %q, the version the schema states", SpecVersion07)

// versionWhy07 is why the strict 0.7.0 reader does not read spec_version v, or "". A minor before
// 0.7.0 names keys this shape renamed, so reading it here would drop them.
func versionWhy07(v string) string {
	if w := versionWhy(v); w != "" {
		return w
	}
	if before07(v) {
		return fmt.Sprintf("spec_version %q is before %s, whose keys this reader does not define", Clip(v), SpecVersion070)
	}
	return ""
}

// rules07 is what a strict reader holds a 0.7.0 document to beyond its keys, words and bounds; the
// replay test's table says which of these the schema also states.
func (d Document07) rules07() error {
	if c := d.Conclusion; c != nil {
		if err := checkChain(len(c.Chain), func(i int) (int, bool) { return c.Chain[i].Order, c.Chain[i].Role.IsRoot() }); err != nil {
			return err
		}
		if c.ReportedAt != nil && !c.State.IsCause() {
			return errors.New("rcacontract: $.conclusion.reported_at: reported_at is stated with a cause alone")
		}
	}
	for i, f := range d.Fixes {
		if err := checkUpstream(i, f.Upstream); err != nil {
			return err
		}
		if f.At != nil {
			if err := f.At.checkRange("fixes", i); err != nil {
				return err
			}
		}
	}
	for i, a := range d.Answers {
		switch {
		case !a.State.IsStated() && a.Basis != AnswerBasis07Unknown:
			return fmt.Errorf("rcacontract: $.answers[%d].basis: basis is stated with a stated answer alone", i)
		case a.State.IsStated() && a.Basis == AnswerBasis07Unknown:
			return fmt.Errorf("rcacontract: $.answers[%d].basis: a stated answer states its basis; write %s", i, OneOf(answerBases07.words()))
		}
	}
	for i, t := range d.Tests {
		for j, o := range t.Outcomes {
			if o.Verdict == VerdictFalsified && strings.TrimSpace(o.Reason) == "" {
				return fmt.Errorf("rcacontract: $.tests[%d].outcomes[%d].reason: a falsified outcome states its reason", i, j)
			}
		}
	}
	for i, e := range d.Evidence {
		if err := e.At.checkRange("evidence", i); err != nil {
			return err
		}
	}
	return nil
}

// checkRange refuses a lines or source locator, the at of entry i of list, whose end is before its
// start, which JSON Schema cannot state.
func (l Locator07) checkRange(list string, i int) error {
	var start, end int
	switch {
	case l.Lines != nil:
		start, end = l.Lines.Start, l.Lines.End
	case l.Source != nil:
		start, end = l.Source.Start, l.Source.End
	default:
		return nil
	}
	if end < start {
		return fmt.Errorf("rcacontract: $.%s[%d].at.end: %d is before start %d", list, i, end, start)
	}
	return nil
}
