// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcascore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/citeclass"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

const (
	QuestionFile = "question.json"
	KeyFile      = "key.json"

	ManifestFile = "MANIFEST.json"

	ReportSuffix = ".rca.json"

	ScoreSuffix = ".score.json"

	partialSuffix = ".partial"
)

const (
	ItemsDir       = "items"
	InputDir       = "input"
	ProvenanceFile = "provenance.json"
)

const maxQuestionBytes = 1 << 20

const maxManifestBytes = 64 << 20

type ItemFile struct {
	Name     string
	MaxBytes int64
}

var ItemFiles = []ItemFile{{KeyFile, benchscore.MaxKeyFileBytes}, {GradingFile, maxGradingBytes}, {QuestionFile, maxQuestionBytes}, {ProvenanceFile, 0}}

type ManifestEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type PublicKey struct {
	Schema string `json:"schema"`
	benchscore.Key
	Sensitivity    benchscore.Sensitivity `json:"sensitivity"`
	ArtifactSHA256 string                 `json:"artifact_sha256"`
	MemberSHA256   map[string]string      `json:"member_sha256,omitempty"`
	Generation     *benchscore.Generation `json:"generation,omitempty"`
}

type Question struct {
	ItemID   string          `json:"item_id"`
	Question string          `json:"question"`
	Asks     []QuestionAsk   `json:"asks"`
	Inputs   []QuestionInput `json:"inputs"`

	Canary string `json:"canary,omitempty"`
}

type QuestionAsk struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Kind string `json:"kind"`
}

type QuestionInput struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type FolderItem struct {
	Name     string
	Key      benchscore.Key
	Question Question
	Grading  GradingInputs
}

func ReadFolderItem(dir string) (FolderItem, error) {
	return readFolderItem(dir, nil)
}

func readFolderItem(dir string, listed map[string]string) (FolderItem, error) {
	it := FolderItem{Name: filepath.Base(dir)}
	files, err := scoredFiles(dir, listed)
	if err != nil {
		return it, err
	}
	var pk PublicKey
	if err := benchscore.DecodeLimited(bytes.NewReader(files[KeyFile]), benchscore.MaxKeyFileBytes, "key file", &pk); err != nil {
		return it, err
	}
	if err := checkPublicKey(pk); err != nil {
		return it, fmt.Errorf("%s: %w", KeyFile, err)
	}
	it.Key = pk.Key
	if benchscore.KeyStem(pk.ItemID) != it.Name {
		return it, fmt.Errorf("its directory is not named for its item %s", pk.ItemID)
	}
	it.Grading, err = DecodeGrading(bytes.NewReader(files[GradingFile]))
	if err == nil {
		err = it.Grading.Check(it.Key)
	}
	if err != nil {
		return it, fmt.Errorf("%s: %w", GradingFile, err)
	}
	if err := benchscore.DecodeLimited(bytes.NewReader(files[QuestionFile]), maxQuestionBytes, "question file", &it.Question); err != nil {
		return it, err
	}
	q := it.Question
	posted := make([]string, len(it.Grading.Posted))
	for i, p := range it.Grading.Posted {
		posted[i] = p.ID
	}
	asked := make([]string, len(q.Asks))
	for i, a := range q.Asks {
		asked[i] = a.ID
	}
	if q.ItemID != it.Key.ItemID || !slices.Equal(asked, posted) {
		return it, fmt.Errorf("%s asks item %q under ids %v, its grading inputs post %v", QuestionFile, rcacontract.Clip(q.ItemID), asked, posted)
	}
	return it, nil
}

func checkPublicKey(pk PublicKey) error {
	readable := slices.ContainsFunc(benchscore.ReadableSchemaVersions(), func(v string) bool {
		public, err := benchscore.PublicSchema(v)
		return err == nil && public == pk.Schema
	})
	switch {
	case !readable:
		return fmt.Errorf("schema %q is not a key contract version this scorer reads", rcacontract.Clip(pk.Schema))
	case benchscore.ComputeItemID(pk.ArtifactSHA256, pk.Key) != pk.ItemID:
		return fmt.Errorf("item id %q is not its key's and inputs' content", rcacontract.Clip(pk.ItemID))
	}
	return benchscore.ValidateKey(pk.Key)
}

