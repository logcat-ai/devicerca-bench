// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcascore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

func folderKey() benchscore.Key {
	return benchscore.Key{
		ItemID: "sha256:item", Kind: benchscore.ItemKindRootCause, Surface: benchscore.SurfacePacketCapture, Question: "question one",
		Mechanism: benchscore.MechResourceExhaustion, Repaired: benchscore.LocusRef{Coordinates: []string{"endpoint-a", "proto-x", "flow-1"}},
		Facts:   []benchscore.Fact{{ID: "f1", Kind: benchscore.FactKindCount, Ask: "how many of thing one?", Value: "3", Command: "cmd one"}},
		Verdict: "verdict one", Source: benchscore.KeySourceHandLabelled, Difficulty: benchscore.DifficultyExplicit,
	}
}

func checkedInputs() GradingInputs {
	return GradingInputs{Schema: GradingSchema, ItemID: folderKey().ItemID, AskedUnder: rcacontract.SpecVersion,
		Stamp:     Stamp{KeySet: "set-a", KeySetSHA256: "sha256:b", KeySHA256: "sha256:c"},
		Checks:    FactChecks{RerunSHA256: "sha256:d", Outcomes: map[string]benchscore.RerunOutcome{"f1": benchscore.RerunReproduced}},
		Agreement: Agreement{State: benchscore.CauseAgreementAgreed}, Posted: []PostedAsk{{ID: "ask-1", Fact: "f1"}}}
}

func TestGradingInputsAreCheckedAgainstTheKey(t *testing.T) {
	if err := checkedInputs().Check(folderKey()); err != nil {
		t.Fatalf("grading inputs that hold together: %v", err)
	}
	for name, c := range map[string]struct {
		edit func(*GradingInputs)
		want string
	}{
		"no contract version":      {func(in *GradingInputs) { in.AskedUnder = "" }, "no schema digest is pinned"},
		"a version nothing asks":   {func(in *GradingInputs) { in.AskedUnder = "9.9.9" }, "no schema digest is pinned"},
		"a shared place with none": {func(in *GradingInputs) { in.Agreement = Agreement{State: benchscore.CauseAgreementSharedPlace} }, "names no place"},
		"a fact with no check":     {func(in *GradingInputs) { in.Checks.Outcomes = map[string]benchscore.RerunOutcome{} }, "has no fact check"},
		"a check for no fact": {func(in *GradingInputs) {
			in.Checks.Outcomes = map[string]benchscore.RerunOutcome{"f1": benchscore.RerunReproduced, "f2": benchscore.RerunReproduced}
		}, "is not a fact the key states"},
	} {
		in := checkedInputs()
		c.edit(&in)
		if err := in.Check(folderKey()); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

func TestAGradingPostingNoAsksMapsNoIds(t *testing.T) {
	facts, byPosted := GradingInputs{}.Facts()
	if facts == nil || len(facts) != 0 || byPosted != nil {
		t.Errorf("no posted asks: facts %v, map %v", facts, byPosted)
	}
	facts, byPosted = checkedInputs().Facts()
	if len(facts) != 1 || byPosted["ask-1"] != "f1" {
		t.Errorf("one posted ask: facts %v, map %v", facts, byPosted)
	}
}

func TestGradingInputsRefuseTrailingData(t *testing.T) {
	if _, err := DecodeGrading(strings.NewReader(`{"schema":"x"}}`)); err == nil {
		t.Error("a file with trailing data decoded")
	}
}

func writeFolder(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestALinkedFileIsRefused(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside.json")
	if err := os.WriteFile(outside, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, KeyFile)); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFolderItem(dir); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Errorf("a linked key file: %v", err)
	}
	if _, _, _, err := ReadAnswer(filepath.Join(dir, KeyFile), ""); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Errorf("a linked answer: %v", err)
	}
}

