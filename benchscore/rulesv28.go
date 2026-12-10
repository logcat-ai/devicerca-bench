// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
	"strings"
)

func (c acceptedCause) outsideDevice() bool {
	return c.mechanism == MechExternalCondition || c.placedOutside()
}

func clearsDevice(v int, sh Shape, rc ReportCommitment) bool {
	first, ok := rc.First()
	if !ok || rc.Conclusion != ConclusionCause || !first.affirms() || !sh.outsideCauseUnder(v, first.Mechanism, first.labelledPlace()) {
		return false
	}
	if rc.Conflict != nil && sh.deviceFault(rc.Conflict.BodyMechanism, rc.Conflict.BodyPlace) {
		return false
	}
	stated := slices.Concat(rc.Causes, rc.Rivals)
	if v >= causeRivalsFrom {
		stated = append(stated, rc.CauseRivals...)
	}
	return !slices.ContainsFunc(stated, func(s StatedCause) bool { return sh.deviceFault(s.Mechanism, s.labelledPlace()) })
}

func (s StatedCause) affirms() bool {
	if s.Confidence == ConfidenceLow {
		return false
	}
	switch s.Reading {
	case CauseReadingUnknown, CauseReadingFirm:
		return true
	case CauseReadingHedged, CauseReadingWhichEvent:
		return false
	default:
		return false
	}
}

func (sh Shape) outsideCause(m Mechanism, place []PlaceLevel) bool {
	outside, onDevice := sh.outsideLevels(place)
	if m == MechExternalCondition {
		return len(place) == 0 || outside > 0
	}
	return IsFault(m) && outside > 0 && onDevice == 0
}

func (sh Shape) deviceFault(m Mechanism, place []PlaceLevel) bool {
	return IsFault(m) && m != MechExternalCondition && !sh.outsideCause(m, place)
}

func (sh Shape) outsideLevels(place []PlaceLevel) (outside, onDevice int) {
	member := ""
	if i := slices.IndexFunc(place, func(l PlaceLevel) bool { return l.Level == MemberLevel }); i >= 0 {
		member = strings.TrimSpace(place[i].Value)
	}
	for _, l := range place {
		switch {
		case l.Level == MemberLevel:
		case sh.outsideAt(member, l.Level):
			outside++
		default:
			onDevice++
		}
	}
	return outside, onDevice
}

const DeviceClearedReading = "`device_cleared`: the key's cause is outside the device (`external_condition`, or a `repaired` place with `levels`) and the key has one part; the report concludes that cause as its answer (an answer that lists possible causes and ranks one alone first is read as concluding that one), not at its own stated low confidence, not one of several causes it leaves tied at the top, and not only the hypothesis of an answer leaving the cause undetermined, with a kind the key accepts (`mechanism` `exact`), states no fault of the device beside it, as a part, or as a rival a candidates conclusion leaves standing beside its ranked first (from rules v30, also as a candidate a cause conclusion leaves standing beside the one it concludes), and its place is not the key's own place"

func deviceCleared(r ruling, k Key, cause acceptedCause, sc ItemScore, a Answer) bool {
	return r.report && r.v >= deviceClearedFrom && a.cleared && cause.outsideDevice() && clearable(k.Kind, sc)
}

func clearable(kind ItemKind, sc ItemScore) bool {
	return kind.Axis() == AxisCause && sc.Parts == 0 && sc.Commitment == CommitmentCommitted && sc.Mechanism == RelationExact &&
		sc.Locus != RelationExact && sc.Locus != RelationNotApplicable
}

func deviceClearedRefused(kind ItemKind, sc ItemScore) error {
	if !rulesFrom(sc.Ruler.Rules, deviceClearedFrom) || sc.Outcome != OutcomeGraded || !clearable(kind, sc) || sc.Fix == nil {
		return fmt.Errorf("it records a cleared device under rules %q on a %s item, %s, mechanism %s, locus %s, fix verdict %t: only a committed cause of an accepted kind under rules %s or later, its place not credited in full, beside its fix verdict, is",
			clip(sc.Ruler.Rules, 64), kind, sc.Commitment, sc.Mechanism, sc.Locus, sc.Fix != nil, rulesNamed(deviceClearedFrom))
	}
	return nil
}
