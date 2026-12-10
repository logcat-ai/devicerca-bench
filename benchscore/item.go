// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type ItemKind string

const (
	ItemKindUnknown             ItemKind = ""
	ItemKindRootCause           ItemKind = "root_cause"
	ItemKindEventReconstruction ItemKind = "event_reconstruction"
	ItemKindComparison          ItemKind = "comparison"
	ItemKindFacts               ItemKind = "facts"
)

var itemKindMeaning = map[ItemKind]string{
	ItemKindRootCause: "asks why something went wrong.",
	ItemKindEventReconstruction: "asks what happened and where it started: an injected or recorded event, graded on its " +
		"origin and its facts. Its origin is a location even when nothing is at fault, so it carries one whatever the mechanism.",
	ItemKindComparison: "asks how several members differ. \"No difference in the asked respect\" is a correct answer " +
		"(mechanism no_fault), because the failure this kind exists to grade is an invented difference.",
	ItemKindFacts: "asks for facts alone (a lookup, a count, a yes or no) and asks no cause, so it is graded on its facts " +
		"and on neither mechanism nor place. Its key's mechanism is undetermined.",
}

func (k ItemKind) Meaning() string { return itemKindMeaning[k] }

func AllItemKinds() []ItemKind {
	return []ItemKind{ItemKindUnknown, ItemKindRootCause, ItemKindEventReconstruction, ItemKindComparison, ItemKindFacts}
}

func (k ItemKind) requiresBundle() bool { return k == ItemKindComparison }

func (k ItemKind) requiresFacts() bool {
	return k == ItemKindEventReconstruction || k == ItemKindComparison || k == ItemKindFacts
}

func (k ItemKind) GradesMechanism() bool { return k.Axis() == AxisCause }

type Axis string

const (
	AxisUnknown Axis = ""
	AxisCause   Axis = "cause"
	AxisOrigin  Axis = "origin"
	AxisFacts   Axis = "facts"
)

func AllAxes() []Axis { return []Axis{AxisUnknown, AxisCause, AxisOrigin, AxisFacts} }

func (k ItemKind) Axis() Axis {
	switch k {
	case ItemKindRootCause, ItemKindComparison:
		return AxisCause
	case ItemKindEventReconstruction:
		return AxisOrigin
	case ItemKindFacts:
		return AxisFacts
	default:
		return AxisUnknown
	}
}

func (k ItemKind) locates(m Mechanism) bool {
	switch k {
	case ItemKindEventReconstruction:
		return true
	case ItemKindRootCause, ItemKindComparison:
		return IsFault(m)
	default:
		return false
	}
}

type Member struct {
	Name    string  `json:"name"`
	Surface Surface `json:"surface"`
}

const (
	MaxMembers         = 16
	MaxMemberNameBytes = 64
)

type Shape struct {
	Surface Surface
	Members []Member

	Revision int
}

func (sh Shape) surfacesOf() []Surface {
	if !sh.IsBundle() {
		return []Surface{sh.Surface}
	}
	out := make([]Surface, len(sh.Members))
	for i, m := range sh.Members {
		out[i] = m.Surface
	}
	return out
}

func (sh Shape) spec(s Surface) SurfaceSpec {
	spec, _ := specAt(s, sh.Revision)
	return spec
}

func SingleSurface(s Surface) Shape { return Shape{Surface: s} }

func Bundle(members ...Member) Shape { return Shape{Members: members} }

func (sh Shape) IsBundle() bool { return len(sh.Members) > 0 }

