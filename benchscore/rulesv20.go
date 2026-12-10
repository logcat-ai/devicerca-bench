// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type PlaceRole string

const (
	PlaceRoleUnknown PlaceRole = ""

	PlaceRoleVictim PlaceRole = "victim"

	PlaceRoleCoCause PlaceRole = "co_cause"

	PlaceRoleWorkaround PlaceRole = "workaround"
)

func AllPlaceRoles() []PlaceRole {
	return []PlaceRole{PlaceRoleUnknown, PlaceRoleVictim, PlaceRoleCoCause, PlaceRoleWorkaround}
}

var placeRoleMeaning = map[PlaceRole]string{
	PlaceRoleVictim:     "the place suffers the cause; fixing it changes nothing.",
	PlaceRoleCoCause:    "the place is part of the cause, beside the repaired place.",
	PlaceRoleWorkaround: "a change there avoids the failure rather than making the failing behaviour correct.",
}

func (r PlaceRole) Meaning() string { return placeRoleMeaning[r] }

func AdjacentWorth(role PlaceRole) (right, points float64) {
	return placeCredit(currentRules, ItemScore{Locus: RelationAdjacent, LocusMatched: LocusMatchedAdjacent}, role).Worth()
}

func (c PlaceCredit) Worth() (right, points float64) {
	r, p, _ := c.worth(currentRules)
	return float64(r) / 2, float64(p) / 2
}

type PlaceCredit string

const (
	PlaceCreditUnknown PlaceCredit = ""

	PlaceCreditOwn PlaceCredit = "own"

	PlaceCreditNoPlace PlaceCredit = "no_place"

	PlaceCreditReported PlaceCredit = "reported"

	PlaceCreditVictim     PlaceCredit = "victim"
	PlaceCreditCoCause    PlaceCredit = "co_cause"
	PlaceCreditWorkaround PlaceCredit = "workaround"

	PlaceCreditAdjacent PlaceCredit = "adjacent"

	PlaceCreditSettingElsewhere PlaceCredit = "setting_elsewhere"

	PlaceCreditNone PlaceCredit = "none"

	PlaceCreditDeviceCleared PlaceCredit = "device_cleared"
)

func AllPlaceCredits() []PlaceCredit {
	return []PlaceCredit{PlaceCreditUnknown, PlaceCreditOwn, PlaceCreditNoPlace, PlaceCreditReported, PlaceCreditVictim, PlaceCreditCoCause,
		PlaceCreditWorkaround, PlaceCreditAdjacent, PlaceCreditSettingElsewhere, PlaceCreditNone, PlaceCreditDeviceCleared}
}

type FixVerdict struct {
	Place              PlaceCredit `json:"place"`
	Right              float64     `json:"right"`
	Points             float64     `json:"points"`
	KeyLacksFixElement bool        `json:"key_lacks_fix_element,omitempty"`
}

func fixVerdict(v int, k Key, sc ItemScore, place PlaceCredit) *FixVerdict {
	f := &FixVerdict{Place: place, KeyLacksFixElement: len(k.MustName) == 0}
	right, points, _ := place.worth(v)
	if verdictRight(k, sc) || coCausePays(v, sc, place) {
		f.Right = float64(right) / 2
	}
	if headlineStands(v, sc, place) && !f.KeyLacksFixElement {
		f.Points = float64(points) / 2
	}
	return f
}

func placeCredit(v int, sc ItemScore, role PlaceRole) PlaceCredit {
	switch {
	case sc.DeviceCleared:
		return PlaceCreditDeviceCleared
	case sc.Locus == RelationNotApplicable:
		return PlaceCreditNoPlace
	case sc.Locus == RelationExact:
		return PlaceCreditOwn
	case sc.Locus != RelationAdjacent:
		return PlaceCreditNone
	case sc.LocusMatched == LocusMatchedConfiguration:
		return PlaceCreditSettingElsewhere
	case role == PlaceRoleCoCause, role == PlaceRoleWorkaround && v < workaroundsFrom:
		return PlaceCreditCoCause
	case role == PlaceRoleWorkaround:
		return PlaceCreditWorkaround
	case role == PlaceRoleVictim, sc.LocusMatched == LocusMatchedAdjacent && v < unmarkedAdjacentHalfFrom:
		return PlaceCreditVictim
	case sc.LocusMatched == LocusMatchedAdjacent:
		return PlaceCreditAdjacent
	default:
		return PlaceCreditReported
	}
}

func (c acceptedCause) placeRole(p places, locus []string) PlaceRole {
	_, at := p.bestRef(p.canonical(locus), c.headlineRefs(p))
	if at <= 0 {
		return PlaceRoleUnknown
	}
	if len(c.reported.Coordinates) > 0 {
		if at == 1 {
			return c.reported.Role
		}
		at--
	}
	return c.adjacent[at-1].Role
}

func (c acceptedCause) roleAt(p places, sc ItemScore, locus []string) PlaceRole {
	if sc.Locus != RelationAdjacent || sc.LocusMatched == LocusMatchedConfiguration {
		return PlaceRoleUnknown
	}
	return c.placeRole(p, locus)
}

func headlineCredit(r ruling, k Key, sc ItemScore, causes []acceptedCause, p places, cause acceptedCause, locus []string) PlaceCredit {
	return coCauseBeside(r.v, k, sc, causes, p, locus, placeCredit(r.v, sc, cause.roleAt(p, sc, locus)))
}