func manifestListing(items string) (map[string]string, error) {
	f, err := benchscore.OpenRegular(filepath.Join(items, "..", ManifestFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var manifest struct {
		Files []ManifestEntry `json:"files"`
	}
	if err := json.NewDecoder(io.LimitReader(f, maxManifestBytes)).Decode(&manifest); err != nil {
		return nil, fmt.Errorf("%s: %w", ManifestFile, err)
	}
	listed := make(map[string]string, len(manifest.Files))
	for _, e := range manifest.Files {
		listed[e.Path] = e.SHA256
	}
	return listed, nil
}

func scoredFiles(dir string, listed map[string]string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, file := range ItemFiles {
		if file.MaxBytes == 0 {
			continue
		}
		b, err := readRegular(filepath.Join(dir, file.Name), file.MaxBytes)
		if err != nil && file.Name == GradingFile {
			return nil, fmt.Errorf("%s: %w; an item is not scored without its grading inputs", GradingFile, err)
		}
		if err != nil {
			return nil, err
		}
		if listed != nil {
			rel := ItemsDir + "/" + filepath.Base(dir) + "/" + file.Name
			want, ok := listed[rel]
			switch got := benchscore.BytesSHA256(b); {
			case !ok:
				return nil, fmt.Errorf("%s does not list %s", ManifestFile, rel)
			case got != want:
				return nil, fmt.Errorf("%s is not the file %s lists: its digest is %s, the manifest's %s", rel, ManifestFile, got, want)
			}
		}
		out[file.Name] = b
	}
	return out, nil
}

func readRegular(path string, limit int64) ([]byte, error) {
	f, err := benchscore.OpenRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return benchscore.ReadLimited(f, filepath.Base(path), limit)
}

type FolderScore struct {
	Name  string
	Score benchscore.ItemScore

	Invalid string

	Unanswered bool
}

type FolderGrading struct {
	Scores                []FolderScore
	Defects               map[string]string
	Citations             benchscore.CitationTally
	Ends                  map[benchscore.NoAnswerEnd]int
	ConfigVerdictsMissing int
}

func GradeFolder(items, reports string, verdicts *benchscore.ConfigVerdicts) (FolderGrading, error) {
	out := FolderGrading{Defects: map[string]string{}, Citations: benchscore.NewCitationTally(), Ends: map[benchscore.NoAnswerEnd]int{}}
	dirs, err := subdirs(items)
	if err != nil {
		return out, err
	}
	listed, err := manifestListing(items)
	if err != nil {
		return out, err
	}
	answers, other, err := ReportEntries(reports)
	if err != nil {
		return out, err
	}
	if len(other) > 0 {
		return out, fmt.Errorf("%s holds %q, which is not a <item>%s report", reports, other[0], ReportSuffix)
	}
	for name := range answers {
		if _, found := slices.BinarySearch(dirs, name); !found {
			return out, fmt.Errorf("%q answers no item in %s", name+ReportSuffix, items)
		}
	}
	rules := benchscore.ScoringRules
	for _, name := range dirs {
		it, err := readFolderItem(filepath.Join(items, name), listed)
		if err != nil {
			return out, fmt.Errorf("item %s: %w", name, err)
		}
		if err := benchscore.KeyDefect(it.Key); err != nil {
			out.Defects[it.Key.ItemID] = err.Error()
			continue
		}
		s := FolderScore{Name: name}
		var sc benchscore.ItemScore
		if path, ok := answers[name]; ok {
			var tally benchscore.CitationTally
			sc, tally, s.Invalid, err = scoreAnswer(rules, verdicts, it, path)
			var missing *benchscore.ConfigVerdictsMissing
			switch {
			case errors.As(err, &missing):
				out.ConfigVerdictsMissing++
				if sc, err = unrunnableScore(rules, it.Key.ItemID, err.Error()); err != nil {
					return out, err
				}
			case err != nil:
				return out, fmt.Errorf("%s: %w", name+ReportSuffix, err)
			default:
				out.Citations.Add(tally)
			}
		} else {
			s.Unanswered = true
			if sc, err = benchscore.UnansweredScoreUnder(rules, it.Key.ItemID, benchscore.NoAnswerNoContract, "the folder holds no report for the item"); err != nil {
				return out, err
			}
		}
		if sc, err = Settle(sc, it.Key.Kind, 1, "", it.Grading.Stamp, rules); err != nil {
			return out, fmt.Errorf("item %s: %w", name, err)
		}
		if sc.Outcome == benchscore.OutcomeFailed && !s.Unanswered {
			out.Ends[sc.NoAnswer]++
		}
		s.Score = sc
		out.Scores = append(out.Scores, s)
	}
	return out, nil
}

func unrunnableScore(rules, itemID, reason string) (benchscore.ItemScore, error) {
	sc, err := benchscore.UnansweredScoreUnder(rules, itemID, benchscore.NoAnswerNoContract, reason)
	if err != nil {
		return sc, err
	}
	sc.Outcome, sc.NoAnswer = benchscore.OutcomeUnrunnable, ""
	return sc, nil
}

func scoreAnswer(rules string, verdicts *benchscore.ConfigVerdicts, it FolderItem, path string) (benchscore.ItemScore, benchscore.CitationTally, string, error) {
	var invalid string
	document := func() (rcacontract.Document, benchscore.NoAnswerEnd, string, error) {
		doc, end, why, err := ReadAnswer(path, it.Grading.AskedUnder)
		if end == benchscore.NoAnswerContractRefused {
			invalid = why
		}
		return doc, end, why, err
	}
	facts, byPosted := it.Grading.Facts()
	inputs := make([]citeclass.Input, len(it.Question.Inputs))
	for i, in := range it.Question.Inputs {
		inputs[i] = citeclass.Input{Name: in.Name, SHA256: in.SHA256}
	}
	sc, _, tally, err := Score(rules, verdicts, ItemOf(it.Key, it.Grading), Answer{Document: document, Posted: &facts, FactOf: byPosted, AskedUnder: it.Grading.AskedUnder, Inputs: inputs}, nil)
	if err == nil && sc.Outcome == benchscore.OutcomeMalformed {
		invalid = sc.Reason
	}
	return sc, tally, invalid, err
}

func ReadAnswer(path, askedUnder string) (rcacontract.Document, benchscore.NoAnswerEnd, string, error) {
	f, err := benchscore.OpenRegular(path)
	if err != nil {
		return rcacontract.Document{}, benchscore.NoAnswerEndUnknown, "", err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, rcacontract.MaxDocumentBytes+1))
	if err != nil {
		return rcacontract.Document{}, benchscore.NoAnswerEndUnknown, "", err
	}
	return ReadDocument(raw, askedUnder)
}

func subdirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			return nil, fmt.Errorf("%s holds %q, which is not an item directory", dir, e.Name())
		}
		out = append(out, e.Name())
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s holds no item", dir)
	}
	return out, nil
}