func (sh Shape) Validate() error {
	if sh.Revision < 0 || sh.Revision > LocusRevision {
		return fmt.Errorf("locus_revision %d is not one this grader reads (0 to %d)", sh.Revision, LocusRevision)
	}
	if !sh.IsBundle() {
		if !ValidSurface(sh.Surface) {
			return fmt.Errorf("unknown surface %q", clip(string(sh.Surface), 64))
		}
		return nil
	}
	if sh.Surface != "" {
		return errors.New("a bundle names its members' surfaces, not one of its own")
	}
	if len(sh.Members) < 2 {
		return errors.New("a bundle has at least two members; one member is a single-surface item")
	}
	if len(sh.Members) > MaxMembers {
		return fmt.Errorf("a bundle has %d members, limit %d", len(sh.Members), MaxMembers)
	}
	seen := map[string]bool{}
	for i, m := range sh.Members {
		if blank(m.Name) {
			return fmt.Errorf("members[%d] has no name", i)
		}
		if len(m.Name) > MaxMemberNameBytes {
			return fmt.Errorf("members[%d] name is %d bytes, limit %d", i, len(m.Name), MaxMemberNameBytes)
		}
		if seen[m.Name] {
			return fmt.Errorf("members[%d] name %q is used twice; a citation naming it would be ambiguous", i, clip(m.Name, 64))
		}
		if isOutsideMark(m.Name) {
			return fmt.Errorf("members[%d] name %q is reserved: it opens an outside place", i, clip(m.Name, 64))
		}
		seen[m.Name] = true
		if !ValidSurface(m.Surface) {
			return fmt.Errorf("members[%d] surface %q is unknown", i, clip(string(m.Surface), 64))
		}
	}
	return nil
}

func (sh Shape) memberSurface(member string) (Surface, error) {
	if !sh.IsBundle() {
		if member != "" {
			return "", fmt.Errorf("member %q named on a single-surface item", clip(member, 64))
		}
		return sh.Surface, nil
	}
	for _, m := range sh.Members {
		if m.Name == member {
			return m.Surface, nil
		}
	}
	if member == "" {
		return "", errors.New("a bundle's citation names the member it cites")
	}
	return "", fmt.Errorf("member %q is not in this bundle", clip(member, 64))
}

func (sh Shape) validateLocus(field string, coords []string) error {
	names, closed, err := sh.coordinates(coords)
	if err != nil {
		return fmt.Errorf("%s: %w", field, err)
	}
	if len(coords) > len(names) {
		return fmt.Errorf("%s has %d coordinates, this item declares %d (%s)", field, len(coords), len(names), joinArrow(names))
	}
	for i, c := range coords {
		if blank(c) {

			return fmt.Errorf("%s coordinate %d (%s) is blank; supply the coarsest coordinates you established and stop, never pad", field, i, names[i])
		}
		if i > 0 && isOutsideMark(c) {
			return fmt.Errorf("%s coordinate %d (%s) is reserved: it opens an outside place and is never a value", field, i, names[i])
		}
		if c != strings.TrimSpace(c) {

			return fmt.Errorf("%s coordinate %d (%s) has surrounding whitespace", field, i, names[i])
		}
		if len(c) > MaxLocusCoordinateBytes {
			return fmt.Errorf("%s coordinate %d is %d bytes, limit %d", field, i, len(c), MaxLocusCoordinateBytes)
		}
		if values := closed[i]; values != nil && !slices.Contains(values, c) {
			return fmt.Errorf("%s coordinate %d (%s) is %q, not one of %v", field, i, names[i], clip(c, 64), values)
		}
	}
	return nil
}

func (sh Shape) coordinates(coords []string) (names []string, closed [][]string, err error) {
	if level := outsideLevelOf(coords); level != "" {
		if !sh.readsOutside(level) {
			return nil, nil, fmt.Errorf("the place is outside the device at %s, which no surface of this item reads", level)
		}
		return []string{outsideCoordinate, level}, [][]string{{coords[0]}, nil}, nil
	}
	if !sh.IsBundle() {
		spec := sh.spec(sh.Surface)
		return spec.Locus, closedFor(spec), nil
	}
	memberNames := make([]string, len(sh.Members))
	var named *Member
	for i, m := range sh.Members {
		memberNames[i] = m.Name
		if len(coords) > 0 && m.Name == coords[0] {
			named = &sh.Members[i]
		}
	}
	names, closed = []string{"member"}, [][]string{memberNames}
	if len(coords) == 0 {
		return names, closed, nil
	}
	if named == nil {

		return nil, nil, fmt.Errorf("coordinate 0 (member) is %q, not one of %v", clip(coords[0], 64), memberNames)
	}
	spec := sh.spec(named.Surface)
	return append(names, spec.Locus...), append(closed, closedFor(spec)...), nil
}

