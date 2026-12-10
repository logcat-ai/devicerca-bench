package rcacontract

import (
	"bytes"
	_ "embed"
	"fmt"
	"reflect"
)

//go:embed report-0.7.schema.json
var schemaJSON07 []byte

// Schema07 is the committed JSON Schema (2020-12) for SpecVersion07, which rcafile.org serves.
// Each earlier 0.7 patch's schema is what GenerateSchema07At derives at it, pinned in
// schemaDigests.
func Schema07() []byte { return bytes.Clone(schemaJSON07) }

// SchemaDigest07 is the pinned digest of Schema07.
func SchemaDigest07() string { return schemaDigests[SpecVersion07] }

// versionPattern07 is the versions the 0.7 shape reads: any 0.x.y from 0.7.0.
var versionPattern07 = "^" + specMajor + `\.([7-9]|[1-9][0-9]+)` + patchRest

// GenerateSchema07 derives the SpecVersion07 JSON Schema from the Go types, by GenerateSchema's rules.
func GenerateSchema07() ([]byte, error) { return GenerateSchema07At(SpecVersion07) }

// GenerateSchema07At derives the schema of 0.7 patch version, listing only the words it defines.
func GenerateSchema07At(version string) ([]byte, error) {
	root, err := schemaRoot(reflect.TypeFor[Document07](), SpecMajor, SchemaID, Stability, versionPattern07, version, fmt.Sprintf(
		"The version of this report format the document follows: write %q. "+
			"Every reader refuses another major. A strict reader reads only the keys and words its own version defines; "+
			"a lenient reader reads an earlier 0.x document through the upgrade to this version.", version))
	if err != nil {
		return nil, err
	}
	schema := root["properties"].(map[string]any)["$schema"].(map[string]any)
	schema["enum"] = append([]string{"", SchemaID}, retiredSchemaIDs...)
	return encodeSchema(root)
}
