package rcacontract

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// 0.4.0 states, on a cause, where the failure was reported apart from where
// the cause sits. A 0.4.0 cause may state it (empty for none) or leave it
// absent, which states nothing, so a writer that never places a report is
// read; no other conclusion and no earlier document carries it.
func TestACauseStatesWhereItWasReportedFrom040(t *testing.T) {
	raw := fixture(t, "v040-additions")
	d, err := DecodeStrict(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("the 0.4.0 fixture: %v", err)
	}
	if got := d.Conclusion.ReportedAt; len(got) != 1 || got[0].Value != "func_gamma" || got[0].Provenance != ProvenancePrinted {
		t.Errorf("the conclusion's reported-at reads %+v", got)
	}
	if out, err := json.Marshal(d); err != nil || !sameJSON(t, raw, out) {
		t.Errorf("the 0.4.0 fixture does not round-trip (%v)", err)
	}
	reported := `"reported_at": [
      { "level": "function", "value": "func_gamma", "provenance": "printed" }
    ],`
	if !strings.Contains(string(raw), reported) {
		t.Fatal("the fixture no longer spells its reported-at list as this test edits it")
	}
	cases := map[string]struct {
		doc  string
		want string // "" decodes
	}{
		"none stated":         {strings.Replace(string(raw), reported, `"reported_at": [],`, 1), ""},
		"absent on a cause":   {strings.Replace(string(raw), reported, "", 1), ""},
		"on another state":    {strings.Replace(string(raw), `"state": "cause"`, `"state": "undetermined"`, 1), "stated with a cause alone"},
		"on a 0.3.0 document": {strings.Replace(string(raw), `"spec_version": "0.4.0"`, `"spec_version": "0.3.0"`, 1), "defined from 0.4.0"},
	}
	for name, c := range cases {
		_, err := DecodeStrict(strings.NewReader(c.doc))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	absent := strings.Replace(string(raw), reported, "", 1)
	if _, err := DecodeStrict(strings.NewReader(strings.Replace(absent, `"spec_version": "0.4.0"`, `"spec_version": "0.3.0"`, 1))); err != nil {
		t.Errorf("a 0.3.0 cause, which states none: %v", err)
	}
}
