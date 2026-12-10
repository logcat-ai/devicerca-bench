// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

const (
	RecordConfigVerdicts       = "devicerca-bench/config-verdicts/v2"
	LegacyRecordConfigVerdicts = "devicerca-bench/config-verdicts/v2"
	ConfigJudgeVersion         = "config-judge/v1"
)

type ConfigVerdict string

const (
	ConfigVerdictUnknown   ConfigVerdict = ""
	ConfigVerdictSame      ConfigVerdict = "same"
	ConfigVerdictDifferent ConfigVerdict = "different"
	ConfigVerdictUnsure    ConfigVerdict = "unsure"
)

func AllConfigVerdicts() []ConfigVerdict {
	return []ConfigVerdict{ConfigVerdictUnknown, ConfigVerdictSame, ConfigVerdictDifferent, ConfigVerdictUnsure}
}

func (v ConfigVerdict) names() bool {
	switch v {
	case ConfigVerdictSame:
		return true
	case ConfigVerdictUnknown, ConfigVerdictDifferent, ConfigVerdictUnsure:
		return false
	default:
		return false
	}
}

func settingWording(s string) string {
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
		}
		cur = cur[:0]
	}
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case r == '_' || r == '-' || r == '.' || unicode.IsSpace(r):
			flush()
			continue
		case unicode.IsUpper(r) && len(cur) > 0 &&
			(unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1]) || i+1 < len(rs) && unicode.IsLower(rs[i+1])):
			flush()
		}
		cur = append(cur, r)
	}
	flush()
	return strings.Join(words, " ")
}

func sameSettingWording(a, b string) bool {
	w := settingWording(a)
	return w != "" && w == settingWording(b)
}

type ConfigPair struct {
	KeySetting    string `json:"key_setting"`
	KeyDocument   string `json:"key_document,omitempty"`
	System        string `json:"system"`
	ReportSetting string `json:"report_setting"`
}

type ConfigQuestion struct {
	Pair            ConfigPair `json:"pair"`
	Setting         string     `json:"setting"`
	Spellings       []string   `json:"spellings,omitempty"`
	Document        string     `json:"document,omitempty"`
	ReportSetting   string     `json:"report_setting"`
	ReportDocuments []string   `json:"report_documents,omitempty"`
}

func (k Key) configPairOf(v int, reportSetting string) ConfigPair {
	return ConfigPair{KeySetting: settingWording(settingIdentity(v, k.ConfigPlace.Setting)), KeyDocument: k.ConfigPlace.Document,
		System: k.configSystem(), ReportSetting: settingWording(reportSetting)}
}

func sentenceShaped(n string) bool {
	return len(strings.Fields(n)) > MaxCoordinateWords || strings.Contains(n, ", ") || strings.Contains(n, "; ")
}

func reportSettingShaped(n string) bool {
	return n != "" && len(n) <= MaxLocusCoordinateBytes && !sentenceShaped(n)
}

