// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
	"github.com/logcat-ai/devicerca-bench/rcascore"
)

func gradeKey() rcascore.PublicKey {
	k := benchscore.Key{
		Kind: benchscore.ItemKindRootCause, Surface: benchscore.SurfacePacketCapture, Question: "question one",
		Mechanism: benchscore.MechResourceExhaustion, Repaired: benchscore.LocusRef{Coordinates: []string{"endpoint-a", "proto-x", "flow-1"}},
		Facts:   []benchscore.Fact{{ID: "f1", Kind: benchscore.FactKindCount, Ask: "how many of thing one?", Value: "3", Command: "cmd one"}},
		Verdict: "verdict one", Source: benchscore.KeySourceHandLabelled, Difficulty: benchscore.DifficultyExplicit,
	}
	pk := rcascore.PublicKey{Key: k, Sensitivity: benchscore.SensitivityPublic, ArtifactSHA256: strings.Repeat("a", 64)}
	pk.ItemID = benchscore.ComputeItemID(pk.ArtifactSHA256, k)
	pk.Schema, _ = benchscore.PublicSchema(benchscore.SchemaVersion)
	return pk
}

func gradeReport(t *testing.T, m benchscore.Mechanism) []byte {
	t.Helper()
	c := gradeKey().Repaired.Coordinates
	locus := []map[string]string{{"level": "endpoint", "value": c[0], "provenance": "printed"},
		{"level": "protocol", "value": c[1], "provenance": "printed"}, {"level": "flow", "value": c[2], "provenance": "stated"}}
	doc := map[string]any{
		"spec_version": rcacontract.SpecVersion, "producer": map[string]any{"name": "example-producer"}, "disclosure": "full",
		"members": []any{map[string]any{"id": "file-1", "label": "Capture A", "name": "capture.pcap"}},
		"conclusion": map[string]any{"state": "cause", "statement": "[the cause]", "mechanism": string(m), "locus": locus,
			"reported_at": []any{}, "verified": "checked", "rests_on": []string{"finding-a"}, "basis": "rivals_remain"},
		"candidates": []any{map[string]any{"id": "hyp-a", "claim": "[the cause]", "rank": 1, "mechanism": string(m), "locus": locus}},
		"findings":   []any{map[string]any{"id": "finding-a", "claim": "[a finding]", "evidence": []string{"ev-a"}}},
		"claims":     []any{map[string]any{"id": "answer/s1", "text": "[an assertion]", "evidence": []string{"ev-a"}}},
		"evidence": []any{map[string]any{"id": "ev-a", "at": map[string]any{"kind": "lines", "member": "file-1", "ref": "capture.pcap:2", "start": 2, "end": 2},
			"quote": "proc refused handle", "quote_state": "included"}},
		"absences": []any{},
		"coverage": []any{map[string]any{"member": "file-1", "state": "complete"}},
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func gradeFolders(t *testing.T, grading bool, reports map[string][]byte) (items, answers string, name string) {
	t.Helper()
	return gradeFoldersOf(t, gradeKey(), rcacontract.SpecVersion, grading, reports)
}

func gradeFoldersOf(t *testing.T, pk rcascore.PublicKey, asked string, grading bool, reports map[string][]byte) (items, answers string, name string) {
	t.Helper()
	name = benchscore.KeyStem(pk.ItemID)
	items, answers = t.TempDir(), t.TempDir()
	dir := filepath.Join(items, name)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeJSON(t, filepath.Join(dir, rcascore.KeyFile), pk)
	writeJSON(t, filepath.Join(dir, rcascore.QuestionFile), rcascore.Question{ItemID: pk.ItemID, Question: pk.Question,
		Asks:   []rcascore.QuestionAsk{{ID: "ask-1", Text: pk.Facts[0].Ask, Kind: "count"}},
		Inputs: []rcascore.QuestionInput{{Name: "capture.pcap", SHA256: pk.ArtifactSHA256, Bytes: 1}}})
	if grading {
		writeJSON(t, filepath.Join(dir, rcascore.GradingFile), rcascore.GradingInputs{Schema: rcascore.GradingSchema, ItemID: pk.ItemID, AskedUnder: asked,
			Stamp:     rcascore.Stamp{KeySet: "set-a", KeySetSHA256: "sha256:" + strings.Repeat("b", 64), KeySHA256: "sha256:" + strings.Repeat("c", 64)},
			Checks:    rcascore.FactChecks{RerunSHA256: "sha256:" + strings.Repeat("d", 64), Outcomes: map[string]benchscore.RerunOutcome{"f1": benchscore.RerunReproduced}},
			Agreement: rcascore.Agreement{State: benchscore.CauseAgreementAgreed}, Posted: []rcascore.PostedAsk{{ID: "ask-1", Fact: "f1"}}})
	}
	for n, blob := range reports {
		if err := os.WriteFile(filepath.Join(answers, strings.ReplaceAll(n, "ITEM", name)), blob, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return items, answers, name
}

func readScore(t *testing.T, dir, name string) benchscore.ItemScore {
	t.Helper()
	blob, err := os.ReadFile(filepath.Join(dir, name+rcascore.ScoreSuffix))
	if err != nil {
		t.Fatal(err)
	}
	var sc benchscore.ItemScore
	if err := json.Unmarshal(blob, &sc); err != nil {
		t.Fatal(err)
	}
	return sc
}

func TestGradeScoresAValidReport(t *testing.T) {
	items, reports, name := gradeFolders(t, true, map[string][]byte{"ITEM.rca.json": gradeReport(t, benchscore.MechResourceExhaustion)})
	out := filepath.Join(t.TempDir(), "scores")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"grade", "-items", items, "-reports", reports, "-out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("grade exited %d: %s", code, stderr.String())
	}
	sc := readScore(t, out, name)
	if sc.Outcome != benchscore.OutcomeGraded || !sc.Correct || sc.Ruler.KeySet != "set-a" || sc.Ruler.Rules != benchscore.ScoringRules {
		t.Errorf("score %+v", sc)
	}
	if !strings.HasPrefix(stdout.String(), "scored=1 contract_no_answers=- citations_") || !strings.HasSuffix(stdout.String(), " failed_unanswered=0\n") {
		t.Errorf("printed %q", stdout.String())
	}
}

func TestAMalformedReportScoresNothingAndIsListedInvalid(t *testing.T) {
	items, reports, name := gradeFolders(t, true, map[string][]byte{"ITEM.rca.json": []byte(`{"producer": "not an object"}`)})
	out := filepath.Join(t.TempDir(), "scores")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"grade", "-items", items, "-reports", reports, "-out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("grade exited %d: %s", code, stderr.String())
	}
	sc := readScore(t, out, name)
	if sc.Outcome != benchscore.OutcomeFailed || sc.Correct || sc.NoAnswer != benchscore.NoAnswerContractRefused {
		t.Errorf("a malformed report's score: %+v", sc)
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "invalid "+name+".rca.json the contract document does not validate: ") ||
		!strings.HasPrefix(lines[1], "scored=1 contract_no_answers=contract_refused:1 ") {
		t.Errorf("printed %q", stdout.String())
	}

	items, reports, name = gradeFolders(t, true, nil)
	out = filepath.Join(t.TempDir(), "scores")
	stdout.Reset()
	if code := run([]string{"grade", "-items", items, "-reports", reports, "-out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("grade exited %d: %s", code, stderr.String())
	}
	if sc := readScore(t, out, name); sc.Outcome != benchscore.OutcomeFailed || !strings.HasSuffix(stdout.String(), " failed_unanswered=1\n") {
		t.Errorf("an unanswered item: %+v, printed %q", sc, stdout.String())
	}
}

func gradeOne(t *testing.T, pk rcascore.PublicKey, asked string, report []byte) (benchscore.ItemScore, string, int) {
	t.Helper()
	items, reports, name := gradeFoldersOf(t, pk, asked, true, map[string][]byte{"ITEM.rca.json": report})
	out := filepath.Join(t.TempDir(), "scores")
	var stdout, stderr bytes.Buffer
	code := run([]string{"grade", "-items", items, "-reports", reports, "-out", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("grade exited %d: %s", code, stderr.String())
	}
	return readScore(t, out, name), stdout.String(), code
}

func keyOf(k benchscore.Key) rcascore.PublicKey {
	pk := gradeKey()
	k.ItemID = ""
	pk.Key = k
	pk.ItemID = benchscore.ComputeItemID(pk.ArtifactSHA256, k)
	return pk
}

func asDocument(t *testing.T, report []byte, edit func(map[string]any)) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(report, &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc)
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestAnAnswerIsReadAtTheVersionTheItemAskedItUnder(t *testing.T) {
	k := gradeKey().Key
	k.Mechanism = benchscore.MechExpensiveWorkOnCriticalPath
	pk := keyOf(k)
	const unclassified = benchscore.Mechanism("unclassified")
	carried, _, _ := gradeOne(t, pk, rcacontract.SpecVersion, gradeReport(t, unclassified))
	older, _, _ := gradeOne(t, pk, "0.5.0", gradeReport(t, unclassified))
	if carried.Mechanism != benchscore.RelationWrong || older.Mechanism != benchscore.RelationNotApplicable {
		t.Errorf("asked under %s reads %s, asked under 0.5.0 reads %s", rcacontract.SpecVersion, carried.Mechanism, older.Mechanism)
	}
}

func TestAMalformedPlaceIsNamedInvalid(t *testing.T) {
	report := asDocument(t, gradeReport(t, benchscore.MechResourceExhaustion), func(doc map[string]any) {
		locus := doc["conclusion"].(map[string]any)["locus"].([]any)
		locus[2].(map[string]any)["value"] = strings.Repeat("v", 300)
	})
	sc, printed, _ := gradeOne(t, gradeKey(), rcacontract.SpecVersion, report)
	if sc.Outcome != benchscore.OutcomeMalformed || sc.Correct {
		t.Errorf("a place over its bound: %+v", sc)
	}
	lines := strings.Split(strings.TrimSpace(printed), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "invalid "+benchscore.KeyStem(gradeKey().ItemID)+".rca.json "+sc.Reason) ||
		!strings.HasPrefix(lines[1], "scored=1 contract_no_answers=- ") {
		t.Errorf("printed %q", printed)
	}
}

func TestValidateRefusesWhatGradeRefuses(t *testing.T) {
	report := asDocument(t, gradeReport(t, benchscore.MechResourceExhaustion), func(doc map[string]any) { doc["candidates"] = nil })
	_, graded, _ := gradeOne(t, gradeKey(), rcacontract.SpecVersion, report)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "item-1.rca.json"), report, 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "-reports", dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("validate exited %d: %q", code, stdout.String())
	}
	why := strings.SplitN(strings.SplitN(stdout.String(), "\n", 2)[0], " ", 3)[2]
	if !strings.Contains(graded, why) || !strings.Contains(why, "$.candidates: a JSON null") {
		t.Errorf("validate says %q; grade says %q", why, graded)
	}
}

func TestAMissingConfigVerdictLeavesThatItemUnrunnable(t *testing.T) {
	k := gradeKey().Key
	k.Mechanism = benchscore.MechConfigurationError
	k.ConfigPlace = &benchscore.ConfigPlace{Setting: "net.alpha_timeout"}
	pk := keyOf(k)
	report := asDocument(t, gradeReport(t, benchscore.MechConfigurationError), func(doc map[string]any) {
		conclusion := doc["conclusion"].(map[string]any)
		conclusion["locus"] = append(conclusion["locus"].([]any), map[string]any{"level": "setting", "value": "net.beta_retries", "provenance": "stated"})
	})
	sc, printed, _ := gradeOne(t, pk, rcacontract.SpecVersion, report)
	if sc.Outcome != benchscore.OutcomeUnrunnable || sc.Correct || !strings.Contains(sc.Reason, "equivalence verdict") {
		t.Errorf("an unanswered setting: %+v", sc)
	}
	if !strings.Contains(printed, " config_verdicts_missing=1") {
		t.Errorf("printed %q", printed)
	}
	if err := sc.Check(benchscore.ItemKindRootCause); err != nil {
		t.Errorf("an unrunnable score does not read as a score: %v", err)
	}
}

func TestAnItemWithoutGradingInputsIsRefused(t *testing.T) {
	for name, c := range map[string]struct {
		grading bool
		reports map[string][]byte
		want    string
	}{
		"no grading inputs":    {false, map[string][]byte{"ITEM.rca.json": gradeReport(t, benchscore.MechResourceExhaustion)}, "grading.json"},
		"a report for no item": {true, map[string][]byte{"sha256-elsewhere.rca.json": gradeReport(t, benchscore.MechResourceExhaustion)}, "answers no item"},
	} {
		items, reports, _ := gradeFolders(t, c.grading, c.reports)
		out := filepath.Join(t.TempDir(), "scores")
		var stdout, stderr bytes.Buffer
		code := run([]string{"grade", "-items", items, "-reports", reports, "-out", out}, &stdout, &stderr)
		if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), c.want) {
			t.Errorf("%s: exited %d, printed %q, stderr %q", name, code, stdout.String(), stderr.String())
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("%s: a refused grading wrote %s", name, out)
		}
	}
}
