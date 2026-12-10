// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
)

type Conclusion string

const (
	ConclusionUnknown Conclusion = ""

	ConclusionCause Conclusion = "cause"

	ConclusionUndetermined Conclusion = "undetermined"

	ConclusionNoFault Conclusion = "no_fault"

	ConclusionOpenChoice Conclusion = "open_choice"

	ConclusionNone Conclusion = "none"
)

func AllConclusions() []Conclusion {
	return []Conclusion{ConclusionUnknown, ConclusionCause, ConclusionUndetermined, ConclusionNoFault, ConclusionOpenChoice, ConclusionNone}
}

type CauseRole string

const (
	CauseRoleUnknown CauseRole = ""

	CauseRoleFirst CauseRole = "first"

	CauseRoleAlternative CauseRole = "alternative"

	CauseRolePart CauseRole = "part"
)

func AllCauseRoles() []CauseRole {
	return []CauseRole{CauseRoleUnknown, CauseRoleFirst, CauseRoleAlternative, CauseRolePart}
}

type MechanismFit string

const (
	MechanismFitUnknown MechanismFit = ""

	MechanismFitFits MechanismFit = "fits"

	MechanismFitClosest MechanismFit = "closest"

	MechanismFitNone MechanismFit = "none"
)

func AllMechanismFits() []MechanismFit {
	return []MechanismFit{MechanismFitUnknown, MechanismFitFits, MechanismFitClosest, MechanismFitNone}
}

type PlaceLevel struct {
	Level string `json:"level"`
	Value string `json:"value"`
	Quote string `json:"quote"`

	Alias string `json:"alias,omitempty"`
}

type CauseReading string

const (
	CauseReadingUnknown CauseReading = ""

	CauseReadingFirm CauseReading = "firm"

	CauseReadingHedged CauseReading = "hedged"

	CauseReadingWhichEvent CauseReading = "which_event"
)

func AllCauseReadings() []CauseReading {
	return []CauseReading{CauseReadingUnknown, CauseReadingFirm, CauseReadingHedged, CauseReadingWhichEvent}
}

func (r CauseReading) commits() bool {
	switch r {
	case CauseReadingUnknown, CauseReadingFirm, CauseReadingHedged:
		return true
	case CauseReadingWhichEvent:
		return false
	default:
		return false
	}
}

type StatedCause struct {
	Role      CauseRole `json:"role"`
	Mechanism Mechanism `json:"mechanism"`

	MechanismQuote string       `json:"mechanism_quote"`
	Fit            MechanismFit `json:"fit"`
	Place          []PlaceLevel `json:"place,omitempty"`

	ReportPlace []PlaceLevel `json:"report_place,omitempty"`

	Confidence Confidence `json:"confidence,omitempty"`

	Uncited bool `json:"uncited,omitempty"`

	Reading CauseReading `json:"reading,omitempty"`
	Absent  bool         `json:"absent,omitempty"`
}

type HeadlineConflict struct {
	HeadlineQuote string       `json:"headline_quote"`
	BodyQuote     string       `json:"body_quote"`
	BodyMechanism Mechanism    `json:"body_mechanism"`
	BodyPlace     []PlaceLevel `json:"body_place,omitempty"`

	BodyAbsent bool `json:"body_absent,omitempty"`
}

type ReportCommitment struct {
	Conclusion Conclusion `json:"conclusion"`

	ConclusionQuote string            `json:"conclusion_quote,omitempty"`
	Causes          []StatedCause     `json:"causes,omitempty"`
	Conflict        *HeadlineConflict `json:"conflict,omitempty"`

	Rivals []StatedCause `json:"rivals,omitempty"`

	CauseRivals []StatedCause `json:"cause_rivals,omitempty"`
}

const MaxCauses = MaxFurther + 1

func (c ReportCommitment) First() (StatedCause, bool) {
	i := slices.IndexFunc(c.Causes, func(s StatedCause) bool { return s.Role == CauseRoleFirst })
	if i < 0 {
		return StatedCause{}, false
	}
	return c.Causes[i], true
}

type CommittedHead struct {
	Mechanism  Mechanism
	Locus      []string
	Further    []AnswerFinding
	Confidence Confidence

	Stance Commitment

	config configStated
	path   []string
}

func (h CommittedHead) Ambiguous() bool { return h.Stance == CommitmentOpenChoice }

func (c ReportCommitment) Head(sh Shape) (CommittedHead, error) {
	return c.head(func(s StatedCause) []string { return PositionalLocus(sh, s.Place) }, true)
}