func TestReportEntriesSortsAnswersFromTheRest(t *testing.T) {
	dir := t.TempDir()
	writeFolder(t, dir, map[string]string{"item-b.rca.json": "{}", "item-a.rca.json": "{}", "zeta.txt": "x", ReportSuffix: "x"})
	if err := os.Mkdir(filepath.Join(dir, "a-dir.rca.json"), 0o700); err != nil {
		t.Fatal(err)
	}
	reports, other, err := ReportEntries(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 2 || reports["item-a"] != filepath.Join(dir, "item-a.rca.json") {
		t.Errorf("the answers read %v", reports)
	}
	if want := []string{ReportSuffix, "a-dir.rca.json", "zeta.txt"}; strings.Join(other, "|") != strings.Join(want, "|") {
		t.Errorf("the other entries read %v, want %v", other, want)
	}
}

func TestAnotherEntryInAFolderRefusesTheGrading(t *testing.T) {
	items, answers := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(items, "item-a"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFolder(t, answers, map[string]string{"bad\nname.txt": "x"})
	if _, err := GradeFolder(items, answers, nil); err == nil || !strings.Contains(err.Error(), `"bad\nname.txt"`) {
		t.Errorf("grading beside another entry: %v", err)
	}
	writeFolder(t, items, map[string]string{"bad\nitem.txt": "x"})
	if _, err := GradeFolder(items, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), `"bad\nitem.txt"`) {
		t.Errorf("an items folder holding a file: %v", err)
	}
}

func TestAManifestHoldsTheFilesAGradeReads(t *testing.T) {
	root := t.TempDir()
	items := filepath.Join(root, "items")
	dir := filepath.Join(items, "item-a")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFolder(t, dir, map[string]string{KeyFile: `{"k":1}`, QuestionFile: `{"q":1}`, GradingFile: `{"g":1}`})
	checkManifest := func() error {
		listed, err := manifestListing(items)
		if err == nil {
			_, err = scoredFiles(dir, listed)
		}
		return err
	}
	if err := checkManifest(); err != nil {
		t.Fatalf("no manifest: %v", err)
	}
	manifest := func(files map[string]string) string {
		var rows []string
		for name, body := range files {
			rows = append(rows, fmt.Sprintf(`{"path":%q,"sha256":%q}`, "items/item-a/"+name, benchscore.BytesSHA256([]byte(body))))
		}
		return `{"record":"x","files":[` + strings.Join(rows, ",") + `]}`
	}
	all := map[string]string{KeyFile: `{"k":1}`, QuestionFile: `{"q":1}`, GradingFile: `{"g":1}`}
	writeFolder(t, root, map[string]string{ManifestFile: manifest(all)})
	if err := checkManifest(); err != nil {
		t.Errorf("a manifest listing the files as they stand: %v", err)
	}
	writeFolder(t, root, map[string]string{ManifestFile: manifest(map[string]string{KeyFile: `{"k":2}`, QuestionFile: `{"q":1}`, GradingFile: `{"g":1}`})})
	if err := checkManifest(); err == nil || !strings.Contains(err.Error(), "is not the file") {
		t.Errorf("an edited file: %v", err)
	}
	writeFolder(t, root, map[string]string{ManifestFile: manifest(map[string]string{KeyFile: `{"k":1}`})})
	if err := checkManifest(); err == nil || !strings.Contains(err.Error(), "does not list") {
		t.Errorf("a manifest not listing a file: %v", err)
	}
}

func TestAWriteThatFailsLeavesAPartialFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "scores")
	g := FolderGrading{Scores: []FolderScore{{Name: "aaa"}, {Name: "no-such-dir/bbb"}}}
	if err := g.WriteScores(out); err == nil {
		t.Fatal("a write into a directory that does not exist succeeded")
	}
	if _, err := os.Stat(filepath.Join(out, "aaa"+ScoreSuffix)); !os.IsNotExist(err) {
		t.Errorf("a finished score was left: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "aaa"+ScoreSuffix+partialSuffix)); err != nil {
		t.Errorf("no partial file marks the unfinished grading: %v", err)
	}
}

func TestTheLineCountsMissingConfigVerdicts(t *testing.T) {
	g := FolderGrading{Citations: benchscore.NewCitationTally(), Ends: map[benchscore.NoAnswerEnd]int{}}
	if strings.Contains(g.Line(), "config_verdicts_missing") {
		t.Errorf("the line names missing verdicts where none are: %s", g.Line())
	}
	g.ConfigVerdictsMissing = 2
	if !strings.HasSuffix(g.Line(), " config_verdicts_missing=2") {
		t.Errorf("the line: %s", g.Line())
	}
}

func TestEveryGradingLineIsOneLine(t *testing.T) {
	g := FolderGrading{
		Scores:    []FolderScore{{Name: "ok"}, {Name: "evil\nscored=9", Invalid: "rcacontract: first\nrcacontract: second"}},
		Defects:   map[string]string{"bad id": "one\ntwo"},
		Citations: benchscore.NewCitationTally(), Ends: map[benchscore.NoAnswerEnd]int{},
	}
	want := []string{
		"invalid " + fmt.Sprintf("%q", "evil\nscored=9"+ReportSuffix) + " first; second",
		`key_defect item="bad id" one; two`,
		g.Line(),
	}
	got := g.Lines()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("lines = %q, want %q", got, want)
	}
	if InvalidLine("item-a", "why") != "invalid item-a"+ReportSuffix+" why" {
		t.Errorf("a plain name is quoted: %s", InvalidLine("item-a", "why"))
	}
}
