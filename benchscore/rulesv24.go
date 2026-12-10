// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import "fmt"

var CoCausePaysRule = fmt.Sprintf("A `%s` place earns its credit whatever kind of fault the answer states there; every other place needs a kind the key accepts.", PlaceRoleCoCause)

func coCausePays(v int, sc ItemScore, place PlaceCredit) bool {
	return v >= coCausesAnyKindFrom && place == PlaceCreditCoCause && sc.Commitment == CommitmentCommitted && sc.Parts == 0
}

func headlineStands(v int, sc ItemScore, place PlaceCredit) bool {
	return sc.Correct || coCausePays(v, sc, place) && (sc.MustName.allows() || v >= alternateNamesFrom && sc.MustName.anyAllows())
}

func coCauseBeside(v int, k Key, sc ItemScore, causes []acceptedCause, p places, locus []string, credit PlaceCredit) PlaceCredit {
	right, points, _ := credit.worth(v)
	coRight, coPoints, _ := PlaceCreditCoCause.worth(v)
	if !coCausePays(v, sc, PlaceCreditCoCause) || verdictRight(k, sc) && right >= coRight && points >= coPoints {
		return credit
	}
	for _, c := range causes {
		if rel, _ := c.matchLocus(p, locus); rel == RelationAdjacent && c.placeRole(p, locus) == PlaceRoleCoCause {
			return PlaceCreditCoCause
		}
	}
	return credit
}
