// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

const SchemaVersion = "devicerca-bench/key/v14"

func ReadableSchemaVersions() []string { return slices.Clone(readableSchemaVersions) }

func LaterSchemaVersion(v string) bool {
	n, ok := schemaVersionNumber(v)
	cur, _ := schemaVersionNumber(SchemaVersion)
	return ok && n > cur
}

func schemaVersionNumber(v string) (int, bool) { return versionNumber(SchemaPrefix, v) }

const (
	SchemaPrefix       = "devicerca-bench/key/v"
	PublicSchemaPrefix = "devicerca-bench/key/v"
)

func PublicSchema(version string) (string, error) {
	n, ok := schemaVersionNumber(version)
	if !ok || !slices.Contains(readableSchemaVersions, version) {
		return "", fmt.Errorf("contract version %q has no public name", clip(version, 64))
	}
	return PublicSchemaPrefix + strconv.Itoa(n), nil
}

const (
	PublicRulesPrefix           = "devicerca-rules/v"
	PublicPerturbationLogSchema = "devicerca-bench/perturbation-log/2"
)

func PublicRules(rules string) string {
	if v, ok := strings.CutPrefix(rules, RulesPrefix); ok {
		return PublicRulesPrefix + v
	}
	return rules
}

var readableSchemaVersions = []string{"devicerca-bench/key/v3", "devicerca-bench/key/v4", "devicerca-bench/key/v5", "devicerca-bench/key/v6", "devicerca-bench/key/v7", "devicerca-bench/key/v8", "devicerca-bench/key/v9", "devicerca-bench/key/v10", "devicerca-bench/key/v11", "devicerca-bench/key/v12", "devicerca-bench/key/v13", "devicerca-bench/key/v14"}

const (
	MaxSubmissionBytes = 1 << 20

	MaxItemIDBytes          = 128
	MaxVerdictBytes         = 4096
	MaxLocusCoordinateBytes = 256
	MaxCitations            = 64
	MaxCitationRefBytes     = 256
	MaxCitationClaimBytes   = 1024
)

var ErrSubmissionTooLarge = errors.New("submission exceeds the maximum encoded size")

type Confidence string

const (
	ConfidenceUnstated Confidence = ""
	ConfidenceLow      Confidence = "low"
	ConfidenceMedium   Confidence = "medium"
	ConfidenceHigh     Confidence = "high"
)

type Citation struct {
	Member string `json:"member,omitempty"`

	Kind CitationKind `json:"kind"`

	Ref string `json:"ref"`

	Claim string `json:"claim"`
}

type Answer struct {
	Verdict   string    `json:"verdict"`
	Mechanism Mechanism `json:"mechanism"`

	Locus []string `json:"locus,omitempty"`

	Evidence   []Citation `json:"evidence,omitempty"`
	Confidence Confidence `json:"confidence"`

	Facts []StatedFact `json:"facts,omitempty"`

	Further []AnswerFinding `json:"further,omitempty"`

	Structured *Structured `json:"structured,omitempty"`

	config   configStated
	verdicts *ConfigVerdicts

	path []string

	conclusionText []string

	kindsCarried func(Mechanism) bool

	cleared bool
}

type AnswerFinding struct {
	Mechanism Mechanism `json:"mechanism"`
	Locus     []string  `json:"locus"`
}

type Submission struct {
	SchemaVersion string `json:"schema_version"`

	ItemID string `json:"item_id"`
	Answer Answer `json:"answer"`

	TokensIn   int64 `json:"tokens_in"`
	TokensOut  int64 `json:"tokens_out"`
	WallTimeMS int64 `json:"wall_time_ms"`
	Rounds     int   `json:"rounds"`
}

type Relation string

const (
	RelationUnknown   Relation = ""
	RelationExact     Relation = "exact"
	RelationAdjacent  Relation = "adjacent"
	RelationContainer Relation = "container"
	RelationWrong     Relation = "wrong"
	RelationAbstained Relation = "abstained"

	RelationNotApplicable Relation = "not_applicable"
)

type ItemOutcome string

const (
	OutcomeUnknown    ItemOutcome = ""
	OutcomeGraded     ItemOutcome = "graded"
	OutcomeFailed     ItemOutcome = "failed"
	OutcomeNoKey      ItemOutcome = "no_key"
	OutcomeUnrunnable ItemOutcome = "unrunnable"

	OutcomeMalformed ItemOutcome = "malformed"

	OutcomeKeyDefect ItemOutcome = "key_defect"
)

func AllItemOutcomes() []ItemOutcome {
	return []ItemOutcome{OutcomeUnknown, OutcomeGraded, OutcomeFailed, OutcomeNoKey, OutcomeUnrunnable, OutcomeMalformed, OutcomeKeyDefect}
}

func AllRelations() []Relation {
	return []Relation{RelationUnknown, RelationExact, RelationAdjacent, RelationContainer, RelationWrong, RelationAbstained, RelationNotApplicable}
}

func ValidRelation(r Relation) bool { return slices.Contains(AllRelations(), r) }

func ValidItemOutcome(o ItemOutcome) bool { return slices.Contains(AllItemOutcomes(), o) }

func AllConfidences() []Confidence {
	return []Confidence{ConfidenceUnstated, ConfidenceLow, ConfidenceMedium, ConfidenceHigh}
}

func AllCitationKinds() []CitationKind {
	return []CitationKind{CitationLineSpan, CitationRecordIdentity}
}

