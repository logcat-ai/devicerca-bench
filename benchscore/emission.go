// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

type EmissionState string

const (
	EmissionUnknown EmissionState = ""

	EmissionValidFirstTime EmissionState = "valid_first_time"

	EmissionValidAfterRepair EmissionState = "valid_after_repair"

	EmissionMalformed EmissionState = "malformed"

	EmissionMissing EmissionState = "missing"
)

func AllEmissionStates() []EmissionState {
	return []EmissionState{EmissionUnknown, EmissionValidFirstTime, EmissionValidAfterRepair, EmissionMalformed, EmissionMissing}
}