func joinArrow(names []string) string { return strings.Join(names, " → ") }

func closedFor(spec SurfaceSpec) [][]string {
	out := make([][]string, len(spec.Locus))
	for i, name := range spec.Locus {
		out[i] = spec.Closed[name]
	}
	return out
}

func (sh Shape) CheckCitation(c Citation) error { return sh.validateCitation(0, c) }

func (sh Shape) validateCitation(i int, c Citation) error {
	s, err := sh.memberSurface(c.Member)
	if err != nil {
		return fmt.Errorf("evidence[%d]: %w", i, err)
	}
	if want := surfaces[s].Citation; c.Kind != want {
		return fmt.Errorf("evidence[%d] kind %q, surface %q resolves %q", i, clip(string(c.Kind), 64), s, want)
	}
	if blank(c.Ref) || blank(c.Claim) {
		return fmt.Errorf("evidence[%d] needs both a ref and a claim", i)
	}
	if len(c.Ref) > MaxCitationRefBytes {
		return fmt.Errorf("evidence[%d] ref is %d bytes, limit %d", i, len(c.Ref), MaxCitationRefBytes)
	}
	if len(c.Claim) > MaxCitationClaimBytes {
		return fmt.Errorf("evidence[%d] claim is %d bytes, limit %d", i, len(c.Claim), MaxCitationClaimBytes)
	}
	return nil
}

type FactKind string

const (
	FactKindUnknown    FactKind = ""
	FactKindCount      FactKind = "count"
	FactKindTime       FactKind = "time"
	FactKindIdentifier FactKind = "identifier"
	FactKindValue      FactKind = "value"
)

func AllFactKinds() []FactKind {
	return []FactKind{FactKindUnknown, FactKindCount, FactKindTime, FactKindIdentifier, FactKindValue}
}

type Fact struct {
	ID   string   `json:"id"`
	Kind FactKind `json:"kind"`

	Member string `json:"member,omitempty"`

	Ask   string `json:"ask"`
	Value string `json:"value"`

	Alternates []string `json:"alternates,omitempty"`

	Tolerance string `json:"tolerance,omitempty"`

	Command string `json:"command"`

	Note string `json:"note,omitempty"`
}

var FactAlternatesRule = fmt.Sprintf("At most %d other forms of the same value, each in the fact's grammar (a relative time beside a time of day); "+
	"the grader never converts between clocks itself. An identifier fact's `tolerance` may be `casefold`, `numeric` or both instead.", MaxFactAlternates)

func (f Fact) validateAlternates() error {
	if len(f.Alternates) > MaxFactAlternates {
		return fmt.Errorf("%d alternates, limit %d", len(f.Alternates), MaxFactAlternates)
	}
	for j, a := range f.Alternates {
		if len(a) > MaxFactValueBytes {
			return fmt.Errorf("alternates[%d] is %d bytes, limit %d", j, len(a), MaxFactValueBytes)
		}
		if _, err := parseFactValue(f.Kind, a); err != nil {
			return fmt.Errorf("alternates[%d]: %w", j, err)
		}
		if strings.TrimSpace(a) == strings.TrimSpace(f.Value) || slices.IndexFunc(f.Alternates, func(o string) bool {
			return strings.TrimSpace(o) == strings.TrimSpace(a)
		}) != j {
			return fmt.Errorf("alternates[%d] repeats the value or another alternate", j)
		}
	}
	return nil
}

func CheckAuthoredAlternates(k Key) error {
	for _, f := range k.Facts {
		values := append([]string{f.Value}, f.Alternates...)
		for j := 1; j < len(values); j++ {
			a, err := parseFactValue(f.Kind, values[j])
			if err != nil {
				return fmt.Errorf("fact %s alternates[%d]: %w", clip(f.ID, 64), j-1, err)
			}
			for i := range j {
				if b, err := parseFactValue(f.Kind, values[i]); err == nil && sameValue(f.Kind, a, b) {
					return fmt.Errorf("fact %s alternates[%d] reads as %q, which the key already names; list only another form", clip(f.ID, 64), j-1, clip(values[i], 64))
				}
			}
		}
	}
	return nil
}