func (f *FixVerdict) check(kind ItemKind, rules string, sc ItemScore) error {
	if f == nil {
		return nil
	}
	v, _ := rulesVersion(rules)
	right, points, known := f.Place.worth(v)
	worth := func(got float64, halves int) bool { return got == 0 || got == float64(halves)/2 }
	switch {
	case !rulesFrom(rules, fixVerdictsFrom) || kind.Axis() != AxisCause || sc.Outcome != OutcomeGraded:
		return fmt.Errorf("it records a fix verdict under rules %q on a %s item scored %s, which read none", clip(rules, 64), kind, sc.Outcome)
	case (f.Place == PlaceCreditDeviceCleared) != sc.DeviceCleared:
		return errors.New("its fix verdict credits a cleared device where the score records none, or none where it records one")
	case f.Place == PlaceCreditUnknown || !known:
		return fmt.Errorf("its fix verdict credits place %q, none the roster names under rules %q", clip(string(f.Place), 64), clip(rules, 64))
	case !worth(f.Right, right) || !worth(f.Points, points):
		return errors.New("its fix verdict scores points its place is not worth")
	case f.KeyLacksFixElement != (sc.MustName == nil):
		return errors.New("its fix verdict says the key names a fix element where no must-name check was read, or none where one was")
	case sc.Correct && f.Right == 0 && right > 0:
		return errors.New("its fix verdict scores nothing beside a correct verdict")
	case !f.KeyLacksFixElement && (f.Points > 0) != (headlineStands(v, sc, f.Place) && points > 0):
		return errors.New("its fix verdict's points disagree with its verdict")
	case f.KeyLacksFixElement && f.Points != 0:
		return errors.New("its fix verdict scores a key that names no fix element")
	}
	return nil
}

func (k Key) validatePlaceRoles() error {
	for ci, c := range k.acceptedCauses(currentRules) {
		field := ""
		if ci > 0 {
			field = "leading_causes "
		}
		if c.repaired.Role != PlaceRoleUnknown {
			return fmt.Errorf("%srepaired carries role %q: a role is read only on a reported or adjacent location", field, clip(string(c.repaired.Role), 64))
		}
		for _, r := range append([]LocusRef{c.reported}, c.adjacent...) {
			if !slices.Contains(AllPlaceRoles(), r.Role) {
				return fmt.Errorf("%slocation role %q is not one of %v", field, clip(string(r.Role), 64), declared(AllPlaceRoles()))
			}
		}
	}
	others := []LocusRef{k.Explanation}
	for _, f := range k.Further {
		others = append(others, f.Repaired)
	}
	for _, s := range k.Chain {
		others = append(others, s.Locus)
	}
	if k.FixTarget != nil {
		others = append(others, k.FixTarget.Locus)
	}
	for _, r := range others {
		if r.Role != PlaceRoleUnknown {
			return errors.New("a role is read only on a cause's reported or adjacent location")
		}
	}
	return nil
}

type NotRightAnswer struct {
	Mechanism Mechanism `json:"mechanism,omitempty"`
	Place     []string  `json:"place,omitempty"`
	Note      string    `json:"note,omitempty"`
}

const MaxNotRight = 16

var NotRightRule = fmt.Sprintf("`not_right` lists at most %d answers the key's own text calls wrong or insufficient, each a `mechanism`, a `place` "+
	"(coordinates, coarsest first) or both, with an optional `note`. A key is refused when written if it credits one: a listed mechanism that is a "+
	"cause's mechanism alternate, or a listed place equal to or within a cause's reported or adjacent location (with the mechanism, where one is "+
	"listed, accepted by that cause, or any mechanism at a location marked `co_cause`, which is credited whatever its kind).", MaxNotRight)

func (k Key) validateNotRight(shape Shape) error {
	if len(k.NotRight) > MaxNotRight {
		return fmt.Errorf("not_right lists %d answers, limit %d", len(k.NotRight), MaxNotRight)
	}
	for i, n := range k.NotRight {
		field := fmt.Sprintf("not_right[%d]", i)
		switch {
		case n.Mechanism == "" && len(n.Place) == 0:
			return fmt.Errorf("%s names neither a mechanism nor a place", field)
		case n.Mechanism != "" && !ValidMechanism(n.Mechanism):
			return fmt.Errorf("%s mechanism %q is not in the closed vocabulary", field, clip(string(n.Mechanism), 64))
		case len(n.Note) > MaxNoteBytes:
			return fmt.Errorf("%s note is %d bytes, limit %d", field, len(n.Note), MaxNoteBytes)
		}
		if len(n.Place) > 0 {
			if err := shape.validateLocus(field+" place", n.Place); err != nil {
				return err
			}
		}
	}
	return nil
}

func (k Key) checkNotRightCredited() error {
	if len(k.NotRight) == 0 {
		return nil
	}
	p := k.places()
	for i, n := range k.NotRight {
		place := p.canonical(n.Place)
		for _, c := range k.acceptedCauses(currentRules) {
			_, accepted := c.mechanismMatch(n.Mechanism)
			if len(place) == 0 {
				if slices.Contains(c.alternates, n.Mechanism) {
					return fmt.Errorf("not_right[%d] names mechanism %s, which the key accepts as a mechanism alternate: drop one of the two", i, n.Mechanism)
				}
				continue
			}
			for _, r := range c.besideRefs() {
				if n.Mechanism != "" && !accepted && r.Role != PlaceRoleCoCause {
					continue
				}
				credited := p.canonical(r.Coordinates)
				if len(credited) > 0 && len(place) >= len(credited) && commonPrefix(place, credited) == len(credited) {
					return fmt.Errorf("not_right[%d] names a place the key credits beside its cause (%s): drop one of the two",
						i, strings.Join(r.Coordinates, " > "))
				}
			}
		}
	}
	return nil
}
