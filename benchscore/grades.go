// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

type GradeSet struct {
	CatalogVersion string       `json:"catalog_version"`
	Report         string       `json:"report"`
	Surface        Surface      `json:"surface"`
	Grader         string       `json:"grader"`
	Grades         []ClaimGrade `json:"grades"`
}

const (
	MaxGradesPerReport = 2000
	MaxGradeSetBytes   = MaxGradesPerReport * (MaxClaimIDBytes*2 + MaxClaimCommandBytes + MaxClaimNoteBytes + 512)
	MaxGraderBytes     = 64
	MaxReportRefBytes  = 256
)

func DecodeGradeSet(r io.Reader) (GradeSet, error) {
	var env struct {
		GradeSet
		Grades json.RawMessage `json:"grades"`
	}
	if err := DecodeLimited(r, MaxGradeSetBytes, "grade set", &env); err != nil {
		return GradeSet{}, err
	}
	s := env.GradeSet
	if len(env.Grades) == 0 || string(env.Grades) == "null" {
		return s, nil
	}
	dec := json.NewDecoder(bytes.NewReader(env.Grades))
	dec.DisallowUnknownFields()
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') {
		return GradeSet{}, errors.New("decoding grade set: grades is not an array")
	}
	for dec.More() {
		if len(s.Grades) == MaxGradesPerReport {
			return GradeSet{}, fmt.Errorf("grade set has more than %d grades", MaxGradesPerReport)
		}
		var g ClaimGrade
		if err := dec.Decode(&g); err != nil {
			return GradeSet{}, fmt.Errorf("decoding grade set: grades[%d]: %w", len(s.Grades), err)
		}
		s.Grades = append(s.Grades, g)
	}
	return s, nil
}

func ValidateGradeSet(s GradeSet) error {
	if s.CatalogVersion != ClaimCatalogVersion {
		return fmt.Errorf("catalog_version %q, this grader implements %q", clip(s.CatalogVersion, 64), ClaimCatalogVersion)
	}
	if err := requiredRef("report", s.Report, MaxReportRefBytes); err != nil {
		return err
	}
	if err := requiredRef("grader", s.Grader, MaxGraderBytes); err != nil {
		return err
	}
	switch {
	case !ValidSurface(s.Surface):
		return fmt.Errorf("unknown surface %q", clip(string(s.Surface), 64))
	case len(s.Grades) > MaxGradesPerReport:
		return fmt.Errorf("%d grades, limit %d", len(s.Grades), MaxGradesPerReport)
	}
	byID := map[string]ClaimGrade{}
	for i, g := range s.Grades {
		if err := ValidateClaimGrade(g); err != nil {
			return fmt.Errorf("grades[%d] (%s): %w", i, clip(g.ClaimID, 64), err)
		}
		if _, dup := byID[g.ClaimID]; dup {
			return fmt.Errorf("grades[%d]: claim %q is graded twice", i, clip(g.ClaimID, 64))
		}
		byID[g.ClaimID] = g
	}
	for i, g := range s.Grades {
		root := g
		for steps := 0; root.InheritsFrom != ""; steps++ {
			next, ok := byID[root.InheritsFrom]
			switch {
			case !ok:
				return fmt.Errorf("grades[%d] inherits from %q, which this set does not grade", i, clip(root.InheritsFrom, 64))
			case steps == len(s.Grades):
				return fmt.Errorf("grades[%d]: its inherited error runs in a cycle", i)
			}
			root = next
		}
		if root.Class != g.Class {
			return fmt.Errorf("grades[%d] inherits %s from %q, whose error is %q", i, g.Class, clip(root.ClaimID, 64), root.Class)
		}
	}
	return nil
}

func ValidateComparedGrades(a, b GradeSet) error {
	switch {
	case a.Report != b.Report || a.Surface != b.Surface:
		return fmt.Errorf("the sets grade different reports (%q, %q)", clip(a.Report, 64), clip(b.Report, 64))
	case a.Grader == b.Grader:
		return fmt.Errorf("both sets are from grader %q", clip(a.Grader, 64))
	}
	return nil
}

type ListingAgreement struct {
	Listed         int
	UngradedByBoth int
	NotListed      []string
}