func checkAuthoredFacts(k Key) error {
	for _, f := range k.Facts {
		if err := ValidName("fact id", f.ID, MaxFactIDBytes); err != nil {
			return err
		}
		if f.Kind != FactKindValue {
			continue
		}
		for _, raw := range append([]string{f.Value}, f.Alternates...) {
			if v, err := parseFactValue(f.Kind, raw); err == nil && strings.ContainsFunc(v.unit, unicode.IsSpace) {
				return fmt.Errorf("fact %s: the unit of %q is one token, with nothing after it", clip(f.ID, 64), clip(raw, 64))
			}
		}
	}
	return nil
}

func checkFactID(id string) error {
	switch {
	case blank(id):
		return errors.New("has no id")
	case len(id) > MaxFactIDBytes:
		return fmt.Errorf("id is %d bytes, limit %d", len(id), MaxFactIDBytes)
	}
	return nil
}

const (
	MaxFactAlternates     = 4
	MaxFacts              = 64
	MaxFactIDBytes        = 64
	MaxFactValueBytes     = 512
	MaxFactToleranceBytes = 128
	MaxFactCommandBytes   = 4096
)

func (sh Shape) validateFacts(facts []Fact) error {
	if len(facts) > MaxFacts {
		return fmt.Errorf("key has %d facts, limit %d", len(facts), MaxFacts)
	}
	seen := map[string]bool{}
	for i, f := range facts {
		if err := oneOf("kind", f.Kind, AllFactKinds(), ""); err != nil {
			return fmt.Errorf("facts[%d]: %w", i, err)
		}
		if err := checkFactID(f.ID); err != nil {
			return fmt.Errorf("facts[%d] %w", i, err)
		}
		switch {
		case seen[f.ID]:
			return fmt.Errorf("facts[%d] id %q is used twice", i, clip(f.ID, 64))
		case blank(f.Value):
			return fmt.Errorf("facts[%d] has no value", i)
		case len(f.Value) > MaxFactValueBytes:
			return fmt.Errorf("facts[%d] value is %d bytes, limit %d", i, len(f.Value), MaxFactValueBytes)
		case len(f.Tolerance) > MaxFactToleranceBytes:
			return fmt.Errorf("facts[%d] tolerance is %d bytes, limit %d", i, len(f.Tolerance), MaxFactToleranceBytes)
		case blank(f.Command):
			return fmt.Errorf("facts[%d] (%s) has no command; a fact nobody can re-establish is an opinion", i, clip(f.ID, 64))
		case len(f.Command) > MaxFactCommandBytes:
			return fmt.Errorf("facts[%d] command is %d bytes, limit %d", i, len(f.Command), MaxFactCommandBytes)
		case blank(f.Ask):
			return fmt.Errorf("facts[%d] (%s) has no ask; an answerer cannot state a fact it was never asked", i, clip(f.ID, 64))
		case len(f.Ask) > MaxFactAskBytes:
			return fmt.Errorf("facts[%d] ask is %d bytes, limit %d", i, len(f.Ask), MaxFactAskBytes)
		}
		if _, err := parseFactValue(f.Kind, f.Value); err != nil {
			return fmt.Errorf("facts[%d] (%s): %w", i, clip(f.ID, 64), err)
		}
		if _, err := parseTolerance(f.Kind, f.Tolerance); err != nil {
			return fmt.Errorf("facts[%d] (%s): %w", i, clip(f.ID, 64), err)
		}
		if err := f.validateAlternates(); err != nil {
			return fmt.Errorf("facts[%d] (%s): %w", i, clip(f.ID, 64), err)
		}
		seen[f.ID] = true
		if f.Member != "" {
			if _, err := sh.memberSurface(f.Member); err != nil {
				return fmt.Errorf("facts[%d]: %w", i, err)
			}
		}
	}
	return nil
}
