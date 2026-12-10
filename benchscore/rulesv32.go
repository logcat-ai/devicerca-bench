// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"slices"
	"strings"
)

func (sh Shape) mixedWithCapture() bool {
	if !sh.IsBundle() {
		return false
	}
	hasCapture, hasOther := false, false
	for _, m := range sh.Members {
		if sh.spec(m.Surface).OutsideInMixedBundle {
			hasCapture = true
		} else {
			hasOther = true
		}
	}
	return hasCapture && hasOther
}

func (sh Shape) capturesNetworkLevel(level string) bool {
	return slices.ContainsFunc(sh.surfacesOf(), func(s Surface) bool {
		spec := sh.spec(s)
		return spec.OutsideInMixedBundle && spec.readsOnDevice(level)
	})
}

func (sh Shape) captureOutsideMemberOK(member string) bool {
	if member == "" {
		return true
	}
	s, err := sh.memberSurface(member)
	if err != nil {
		return false
	}
	spec := sh.spec(s)
	return spec.OutsideInMixedBundle || spec.readsOutside(EndpointLevel)
}

func (sh Shape) captureNetworkPlace(v int, place []PlaceLevel, unique bool) (ep PlaceLevel, ok bool) {
	member, members := "", 0
	var seen []string
	for _, l := range place {
		if l.Level == MemberLevel {
			member, members = strings.TrimSpace(l.Value), members+1
			continue
		}
		if !sh.capturesNetworkLevel(l.Level) || unique && slices.Contains(seen, l.Level) {
			return PlaceLevel{}, false
		}
		seen = append(seen, l.Level)
		if l.Level == EndpointLevel {
			ep = l
		}
	}
	if members > 1 || len(seen) == 0 || !sh.captureOutsideMemberOK(member) ||
		v >= namedMemberNetworkFrom && member != "" && !sh.memberHoldsNetwork(member, seen) {
		return PlaceLevel{}, false
	}
	return ep, true
}

func (sh Shape) outsideCauseUnder(v int, m Mechanism, place []PlaceLevel) bool {
	return sh.outsideCause(m, place) || sh.outsideByCapture(v, m, place)
}

func (sh Shape) outsideByCapture(v int, m Mechanism, place []PlaceLevel) bool {
	if v < captureOutsideFrom || m != MechExternalCondition || !sh.mixedWithCapture() {
		return false
	}
	_, ok := sh.captureNetworkPlace(v, place, false)
	return ok
}

func (k Key) captureEndpointReading(v int, sh Shape, p places, lists [][]candidate, unnamed []string) func(StatedCause, []string) ([]string, bool) {
	if v < captureOutsideFrom || !sh.mixedWithCapture() || !sh.readsOutside(EndpointLevel) ||
		!slices.ContainsFunc(k.refs(), func(r LocusRef) bool { return r.OutsideLevel() == EndpointLevel }) {
		return nil
	}
	onDevice := func(got []string) bool {
		if len(got) == 0 || outsideLevelOf(got) != "" {
			return false
		}
		return slices.ContainsFunc(lists, func(l []candidate) bool { return p.deviceMatched(v, got, l) })
	}
	return func(s StatedCause, got []string) ([]string, bool) {
		ep, ok := sh.captureNetworkPlace(v, s.labelledPlace(), true)
		if !ok || ep.Level == "" || onDevice(got) {
			return nil, false
		}
		return outsideCoords(EndpointLevel, ep.Value, unnamed)
	}
}
