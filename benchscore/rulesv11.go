// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import "slices"

const ExplanationRule = "Only when `mechanism` is `no_fault`: the location the expected behaviour comes from (a deliberate outside " +
	"action or an expected condition the files show). An answer naming `external_condition` at this location, or at a finer place " +
	"within it, is credited as no fault; any other mechanism, a coarser location, or any other location, is not."

func (k Key) explainedAt(p places, r ruling, m Mechanism, locus []string) bool {
	if r.v < equivalencesFrom || k.Mechanism != MechNoFault || m != MechExternalCondition || len(k.Explanation.Coordinates) == 0 {
		return false
	}
	at, want := p.canonical(locus), p.canonical(k.Explanation.Coordinates)
	if r.v >= explainedWithinFrom {
		return commonPrefix(at, want) == len(want)
	}
	return slices.Equal(at, want)
}
