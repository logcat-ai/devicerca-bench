// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
)

const ClaimCatalogVersion = "claims/v7"

type ClaimVerdict string

const (
	ClaimVerdictUnknown       ClaimVerdict = ""
	ClaimVerdictCorrect       ClaimVerdict = "correct"
	ClaimVerdictWrong         ClaimVerdict = "wrong"
	ClaimVerdictPartly        ClaimVerdict = "partly"
	ClaimVerdictUnsupported   ClaimVerdict = "unsupported"
	ClaimVerdictCouldNotCheck ClaimVerdict = "could_not_check"

	ClaimVerdictNoAssertion ClaimVerdict = "no_assertion"
)

func AllClaimVerdicts() []ClaimVerdict {
	return []ClaimVerdict{ClaimVerdictUnknown, ClaimVerdictCorrect, ClaimVerdictWrong, ClaimVerdictPartly, ClaimVerdictUnsupported,
		ClaimVerdictCouldNotCheck, ClaimVerdictNoAssertion}
}

func (v ClaimVerdict) needsClass() (required, allowed bool) {
	switch v {
	case ClaimVerdictWrong, ClaimVerdictPartly:
		return true, true
	case ClaimVerdictUnsupported:
		return false, true
	default:
		return false, false
	}
}

func (v ClaimVerdict) needsCommand() bool {
	switch v {
	case ClaimVerdictCouldNotCheck, ClaimVerdictNoAssertion:
		return false
	default:
		return true
	}
}

type ClaimErrorClass string

const (
	ClaimErrorUnknown                   ClaimErrorClass = ""
	ClaimErrorFabricatedContent         ClaimErrorClass = "fabricated_content"
	ClaimErrorCitationMisplaced         ClaimErrorClass = "citation_misplaced"
	ClaimErrorToolLabelTrusted          ClaimErrorClass = "tool_label_trusted"
	ClaimErrorArtefactAsSignal          ClaimErrorClass = "artefact_as_signal"
	ClaimErrorFieldMisread              ClaimErrorClass = "field_misread"
	ClaimErrorIdentityConflation        ClaimErrorClass = "identity_conflation"
	ClaimErrorPartialReadGeneralised    ClaimErrorClass = "partial_read_generalised"
	ClaimErrorAbsenceUnexamined         ClaimErrorClass = "absence_unexamined"
	ClaimErrorOneSidedComparison        ClaimErrorClass = "one_sided_comparison"
	ClaimErrorWrongCount                ClaimErrorClass = "wrong_count"
	ClaimErrorWrongTimeOrOrder          ClaimErrorClass = "wrong_time_or_order"
	ClaimErrorContradictedByHeld        ClaimErrorClass = "contradicted_by_held_evidence"
	ClaimErrorUnsupportedCausalClaim    ClaimErrorClass = "unsupported_causal_claim"
	ClaimErrorMisdirectedRecommendation ClaimErrorClass = "misdirected_recommendation"
	ClaimErrorPresentationLeak          ClaimErrorClass = "presentation_leak"
	ClaimErrorOther                     ClaimErrorClass = "other"
)

var claimErrorDefinitions = map[ClaimErrorClass]string{
	ClaimErrorFabricatedContent:         "A quote, record, identifier, event or value that does not exist in the capture.",
	ClaimErrorCitationMisplaced:         "A real record cited at the wrong line, time or section, or a citation whose description disagrees with what it points at.",
	ClaimErrorToolLabelTrusted:          "A label or value added after capture — by a decoder, dissector or the analysis product's own rendering — stated as a fact about the capture when the capture's own evidence disagrees or was not checked. A record or label the device itself wrote is not a tool's: misreading it is field_misread. Takes precedence over field_misread.",
	ClaimErrorArtefactAsSignal:          "A capture artefact — a corrupt record, a data-loss gap, noise, a duplicate, rounding — read as a real event or structure.",
	ClaimErrorFieldMisread:              "A field, value, flag, code or record the capture holds given a meaning its format does not give it: a wrong sub-field, a status read as an outcome, a flag read as a value, swapped roles, a timestamp or counter read as measuring something it does not.",
	ClaimErrorIdentityConflation:        "Distinct instances — boots, sessions, cells, devices, files, occurrences — treated as one, one split into several, or evidence moved between them.",
	ClaimErrorPartialReadGeneralised:    "The extent of what was read presented as the extent of the event or the capture: a window edge taken for an event edge, a sample stated as all.",
	ClaimErrorAbsenceUnexamined:         "Something claimed absent or unknowable when the data that would show it was not examined, or could never have been captured.",
	ClaimErrorOneSidedComparison:        "A difference or similarity between members claimed from a check run on only some of them.",
	ClaimErrorWrongCount:                "A count, aggregate, range, rank or arithmetic result that is wrong for the population the claim names, including unit confusion and a quantifier (every, all, none, the most) the capture's count contradicts. A count of part of the data stated as the whole is partial_read_generalised.",
	ClaimErrorWrongTimeOrOrder:          "A time, duration or order of events that is wrong, including clock, time-zone and cross-clock errors.",
	ClaimErrorContradictedByHeld:        "A conclusion or hypothesis stated although evidence the run itself retrieved, read correctly, or its own named refutation check rules it out. Where the held evidence was itself misread, miscounted or mistimed, the class is that earlier step.",
	ClaimErrorUnsupportedCausalClaim:    "A cause, mechanism or responsible party asserted beyond the evidence, or cause and effect inverted.",
	ClaimErrorMisdirectedRecommendation: "A recommendation whose target is wrong: a party the evidence cleared, a condition that does not hold, data already in hand, the wrong layer.",
	ClaimErrorPresentationLeak:          "Internal labels, template text or process narration appearing as report content, or values lost in rendering.",
	ClaimErrorOther:                     "None of the above fits. Requires a note saying what went wrong; a rising share of these is a reason to revise the catalogue, never to invent a label.",
}