func AllPlausibilities() []Plausibility {
	return []Plausibility{PlausibilityUnknown, PlausibilityExpected, PlausibilityUnexpected}
}

func ValidConfidence(c Confidence) bool { return slices.Contains(AllConfidences(), c) }

func ValidCitationKind(k CitationKind) bool { return slices.Contains(AllCitationKinds(), k) }

func CountsTowardCorrectness(o ItemOutcome) bool {
	switch o {
	case OutcomeGraded:
		return true
	case OutcomeUnknown, OutcomeFailed, OutcomeNoKey, OutcomeUnrunnable, OutcomeMalformed:
		return false
	default:
		return false
	}
}

func DecodeSubmission(r io.Reader) (Submission, error) {
	var s Submission
	switch err := decodeBounded(r, MaxSubmissionBytes, &s); {
	case errors.Is(err, ErrOverLimit):
		return s, ErrSubmissionTooLarge
	case err != nil:
		return s, fmt.Errorf("decoding submission: %w", err)
	}
	return s, nil
}

func ValidateSubmission(s Submission, shape Shape) error {
	return validateSubmissionUnder(SchemaVersion, s, shape)
}

func validateSubmissionUnder(version string, s Submission, shape Shape) error {
	if !slices.Contains(ReadableSchemaVersions(), version) {
		return fmt.Errorf("contract %q is not one this grader reads (%v)", clip(version, 64), ReadableSchemaVersions())
	}
	if s.SchemaVersion != version {
		return fmt.Errorf("schema_version %q, this grader implements %q", clip(s.SchemaVersion, 64), version)
	}
	if s.Answer.Structured != nil {
		at, _ := schemaVersionNumber(version)
		from, _ := schemaVersionNumber(StructuredFrom)
		if at < from {
			return errStructuredBefore
		}
	}
	if err := validateItemID(s.ItemID); err != nil {
		return err
	}
	if s.TokensIn < 0 || s.TokensOut < 0 || s.WallTimeMS < 0 || s.Rounds < 0 {
		return errors.New("self-reported cost must not be negative")
	}
	return ValidateAnswer(s.Answer, shape)
}

func ValidateAnswer(a Answer, shape Shape) error {
	if err := shape.Validate(); err != nil {
		return err
	}
	if !ValidMechanism(a.Mechanism) {
		return fmt.Errorf("mechanism %q is not in the closed vocabulary", clip(string(a.Mechanism), 64))
	}
	if !ValidConfidence(a.Confidence) {
		return fmt.Errorf("confidence %q is not one of %v", clip(string(a.Confidence), 64), declared(AllConfidences()))
	}
	if blank(a.Verdict) {
		return errors.New("verdict is required")
	}
	if len(a.Verdict) > MaxVerdictBytes {
		return fmt.Errorf("verdict is %d bytes, limit %d", len(a.Verdict), MaxVerdictBytes)
	}

	if len(a.Evidence) > MaxCitations {
		return fmt.Errorf("evidence has %d citations, limit %d", len(a.Evidence), MaxCitations)
	}
	for i, c := range a.Evidence {
		if err := shape.validateCitation(i, c); err != nil {
			return err
		}
	}

	if err := shape.validateLocus("locus", a.Locus); err != nil {
		return err
	}
	if err := validateStatedFacts(a.Facts); err != nil {
		return err
	}
	if len(a.Further) > MaxFurther {
		return fmt.Errorf("answer names %d further findings, limit %d", len(a.Further), MaxFurther)
	}

	seen := map[string]bool{}
	if IsFault(a.Mechanism) {
		seen[findingID(a.Mechanism, a.Locus)] = true
	}
	for i, f := range a.Further {
		if err := shape.validateFinding(fmt.Sprintf("further[%d]", i), f.Mechanism, f.Locus, seen); err != nil {
			return err
		}
	}
	if err := ValidateStructured(a.Structured); err != nil {
		return err
	}

	return nil
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func validateItemID(id string) error {
	if blank(id) {
		return errors.New("item_id is required")
	}
	if len(id) > MaxItemIDBytes {
		return fmt.Errorf("item_id is %d bytes, limit %d", len(id), MaxItemIDBytes)
	}
	return nil
}

func declared[T ~string](roster []T) []T {
	var zero T
	return slices.DeleteFunc(slices.Clone(roster), func(v T) bool { return v == zero })
}

func oneOf[T ~string](field string, v T, roster []T, whyRequired string) error {
	var zero T
	if v == zero {
		if whyRequired != "" {
			return errors.New(whyRequired)
		}
		return fmt.Errorf("%s is required", field)
	}
	if !slices.Contains(roster, v) {
		return fmt.Errorf("%s %q is not one of %v", field, clip(string(v), 64), declared(roster))
	}
	return nil
}

func decodeBounded(r io.Reader, limit int64, v any) error {
	raw, err := ReadLimited(r, "input", limit)
	if err != nil {
		return err
	}
	return DecodeStrict(bytes.NewReader(raw), v)
}

func DecodeLimited(r io.Reader, limit int64, what string, v any) error {
	switch err := decodeBounded(r, limit, v); {
	case errors.Is(err, ErrOverLimit):
		return fmt.Errorf("%s exceeds %d bytes", what, limit)
	case err != nil:
		return fmt.Errorf("decoding %s: %w", what, err)
	}
	return nil
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }
