package rcacontract

import (
	"errors"
	"fmt"
	"io"
	"reflect"
)

// VersionError1 is a document that decoded and states a spec_version or $schema the 1.x reader
// does not read. VersionRefused and SchemaRefused identify which field(s) failed so callers do not
// need a second decode to classify the refusal. From DecodeStrict1 it carries the decoded document.
type VersionError1 struct {
	versionRefusal
	VersionRefused bool
	SchemaRefused  bool
	Document       Document07
}

var versionAdvice1 = fmt.Sprintf("; write %q, the version the schema states", SpecVersion1)

// versionWhy1 is why the 1.x reader does not read spec_version v, or "".
// Under rule 2.4, both strict and lenient 1.x readers reject any major other than 1 (including 0.x and 2.x).
func versionWhy1(v string) string {
	switch m := semver.FindStringSubmatch(v); {
	case m == nil:
		return fmt.Sprintf("spec_version %q is not a MAJOR.MINOR.PATCH version without a leading v", Clip(v))
	case m[1] != specMajor1:
		return fmt.Sprintf("spec_version %q is major %s, and this reader reads major %s", Clip(v), Clip(m[1]), specMajor1)
	}
	return ""
}

// versionWhy1Strict refuses malformed versions, other majors, and any 1.x version newer than SpecVersion1.
func versionWhy1Strict(v string) string {
	if w := versionWhy1(v); w != "" {
		return w
	}
	if at, ok := versionOrderMajor(v, SpecMajor1); ok {
		maxAt, _ := versionOrderMajor(SpecVersion1, SpecMajor1)
		if at > maxAt {
			return fmt.Sprintf("spec_version %q is newer than %s, which this strict reader validates", Clip(v), SpecVersion1)
		}
	}
	return ""
}

// DecodeStrict1 reads one RCAfile 1.x document strictly: undefined keys or enum words, missing
// required keys, nulls in typed fields, out-of-bounds values, duplicate keys, trailing JSON,
// other major versions (including 0.x and 2.x), versions newer than SpecVersion1, and non-1.x
// $schema URIs (including urn:rca-report:schema:0) are refused. Refused on version/$schema alone,
// it returns *VersionError1 carrying the decoded document.
func DecodeStrict1(r io.Reader) (Document07, error) {
	raw, err := readBounded07(r)
	if err != nil {
		return Document07{}, err
	}
	vErr, sErr, err := strictTreeFor(raw, reflect.TypeFor[Document07](), SpecMajor1, SchemaID1, nil, versionWhy1Strict, versionAdvice1)
	if err != nil {
		return Document07{}, err
	}
	version := errors.Join(vErr, sErr)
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
		return Document07{}, &VersionError1{
			versionRefusal: versionRefusal{why: version},
			VersionRefused: vErr != nil,
			SchemaRefused:  sErr != nil,
			Document:       d,
		}
	}
	return d, nil
}

// DecodeLenient1 reads any RCAfile 1.x document leniently: unknown keys are ignored, unrecognized
// enum words read as unknown, and null fields read as absent. Under rule 2.4, documents of any
// other major version (including 0.x and 2.x) are refused with *VersionError1 carrying no document.
func DecodeLenient1(r io.Reader) (Document07, error) {
	raw, err := readBounded07(r)
	if err != nil {
		return Document07{}, err
	}
	stated, err := StatedVersion(raw)
	if err != nil {
		return Document07{}, err
	}
	if w := versionWhy1(stated); w != "" {
		return Document07{}, &VersionError1{
			versionRefusal: versionRefusal{why: errors.New("rcacontract: " + w)},
			VersionRefused: true,
		}
	}
	return decodeOne[Document07](raw)
}

// UpgradeTo1 stamps a 0.7-shaped document with RCAfile 1.0.0's schema URI and spec_version.
// Because 1.0.0 freezes 0.7.1's wire shape (relaxing only Level 3 tests for non-cause conclusions),
// no field renames are needed.
func UpgradeTo1(d Document07) Document07 {
	d.Schema = SchemaID1
	d.SpecVersion = SpecVersion1
	return d
}
