// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
	"strings"
)

func locateOutside(sh Shape, unnamed []string, locate func(StatedCause) []string, also func(s StatedCause, onDev []string) ([]string, bool)) func(StatedCause) []string {
	return func(s StatedCause) []string {
		if out, ok := outsideReading(sh, s.labelledPlace(), unnamed); ok {
			return out
		}
		out := locate(s)
		if also != nil {
			if read, ok := also(s, out); ok {
				return read
			}
		}
		if outsideLevelOf(out) == "" {
			return out
		}
		return nil
	}
}

func (k Key) outsideUnread(v int) error {
	if level := k.outsideLevel(); v < outsidePlacesFrom && level != "" {
		return fmt.Errorf("item %s places a cause outside the device at %s, which %s do not read: score it under %s or later",
			clip(k.ItemID, 64), level, rulesNamed(v), rulesNamed(outsidePlacesFrom))
	}
	return nil
}

func (s StatedCause) labelledPlace() []PlaceLevel {
	if len(s.ReportPlace) > 0 {
		return s.ReportPlace
	}
	return s.Place
}

func outsideReading(sh Shape, place []PlaceLevel, unnamed []string) ([]string, bool) {
	var at, member PlaceLevel
	for _, p := range place {
		switch {
		case p.Level == MemberLevel && member.Level == "":
			member = p
		case p.Level != MemberLevel && at.Level == "":
			at = p
		default:
			return nil, false
		}
	}
	if at.Level == "" || !sh.outsideAt(strings.TrimSpace(member.Value), at.Level) {
		return nil, false
	}
	return outsideCoords(at.Level, at.Value, unnamed)
}

func outsideCoords(level, raw string, unnamed []string) ([]string, bool) {
	if slices.Contains(unnamed, level) {
		return []string{outsideMark(level)}, true
	}
	var value string
	if level == EndpointLevel {
		value = EndpointHost(raw)
	} else {
		value = strings.TrimSpace(raw)
	}
	if value == "" {
		return nil, false
	}
	return []string{outsideMark(level), value}, true
}

func (sh Shape) outsideAt(member, level string) bool {
	if sh.IsBundle() && member != "" {
		s, err := sh.memberSurface(member)
		return err == nil && sh.spec(s).readsOutside(level)
	}
	reads := false
	for _, s := range sh.surfacesOf() {
		spec := sh.spec(s)
		if spec.readsOnDevice(level) {
			return false
		}
		reads = reads || spec.readsOutside(level)
	}
	return reads
}
