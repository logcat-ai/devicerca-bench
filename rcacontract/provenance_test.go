package rcacontract

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// 0.3.0 states, on every locus step, whether the files print its name
// (printed) or the report placed the cause there without the files printing
// it (stated). A 0.3.0 document must state it; an earlier one does not, and
// may not carry the key its version does not define.
func TestALocusStepStatesItsProvenanceFrom030(t *testing.T) {
	raw := fixture(t, "v030-additions")
	d, err := DecodeStrict(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("the 0.3.0 fixture: %v", err)
	}
	if got := d.Conclusion.Locus; got[0].Provenance != ProvenancePrinted || got[1].Provenance != ProvenanceStated {
		t.Errorf("the conclusion's locus reads %+v", got)
	}
	out, err := json.Marshal(d)
	if err != nil || !sameJSON(t, raw, out) {
		t.Errorf("the 0.3.0 fixture does not round-trip (%v)", err)
	}

	unstated := strings.Replace(string(raw), `, "provenance": "stated"`, "", 1)
	if _, err := DecodeStrict(strings.NewReader(unstated)); err == nil || !strings.Contains(err.Error(), `missing required key "provenance"`) {
		t.Errorf("a 0.3.0 step stating no provenance: %v", err)
	}
	if _, err := DecodeLenient(strings.NewReader(unstated)); err != nil {
		t.Errorf("a lenient reader refused a step stating no provenance: %v", err)
	}
	unknownWord := strings.Replace(string(raw), `"provenance": "stated"`, `"provenance": "unknown"`, 1)
	if _, err := DecodeStrict(strings.NewReader(unknownWord)); err == nil || !strings.Contains(err.Error(), "provenance") {
		t.Errorf("a 0.3.0 step written unknown: %v", err)
	}

	if _, err := DecodeStrict(bytes.NewReader(fixture(t, "v020-additions"))); err != nil {
		t.Errorf("a 0.2.0 document, whose steps state none: %v", err)
	}
	early := strings.Replace(string(raw), `"spec_version": "0.3.0"`, `"spec_version": "0.2.0"`, 1)
	if _, err := DecodeStrict(strings.NewReader(early)); err == nil || !strings.Contains(err.Error(), `"provenance" is defined from 0.3.0`) {
		t.Errorf("a 0.2.0 document carrying provenance: %v", err)
	}

	// A step of unknown provenance is written with none, which a 0.3.0 reader refuses.
	if b, err := json.Marshal(LocusStep{Level: LocusLevel(locusLevels.parse([]byte("process"))), Value: "proc"}); err != nil || strings.Contains(string(b), "provenance") {
		t.Errorf("a step of unknown provenance was written as %s (%v)", b, err)
	}
}

// The schema requires provenance on a step: it is the 0.3.0 schema.
func TestTheSchemaRequiresAStepsProvenance(t *testing.T) {
	var s struct {
		Defs map[string]struct {
			Required []string `json:"required"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(Schema(), &s); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(s.Defs["LocusStep"].Required, ","), "provenance") {
		t.Errorf("LocusStep requires %v", s.Defs["LocusStep"].Required)
	}
}