func CheckGradesAgainstListing(ids []string, a, b GradeSet) (ListingAgreement, error) {
	out := ListingAgreement{Listed: len(ids)}
	listed := map[string]bool{}
	for _, id := range ids {
		listed[id] = true
	}
	graded := map[string]bool{}
	for _, s := range []GradeSet{a, b} {
		for _, g := range s.Grades {
			graded[g.ClaimID] = true
			if !listed[g.ClaimID] && !slices.Contains(out.NotListed, g.ClaimID) {
				out.NotListed = append(out.NotListed, g.ClaimID)
			}
		}
	}
	for _, id := range ids {
		if !graded[id] {
			out.UngradedByBoth++
		}
	}
	if len(out.NotListed) > 0 {
		return out, fmt.Errorf("the sets grade %d claim(s) the listing does not hold, first %q", len(out.NotListed), clip(out.NotListed[0], 64))
	}
	return out, nil
}

func (l ListingAgreement) Line() string {
	return fmt.Sprintf("listed=%d ungraded_by_both=%d", l.Listed, l.UngradedByBoth)
}

func requiredRef(field, v string, limit int) error {
	if blank(v) || len(v) > limit {
		return fmt.Errorf("%s is required and at most %d bytes", field, limit)
	}
	return nil
}

const AgreementBand = 0.8

type Agreement struct {
	Compared      int `json:"compared"`
	VerdictAgree  int `json:"verdict_agree"`
	ClassCompared int `json:"class_compared"`
	ClassAgree    int `json:"class_agree"`
	OnlyFirst     int `json:"only_first"`
	OnlySecond    int `json:"only_second"`

	BothNoAssertion int `json:"both_no_assertion"`

	OneSidedNoAssertion int `json:"one_sided_no_assertion"`
}

func (a *Agreement) add(b Agreement) {
	a.Compared += b.Compared
	a.VerdictAgree += b.VerdictAgree
	a.ClassCompared += b.ClassCompared
	a.ClassAgree += b.ClassAgree
	a.OnlyFirst += b.OnlyFirst
	a.OnlySecond += b.OnlySecond
	a.BothNoAssertion += b.BothNoAssertion
	a.OneSidedNoAssertion += b.OneSidedNoAssertion
}

func CompareGrades(first, second GradeSet) Agreement {
	var a Agreement
	other := gradesByClaim(second)
	for _, g := range first.Grades {
		h, ok := other[g.ClaimID]
		switch {
		case !ok && g.Verdict == ClaimVerdictNoAssertion:
			a.OneSidedNoAssertion++
			continue
		case !ok:
			a.OnlyFirst++
			continue
		}
		delete(other, g.ClaimID)
		if g.Verdict == ClaimVerdictNoAssertion && h.Verdict == ClaimVerdictNoAssertion {
			a.BothNoAssertion++
			continue
		}
		a.Compared++
		if g.Verdict == h.Verdict {
			a.VerdictAgree++
		}
		if g.Class != ClaimErrorUnknown && h.Class != ClaimErrorUnknown {
			a.ClassCompared++
			if g.Class == h.Class {
				a.ClassAgree++
			}
		}
	}
	for _, h := range other {
		if h.Verdict == ClaimVerdictNoAssertion {
			a.OneSidedNoAssertion++
		} else {
			a.OnlySecond++
		}
	}
	return a
}

func (a Agreement) VerdictRate() (float64, bool) { return rate(a.VerdictAgree, a.Compared) }
func (a Agreement) ClassRate() (float64, bool)   { return rate(a.ClassAgree, a.ClassCompared) }
func (a Agreement) Coverage() (float64, bool) {
	return rate(a.Compared, a.Compared+a.OnlyFirst+a.OnlySecond)
}

func (a Agreement) WithinBand() bool {
	cov, _ := a.Coverage()
	v, ok := a.VerdictRate()
	if !ok || v < AgreementBand || cov < AgreementBand {
		return false
	}
	c, ok := a.ClassRate()
	return !ok || c >= AgreementBand
}

func rate(n, of int) (float64, bool) {
	if of == 0 {
		return 0, false
	}
	return float64(n) / float64(of), true
}