func (k Key) configSystem() string {
	if k.Surface != "" {
		return string(k.Surface)
	}
	var out []string
	for _, m := range k.Members {
		if s := string(m.Surface); s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return strings.Join(out, ", ")
}

type ConfigVerdicts struct {
	sha256 string
	byPair map[ConfigPair]ConfigVerdict
}

func (v *ConfigVerdicts) SHA256() string { return v.sha256 }

func (v *ConfigVerdicts) verdict(p ConfigPair) (ConfigVerdict, bool) {
	if v == nil {
		return ConfigVerdictUnknown, false
	}
	got, ok := v.byPair[p]
	return got, ok
}

type ConfigVerdictFile struct {
	Record   string             `json:"record"`
	Judge    string             `json:"judge"`
	Verdicts []ConfigVerdictRow `json:"verdicts"`
}

type ConfigVerdictRow struct {
	Pair    ConfigPair    `json:"pair"`
	Verdict ConfigVerdict `json:"verdict"`
	Reason  string        `json:"reason"`
}

const MaxConfigVerdicts = 10000

func (f ConfigVerdictFile) Check() error {
	switch {
	case f.Record != RecordConfigVerdicts && f.Record != LegacyRecordConfigVerdicts:
		return fmt.Errorf("the verdict file's record is %q, want %q", clip(f.Record, 64), RecordConfigVerdicts)
	case f.Judge != ConfigJudgeVersion:
		return fmt.Errorf("the verdicts were made by judge %q; this grader reads %q", clip(f.Judge, 64), ConfigJudgeVersion)
	case len(f.Verdicts) > MaxConfigVerdicts:
		return fmt.Errorf("the verdict file holds %d verdicts, limit %d", len(f.Verdicts), MaxConfigVerdicts)
	}
	seen := map[ConfigPair]bool{}
	for i, r := range f.Verdicts {
		switch {
		case r.Pair.KeySetting == "" || r.Pair.System == "" || r.Pair.ReportSetting == "":
			return fmt.Errorf("verdict %d names no pair, or no system", i)
		case seen[r.Pair]:
			return fmt.Errorf("verdict %d answers a pair already answered", i)
		case r.Verdict == ConfigVerdictUnknown || !slices.Contains(AllConfigVerdicts(), r.Verdict):
			return fmt.Errorf("verdict %d is %q, none the roster names", i, clip(string(r.Verdict), 32))
		case blank(r.Reason) || len(r.Reason) > MaxNoteBytes:
			return fmt.Errorf("verdict %d states no reason, or one over %d bytes", i, MaxNoteBytes)
		}
		seen[r.Pair] = true
	}
	return nil
}

func ReadConfigVerdicts(path string) (*ConfigVerdicts, error) {
	blob, err := ReadFileLimited(path, MaxSubmissionBytes*8)
	if err != nil {
		return nil, fmt.Errorf("the verdict file: %w", err)
	}
	var f ConfigVerdictFile
	if err := DecodeStrict(bytes.NewReader(blob), &f); err != nil {
		return nil, fmt.Errorf("the verdict file: %w", err)
	}
	if err := f.Check(); err != nil {
		return nil, err
	}
	v := &ConfigVerdicts{sha256: BytesSHA256(blob), byPair: map[ConfigPair]ConfigVerdict{}}
	for _, r := range f.Verdicts {
		v.byPair[r.Pair] = r.Verdict
	}
	return v, nil
}

func WriteConfigVerdicts(path string, f ConfigVerdictFile) error {
	if err := f.Check(); err != nil {
		return err
	}
	blob, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return WritePrivateOnce(filepath.Dir(path), filepath.Base(path), append(blob, '\n'))
}

type ConfigVerdictsMissing struct{ Questions []ConfigQuestion }

func (e *ConfigVerdictsMissing) Error() string {
	return fmt.Sprintf("%d configuration setting pair(s) need an equivalence verdict the verdict file does not hold; grading them is refused", len(e.Questions))
}

func (k Key) configQuestions(v int, e Reading) []ConfigQuestion {
	cp := k.ConfigPlace
	if cp == nil {
		return nil
	}
	names := slices.Concat([]string{settingIdentity(v, cp.Setting)}, cp.Spellings)
	byPair := map[ConfigPair]*ConfigQuestion{}
	var order []ConfigPair
	add := func(place, report []PlaceLevel) {
		c := configOf(place, report)
		key := settingIdentity(v, c.setting)
		if !reportSettingShaped(key) || settingWorded(v, c.setting, names) {
			return
		}
		p := k.configPairOf(v, key)
		q, ok := byPair[p]
		if !ok {
			q = &ConfigQuestion{Pair: p, Setting: cp.Setting, Spellings: cp.Spellings, Document: cp.Document, ReportSetting: key}
			byPair[p] = q
			order = append(order, p)
		}
		if reportSettingShaped(c.document) && !slices.Contains(q.ReportDocuments, c.document) {
			q.ReportDocuments = append(q.ReportDocuments, c.document)
		}
	}
	for _, s := range e.Commitment.Causes {
		add(s.Place, s.ReportPlace)
	}
	if b := e.Commitment.Conflict; b != nil {
		add(b.BodyPlace, nil)
	}
	if s := e.Answer.Structured; s != nil {
		for _, c := range s.Candidates {
			add(c.Place, c.ReportPlace)
		}
	}
	out := make([]ConfigQuestion, 0, len(order))
	for _, p := range order {
		out = append(out, *byPair[p])
	}
	return out
}

func (e Reading) WithConfigVerdicts(v *ConfigVerdicts) Reading {
	e.configVerdicts = v
	return e
}

func (k Key) missingConfigVerdicts(v int, e Reading) error {
	if v < configPlacesFrom {
		return nil
	}
	var missing []ConfigQuestion
	for _, q := range k.configQuestions(v, e) {
		if _, ok := e.configVerdicts.verdict(q.Pair); !ok {
			missing = append(missing, q)
		}
	}
	if len(missing) > 0 {
		return &ConfigVerdictsMissing{Questions: missing}
	}
	return nil
}
