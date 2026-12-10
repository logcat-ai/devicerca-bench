// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/logcat-ai/devicerca-bench/rcascore"
)

const validReport = `{
  "$schema": "urn:rca-report:schema:0",
  "spec_version": "0.1.0",
  "producer": { "name": "example-producer", "version": "0.0.1" },
  "disclosure": "full",
  "question": { "text": "Why did the service restart?", "asks_cause": true },
  "members": [ { "id": "m1", "label": "File 1", "name": "capture-a.log", "state": "answered" } ],
  "conclusion": {
    "state": "cause",
    "statement": "Two worker threads each held a lock the other waited for, and a watchdog restarted the service.",
    "mechanism": "deadlock",
    "locus": [
      { "level": "member", "value": "File 1" },
      { "level": "process", "value": "proc-alpha" },
      { "level": "function", "value": "handle_event" }
    ],
    "onset": "2000-01-01T00:00:10Z",
    "confidence": "medium"
  },
  "candidates": [
    {
      "id": "C1",
      "claim": "Two worker threads wait on each other's locks.",
      "rank": 1,
      "mechanism": "deadlock",
      "locus": [ { "level": "process", "value": "proc-alpha" } ]
    }
  ]
}
`

func folder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "item-0.rca.json"), []byte(validReport), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join("testdata", "reports"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		blob, err := os.ReadFile(filepath.Join("testdata", "reports", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), blob, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestValidateListsEachReport(t *testing.T) {
	var out, errs bytes.Buffer
	code := run([]string{"validate", "-reports", folder(t)}, &out, &errs)
	prefix := "the contract document does not validate: rcacontract: "
	want := "valid item-0.rca.json level=answer\n" +
		"invalid item-a.rca.json " + prefix + "$.producer: a JSON string, not an object\n" +
		"invalid item-b.rca.json " + prefix + "$.conclusion: a JSON number, not an object\n" +
		"invalid item-c.rca.json " + prefix + "decoding: invalid character 'h' in literal true (expecting 'r')\n" +
		"other notes.txt\n" +
		"reports=4 valid=1 invalid=3 other_files=1\n"
	if code != 1 || out.String() != want || errs.Len() != 0 {
		t.Errorf("validate exited %d, printed\n%s\nwant 1 and\n%s\nstderr: %s", code, out.String(), want, errs.String())
	}
}

func TestValidateQuotesAFileNameThatCouldForgeALine(t *testing.T) {
	dir := t.TempDir()
	name := "evil\nvalid forged"
	if err := os.WriteFile(filepath.Join(dir, name+rcascore.ReportSuffix), []byte(validReport), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if code := run([]string{"validate", "-reports", dir}, &out, &errs); code != 0 {
		t.Fatalf("validate exited %d: %q %q", code, out.String(), errs.String())
	}
	if want := "valid " + strconv.Quote(name+rcascore.ReportSuffix) + " level=answer\nreports=1 valid=1 invalid=0 other_files=0\n"; out.String() != want {
		t.Errorf("printed %q, want %q", out.String(), want)
	}
}

func TestValidatePassesAValidFolder(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "item-0.rca.json"), []byte(validReport), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if code := run([]string{"validate", "-reports", dir}, &out, &errs); code != 0 || out.String() != "valid item-0.rca.json level=answer\nreports=1 valid=1 invalid=0 other_files=0\n" {
		t.Errorf("validate exited %d, printed %q, stderr %q", code, out.String(), errs.String())
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"validate"}, {"grade"}, {"validate", "-reports", "x", "extra"}} {
		var out, errs bytes.Buffer
		if code := run(args, &out, &errs); code != 2 || out.Len() != 0 {
			t.Errorf("%q exited %d printing %q", args, code, out.String())
		}
	}
}