func (c ReportCommitment) head(locate func(StatedCause) []string, dedupe bool) (CommittedHead, error) {

	if first, ok := c.First(); ok && c.Conclusion != ConclusionNoFault {
		h := CommittedHead{Mechanism: first.Mechanism, Locus: locate(first), Confidence: first.Confidence, Stance: CommitmentCommitted,
			config: configOf(first.Place, first.ReportPlace), path: pathOf(first.Place, first.ReportPlace)}

		seen := map[string]bool{findingID(h.Mechanism, h.Locus): true}
		for _, p := range c.Causes {
			if p.Role != CauseRolePart {
				continue
			}
			locus := locate(p)
			id := findingID(p.Mechanism, locus)
			if !IsFault(p.Mechanism) || len(locus) == 0 || dedupe && seen[id] {
				continue
			}
			seen[id] = true
			h.Further = append(h.Further, AnswerFinding{Mechanism: p.Mechanism, Locus: locus})
		}
		return h, nil
	}
	switch c.Conclusion {
	case ConclusionNoFault:
		return CommittedHead{Mechanism: MechNoFault, Stance: CommitmentCommitted}, nil
	case ConclusionUndetermined:
		return CommittedHead{Mechanism: MechUndetermined, Stance: CommitmentAbstained}, nil
	case ConclusionCause, ConclusionNone:
		return CommittedHead{Mechanism: MechUndetermined, Stance: CommitmentNone}, nil
	case ConclusionOpenChoice:
		h := CommittedHead{Mechanism: MechUndetermined, Stance: CommitmentOpenChoice}
		for i, a := range c.Causes {
			locus := locate(a)
			if i == 0 {
				h.Locus = locus
			}
			h.Locus = h.Locus[:commonPrefix(h.Locus, locus)]
		}
		if len(h.Locus) == 0 {
			h.Locus = nil
		}
		return h, nil
	default:
		return CommittedHead{}, fmt.Errorf("commitment conclusion %q is none the reading names", clip(string(c.Conclusion), 64))
	}
}

func (e Reading) WithHead(sh Shape) (Reading, error) {
	h, err := e.Commitment.Head(sh)
	if err != nil {
		return e, err
	}
	e.Answer.Mechanism, e.Answer.Locus, e.Answer.Further, e.Answer.Confidence, e.Ambiguous = h.Mechanism, h.Locus, h.Further, h.Confidence, h.Ambiguous()
	return e, nil
}

func PositionalLocus(sh Shape, place []PlaceLevel) []string {
	names, _, err := sh.coordinates(placeValues(sh, place))
	if err != nil {
		return nil
	}
	byLevel := map[string]string{}
	for _, p := range place {
		byLevel[p.Level] = p.Value
	}
	var out []string
	for _, n := range names {
		v, ok := byLevel[n]
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}

func AtSurfaceLevels(sh Shape, place []PlaceLevel) (out []PlaceLevel, dropped []string) {
	out, _, dropped = surfaceReading(sh, place)
	return out, dropped
}

func surfaceReading(sh Shape, place []PlaceLevel) (out []PlaceLevel, from, dropped []string) {
	if place == nil {
		return nil, nil, nil
	}
	coords := placeValues(sh, place)
	names, _, err := sh.coordinates(coords)
	if err != nil {
		return place, nil, nil
	}
	surface := sh.Surface
	if sh.IsBundle() && len(coords) > 0 {
		if surface, err = sh.memberSurface(coords[0]); err != nil {
			return place, nil, nil
		}
	}
	reads := sh.spec(surface).ReportLevels
	byLevel := map[string]PlaceLevel{}
	for _, p := range place {
		byLevel[p.Level] = p
	}
	taken := map[string]bool{}
	out = []PlaceLevel{}
	for _, n := range names {
		levels := reads[n]
		if levels == nil {
			levels = []string{n}
		}
		i := slices.IndexFunc(levels, func(l string) bool {
			_, stated := byLevel[l]
			return stated && !taken[l]
		})
		if i < 0 {
			continue
		}
		taken[levels[i]] = true
		p := byLevel[levels[i]]
		p.Level = n
		out = append(out, p)
		from = append(from, levels[i])
	}
	for _, p := range place {
		if !taken[p.Level] && !slices.Contains(dropped, p.Level) {
			dropped = append(dropped, p.Level)
		}
	}
	return out, from, dropped
}

func placeValues(sh Shape, place []PlaceLevel) []string {
	if !sh.IsBundle() {
		return nil
	}
	for _, p := range place {
		if p.Level == MemberLevel {
			return []string{p.Value}
		}
	}
	return nil
}

const MemberLevel = "member"
