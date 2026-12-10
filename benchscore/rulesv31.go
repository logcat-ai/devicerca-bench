// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import "slices"

func (k Key) alternateNames(m Mechanism) (AlternateNames, bool) {
	i := slices.IndexFunc(k.MechanismAlternateNames, func(a AlternateNames) bool { return a.Mechanism == m })
	if i < 0 {
		return AlternateNames{}, false
	}
	return k.MechanismAlternateNames[i], true
}

func (k Key) mustNameGroupsFor(v int, m Mechanism, sc ItemScore) ([][]string, Mechanism) {
	if v >= alternateNamesFrom && sc.LeadingCause == 0 && sc.MechanismMatched == MechanismMatchedAlternate {
		if a, ok := k.alternateNames(m); ok {
			return a.Groups(), m
		}
	}
	return k.MustNameGroups(), ""
}

func (k Key) anyNamed(v int, stated func([][]string) bool) bool {
	if v < alternateNamesFrom || len(k.MechanismAlternateNames) == 0 {
		return false
	}
	return stated(k.MustNameGroups()) || slices.ContainsFunc(k.MechanismAlternateNames, func(a AlternateNames) bool { return stated(a.Groups()) })
}

func (c *MustNameCheck) anyAllows() bool { return c != nil && c.AnyNamed }