func ReportEntries(dir string) (map[string]string, []string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	reports := map[string]string{}
	var other []string
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ReportSuffix)
		if !ok || name == "" || !e.Type().IsRegular() {
			other = append(other, e.Name())
			continue
		}
		reports[name] = filepath.Join(dir, e.Name())
	}
	return reports, other, nil
}

func EndsField(ends map[benchscore.NoAnswerEnd]int) string {
	var parts []string
	for _, e := range benchscore.AllNoAnswerEnds() {
		if n := ends[e]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s:%d", e, n))
		}
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ",")
}

func (g FolderGrading) Line() string {
	scored, unanswered := 0, 0
	for _, s := range g.Scores {
		if s.Unanswered {
			unanswered++
		} else {
			scored++
		}
	}
	line := fmt.Sprintf("scored=%d contract_no_answers=%s %s failed_unanswered=%d", scored, EndsField(g.Ends), g.Citations.Line(), unanswered)
	if len(g.Defects) > 0 {
		line += fmt.Sprintf(" key_defects=%d", len(g.Defects))
	}
	if g.ConfigVerdictsMissing > 0 {
		line += fmt.Sprintf(" config_verdicts_missing=%d", g.ConfigVerdictsMissing)
	}
	return line
}

func (g FolderGrading) Lines() []string {
	var out []string
	for _, s := range g.Scores {
		if s.Invalid != "" {
			out = append(out, InvalidLine(s.Name, s.Invalid))
		}
	}
	for _, item := range slices.Sorted(maps.Keys(g.Defects)) {
		out = append(out, "key_defect item="+ShownName(item)+" "+OneLine(g.Defects[item]))
	}
	return append(out, g.Line())
}

func InvalidLine(name, why string) string {
	return "invalid " + ShownName(name+ReportSuffix) + " " + OneLine(why)
}

func ShownName(name string) string {
	if strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsGraphic(r) || unicode.IsSpace(r) }) {
		return strconv.Quote(name)
	}
	return name
}

func OneLine(why string) string {
	lines := strings.Split(strings.TrimSpace(why), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(strings.TrimSpace(l), "rcacontract: ")
	}
	return strings.Join(lines, "; ")
}

func MarshalScore(sc benchscore.ItemScore) ([]byte, error) {
	blob, err := json.MarshalIndent(sc, "", "  ")
	return append(blob, '\n'), err
}

func (g FolderGrading) WriteScores(out string) error {
	switch entries, err := os.ReadDir(out); {
	case errors.Is(err, fs.ErrNotExist):
		if err := os.MkdirAll(out, 0o755); err != nil {
			return err
		}
	case err != nil:
		return err
	case len(entries) > 0:
		return fmt.Errorf("%s already holds %d entries; write the scores into a new or empty directory", out, len(entries))
	}
	for _, s := range g.Scores {
		blob, err := MarshalScore(s.Score)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, s.Name+ScoreSuffix+partialSuffix), blob, 0o644); err != nil {
			return err
		}
	}
	for _, s := range g.Scores {
		final := filepath.Join(out, s.Name+ScoreSuffix)
		if err := os.Rename(final+partialSuffix, final); err != nil {
			return err
		}
	}
	return nil
}
