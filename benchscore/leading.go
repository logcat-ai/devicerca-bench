// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
	"strings"
)

type LeadingCause struct {
	Mechanism           Mechanism   `json:"mechanism"`
	MechanismAlternates []Mechanism `json:"mechanism_alternates,omitempty"`
	Repaired            LocusRef    `json:"repaired"`
	Reported            LocusRef    `json:"reported,omitempty"`
	Adjacent            []LocusRef  `json:"adjacent,omitempty"`
}

const MaxLeadingCauses = 3

var LeadingCausesRule = fmt.Sprintf("At most %d other causes the files leave as right as the primary, each a fault at its own `repaired` "+
	"location (with its own `reported`, `adjacent` and `mechanism_alternates` as the primary's), only beside a primary fault on a key that is "+
	"not `multi_part`. A cause at a place the primary or another cause is repaired at is a mechanism alternate, not a leading cause.",
	MaxLeadingCauses)

type acceptedCause struct {
	mechanism          Mechanism
	alternates         []Mechanism
	repaired, reported LocusRef
	adjacent           []LocusRef
}

func (k Key) primary() acceptedCause {
	return acceptedCause{k.Mechanism, k.MechanismAlternates, k.Repaired, k.Reported, k.Adjacent}
}

func (k Key) acceptedCauses(v int) []acceptedCause {
	out := []acceptedCause{k.primary()}
	if v < equivalencesFrom {
		return out
	}
	for _, c := range sortedLeading(k.LeadingCauses) {
		out = append(out, acceptedCause{c.Mechanism, c.MechanismAlternates, c.Repaired, c.Reported, c.Adjacent})
	}
	return out
}

func SameAcceptedCauses(a, b Key) bool {
	ids := func(k Key) []string {
		out := []string{findingID(k.Mechanism, k.Repaired.Coordinates)}
		for _, c := range k.LeadingCauses {
			out = append(out, findingID(c.Mechanism, c.Repaired.Coordinates))
		}
		slices.Sort(out)
		return out
	}
	if len(a.LeadingCauses)+len(b.LeadingCauses) > 0 && !slices.Equal(ids(a), ids(b)) {
		return false
	}
	return sameExplanation(a, b)
}

func sameCausesBeside(a, b Key) bool {
	ids := func(k Key) []string {
		var out []string
		for _, c := range k.LeadingCauses {
			out = append(out, findingID(c.Mechanism, c.Repaired.Coordinates))
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(ids(a), ids(b)) && sameExplanation(a, b)
}

func sameExplanation(a, b Key) bool {
	p := a.placesUnder(ruling{v: currentRules})
	return slices.Equal(p.canonical(a.Explanation.Coordinates), p.canonical(b.Explanation.Coordinates))
}

func sortedLeading(cs []LeadingCause) []LeadingCause {
	return slices.SortedFunc(slices.Values(cs), func(a, b LeadingCause) int {
		return strings.Compare(findingID(a.Mechanism, a.Repaired.Coordinates), findingID(b.Mechanism, b.Repaired.Coordinates))
	})
}

func (c acceptedCause) mechanismMatch(m Mechanism) (MechanismMatched, bool) {
	switch {
	case m == c.mechanism:
		return MechanismMatchedPrimary, true
	case slices.Contains(c.alternates, m):
		return MechanismMatchedAlternate, true
	default:
		return MechanismMatchedUnknown, false
	}
}

func (c acceptedCause) headlineRefs(p places) []candidate {
	refs := []candidate{{p.canonical(c.repaired.Coordinates), RelationExact, LocusMatchedRepaired, true}}
	if c.placedOutside() {
		return refs
	}
	if len(c.reported.Coordinates) > 0 {
		refs = append(refs, candidate{p.canonical(c.reported.Coordinates), RelationAdjacent, LocusMatchedReported, false})
	}
	for _, a := range c.adjacent {
		refs = append(refs, candidate{p.canonical(a.Coordinates), RelationAdjacent, LocusMatchedAdjacent, false})
	}
	return refs
}

func (c acceptedCause) matchLocus(p places, answer []string) (Relation, LocusMatched) {
	if len(c.repaired.Coordinates) == 0 {
		return RelationNotApplicable, LocusMatchedUnknown
	}
	return p.matchCanonical(p.canonical(answer), c.headlineRefs(p))
}

func (c acceptedCause) names(p places, n AnswerFinding) bool {
	_, ok := c.mechanismMatch(n.Mechanism)
	rel, _ := c.matchLocus(p, n.Locus)
	return ok && IsFault(n.Mechanism) && (rel == RelationExact || rel == RelationAdjacent)
}

func closestCause(causes []acceptedCause, p places, mechanism Mechanism, locus []string) int {
	best, bestRank := 0, -1
	for i, c := range causes {
		_, mechOK := c.mechanismMatch(mechanism)
		rel, _ := c.matchLocus(p, locus)
		r := rank(rel)
		if mechOK {
			r += 10
			if rel == RelationExact || rel == RelationAdjacent || rel == RelationNotApplicable {
				r += 10
			}
		}
		if r > bestRank {
			best, bestRank = i, r
		}
	}
	return best
}

func (k Key) validateLeadingCauses(shape Shape) error {
	if len(k.LeadingCauses) == 0 {
		return nil
	}
	switch {
	case !k.Kind.GradesMechanism() || !IsFault(k.Mechanism) || k.MultiPart:
		return fmt.Errorf("leading causes belong to a key whose primary cause is a fault graded on its mechanism, not a multi-part one")
	case len(k.LeadingCauses) > MaxLeadingCauses:
		return fmt.Errorf("key has %d leading causes, limit %d", len(k.LeadingCauses), MaxLeadingCauses)
	}
	seen := map[string]bool{findingID(k.Mechanism, k.Repaired.Coordinates): true}
	for _, f := range k.Further {
		seen[findingID(f.Mechanism, f.Repaired.Coordinates)] = true
	}
	repaired := map[string]bool{fmt.Sprintf("%q", k.Repaired.Coordinates): true}
	for i, c := range k.LeadingCauses {
		field := fmt.Sprintf("leading_causes[%d]", i)
		if err := shape.validateFinding(field, c.Mechanism, c.Repaired.Coordinates, seen); err != nil {
			return err
		}
		if at := fmt.Sprintf("%q", c.Repaired.Coordinates); repaired[at] {
			return fmt.Errorf("%s is repaired where another cause of the key is: name its mechanism as a mechanism alternate", field)
		} else {
			repaired[at] = true
		}
		alt := Key{Kind: k.Kind, Mechanism: c.Mechanism, MechanismAlternates: c.MechanismAlternates}
		if err := alt.validateMechanismAlternates(); err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
		if err := shape.validateLocations(field+" ", c.Repaired, c.Reported, c.Adjacent); err != nil {
			return err
		}
	}
	return nil
}

func (k Key) checkCausePlaces(p places) error {
	causes := k.acceptedCauses(currentRules)
	if len(causes) < 2 {
		return nil
	}
	for ci, c := range causes {
		credited := c.besideRefs()
		for oi, o := range causes {
			if oi == ci {
				continue
			}
			for _, r := range credited {
				if nested(p.canonical(r.Coordinates), p.canonical(o.repaired.Coordinates)) {
					return fmt.Errorf("a location credited to one accepted cause is nested with the place another is repaired at; name it on one cause only")
				}
			}
		}
	}
	return nil
}
