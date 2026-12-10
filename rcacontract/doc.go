// Package rcacontract is RCAfile, the root-cause report contract: one JSON document
// stating what a root-cause analysis concluded, the ranked causes it weighed,
// the tests that told them apart, the evidence with locators a reader resolves
// on their own copy of the files, and what could not be read.
//
// It depends on the Go standard library only (TestPackageImportsOnlyStdlib),
// so it can be vendored by any producer or consumer unchanged.
//
// # Reading rules
//
//   - An absent field is not stated; an empty array states none.
//   - Every enum's zero value is unknown. An unrecognised word reads as
//     unknown, and unknown is never read as the reassuring answer: an unknown
//     conclusion is never a cause, an unknown look never found nothing, an
//     unknown standing is never consistent with the tests. Producers write
//     unknown only as a look's result.
//   - DecodeStrict refuses a key, or an enum word, this version does not
//     define, and a null where the schema takes a value, as the schema does;
//     DecodeLenient ignores the key, reads the word as unknown, a null field as
//     not stated and a null in a list or map as an entry stating nothing. Both
//     refuse another major version, as a *VersionError:
//     the strict one returns the decoded document beside it and says the
//     version to write, the lenient one returns no document.
//   - Extensions live under one extensions object per node, keyed by
//     reverse domain name; the ai.logcat prefix is reserved.
//
// The normative artifact is the generated JSON Schema (Schema), whose digest
// is pinned to SpecVersion.
//
// # 0.7.0
//
// 0.7.0 renames and removes fields, so it cannot share 0.x's types: it is
// Document07 and the v07_* files, read by DecodeStrict07 and DecodeLenient07,
// with its own schema (Schema07). Upgrade carries any decoded 0.x document to
// it, so stored documents read without a data migration. A type or enum whose
// shape and meanings did not change is shared; one that changed carries the
// 07 suffix where a 0.x type holds the name.
//
// From 0.7.1 a word is defined by patch as well as minor (vocab since,
// versionAt): SpecVersion07 is the 0.7 line's latest patch, a strict reader at
// 0.7.0 refuses path, and GenerateSchema07At generates each patch's schema,
// 0.7.0's byte for byte as published.
package rcacontract

// SpecVersion is the contract's SemVer, without a leading v.
const SpecVersion = "0.6.0"

// SpecMajor is SpecVersion's major (pinned by TestSpecMajorIsSpecVersionsMajor);
// a document of another major is refused.
const SpecMajor = 0

// Stability is the stability every field carries at this version.
const Stability = "development"

// FormatName is the format's public name, and FileExtension the extension an
// RCAfile document is saved under.
const (
	FormatName    = "RCAfile"
	FileExtension = ".rca.json"
)

// SchemaID is the schema's $id, its canonical address, carrying the major
// alone, so every document from 0.2.0 on names the same schema. A lenient
// reader reads any 0.x.y document; a strict reader reads one by the minor it
// states, refusing a key or word that minor does not define.
const SchemaID = "https://rcafile.org/schema/0/rcafile.schema.json"

// retiredSchemaIDs are $id values documents were written under before the
// format was named; a reader reads them as SchemaID, a producer never writes
// them.
var retiredSchemaIDs = []string{"urn:rca-report:schema:0"}

// MaxDocumentBytes bounds one encoded document; both decoders enforce it
// before decoding.
const MaxDocumentBytes = 8 << 20

// MaxDocumentValues bounds the JSON values one document may hold; the 0.7.0 readers enforce it
// before decoding (CheckValues), so a crafted file cannot exhaust a reader that holds a decoded
// copy and an upgraded one. Measured 2026-11-04 on the costliest shape found (a list of empty
// evidence objects, read leniently then strictly, on wasm32): 512 Ki values took 607 MiB from the
// system, 1 Mi took 1 GiB. A report built to 8 MiB from the site's examples with log-line quotes
// holds about 335 Ki values (25 bytes each).
const MaxDocumentValues = 512 << 10
