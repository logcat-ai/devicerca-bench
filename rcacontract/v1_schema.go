package rcacontract

import (
	"bytes"
	_ "embed"
	"fmt"
	"reflect"
)

// SpecVersion1 is the 1.x format's current SemVer, without a leading v.
const SpecVersion1 = "1.0.0"

// SpecMajor1 is SpecVersion1's major; 1.x readers reject any other major in both modes (rule 2.4).
const SpecMajor1 = 1

// Stability1 is the stability carried by 1.x schemas.
const Stability1 = "stable"

// SchemaID1 is the canonical $id for all 1.x RCAfile documents.
const SchemaID1 = "https://rcafile.org/schema/1/rcafile.schema.json"

//go:embed report-1.0.schema.json
var schemaJSON1 []byte

// Schema1 is the committed JSON Schema (2020-12) for SpecVersion1, which rcafile.org serves at /schema/1/.
func Schema1() []byte { return bytes.Clone(schemaJSON1) }

// SchemaDigest1 is the pinned SHA-256 digest of Schema1.
func SchemaDigest1() string { return schemaDigests[SpecVersion1] }

var (
	specMajor1      = fmt.Sprint(SpecMajor1)
	versionPattern1 = "^" + specMajor1 + semverRest
)

// GenerateSchema1 derives the SpecVersion1 JSON Schema from the Go types.
func GenerateSchema1() ([]byte, error) { return GenerateSchema1At(SpecVersion1) }

// GenerateSchema1At derives the schema of 1.x version, listing only the words it defines.
func GenerateSchema1At(version string) ([]byte, error) {
	root, err := schemaRoot(reflect.TypeFor[Document07](), SpecMajor1, SchemaID1, Stability1, versionPattern1, version, fmt.Sprintf(
		"The version of this report format the document follows: write %q. "+
			"Every reader refuses another major. A lenient reader of major %d reads any %d.x.y document; "+
			"a strict reader reads only the keys and words its own version defines.", version, SpecMajor1, SpecMajor1))
	if err != nil {
		return nil, err
	}
	schema := root["properties"].(map[string]any)["$schema"].(map[string]any)
	schema["enum"] = []string{"", SchemaID1}
	return encodeSchema(root)
}
