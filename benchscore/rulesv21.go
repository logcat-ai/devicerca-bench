// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

func (c PlaceCredit) worth(v int) (right, points int, known bool) {
	switch c {
	case PlaceCreditOwn, PlaceCreditNoPlace:
		return 2, 2, true
	case PlaceCreditCoCause, PlaceCreditSettingElsewhere:
		return 1, 1, true
	case PlaceCreditVictim:
		if v >= victimsEarnNothingFrom {
			return 0, 0, true
		}
		return 1, 1, true
	case PlaceCreditReported:
		if v >= reportedEarnsNothingFrom {
			return 0, 0, true
		}
		return 1, 1, true
	case PlaceCreditWorkaround:
		if v >= workaroundsFrom {
			return 1, 0, true
		}
		return 0, 0, false
	case PlaceCreditAdjacent:
		if v >= unmarkedAdjacentHalfFrom {
			return 1, 1, true
		}
		return 0, 0, false
	case PlaceCreditNone:
		return 0, 0, true
	case PlaceCreditDeviceCleared:
		if v >= deviceClearedFrom {
			return 2, 2, true
		}
		return 0, 0, false
	default:
		return 0, 0, false
	}
}