func AllClaimErrorClasses() []ClaimErrorClass {
	return []ClaimErrorClass{ClaimErrorUnknown,
		ClaimErrorFabricatedContent, ClaimErrorCitationMisplaced, ClaimErrorToolLabelTrusted, ClaimErrorArtefactAsSignal,
		ClaimErrorFieldMisread, ClaimErrorIdentityConflation, ClaimErrorPartialReadGeneralised, ClaimErrorAbsenceUnexamined,
		ClaimErrorOneSidedComparison, ClaimErrorWrongCount, ClaimErrorWrongTimeOrOrder, ClaimErrorContradictedByHeld,
		ClaimErrorUnsupportedCausalClaim, ClaimErrorMisdirectedRecommendation, ClaimErrorPresentationLeak, ClaimErrorOther}
}

func (c ClaimErrorClass) Definition() string { return claimErrorDefinitions[c] }

type ClaimGrade struct {
	CatalogVersion string          `json:"catalog_version"`
	ClaimID        string          `json:"claim_id"`
	Verdict        ClaimVerdict    `json:"verdict"`
	Class          ClaimErrorClass `json:"class,omitempty"`

	InheritsFrom      string `json:"inherits_from,omitempty"`
	SelfContradiction bool   `json:"self_contradiction,omitempty"`

	ConfidenceMismatch bool `json:"confidence_mismatch,omitempty"`

	SupportsCause *bool `json:"supports_cause,omitempty"`

	Command string `json:"command,omitempty"`
	Note    string `json:"note,omitempty"`
}

const (
	MaxClaimIDBytes      = 128
	MaxClaimCommandBytes = 4096
	MaxClaimNoteBytes    = 2048
)

func ValidateClaimGrade(g ClaimGrade) error {
	if g.CatalogVersion != ClaimCatalogVersion {
		return fmt.Errorf("catalog_version %q, this grader implements %q", clip(g.CatalogVersion, 64), ClaimCatalogVersion)
	}
	switch {
	case blank(g.ClaimID):
		return errors.New("claim_id is required")
	case len(g.ClaimID) > MaxClaimIDBytes:
		return fmt.Errorf("claim_id is %d bytes, limit %d", len(g.ClaimID), MaxClaimIDBytes)
	case len(g.InheritsFrom) > MaxClaimIDBytes:
		return fmt.Errorf("inherits_from is %d bytes, limit %d", len(g.InheritsFrom), MaxClaimIDBytes)
	case g.InheritsFrom == g.ClaimID:
		return errors.New("a claim cannot inherit its error from itself")
	case len(g.Command) > MaxClaimCommandBytes:
		return fmt.Errorf("command is %d bytes, limit %d", len(g.Command), MaxClaimCommandBytes)
	case len(g.Note) > MaxClaimNoteBytes:
		return fmt.Errorf("note is %d bytes, limit %d", len(g.Note), MaxClaimNoteBytes)
	}
	if err := oneOf("verdict", g.Verdict, AllClaimVerdicts(), ""); err != nil {
		return err
	}
	required, allowed := g.Verdict.needsClass()
	switch {
	case g.Class == ClaimErrorUnknown && required:
		return fmt.Errorf("a %s claim names its error class", g.Verdict)
	case g.Class != ClaimErrorUnknown && !allowed:
		return fmt.Errorf("a %s claim names no error class", g.Verdict)
	case g.Class != ClaimErrorUnknown && g.Class.Definition() == "":
		return fmt.Errorf("class %q is not one of %v", clip(string(g.Class), 64), declared(AllClaimErrorClasses()))
	case g.Class == ClaimErrorOther && blank(g.Note):
		return errors.New("an \"other\" class needs a note saying what went wrong")
	case g.InheritsFrom != "" && g.Class == ClaimErrorUnknown:
		return errors.New("an inherited error carries its root's class")
	case g.Verdict.needsCommand() && blank(g.Command):
		return errors.New("command is required; a grade nobody can re-run is an opinion")
	case g.Verdict == ClaimVerdictNoAssertion && (g.SelfContradiction || g.ConfidenceMismatch):
		return errors.New("a no_assertion claim states nothing, so it can neither contradict the report nor overstate")
	case g.Verdict == ClaimVerdictNoAssertion && g.SupportsCause != nil && *g.SupportsCause:
		return errors.New("a no_assertion claim states nothing, so it supports no cause")
	}
	return nil
}
