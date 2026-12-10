// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
)

type RealismStatus int

const (
	RealismUnknown RealismStatus = iota

	RealismPass

	RealismFail

	RealismInsufficient

	RealismUnmeasured

	RealismCouldNotLook
)

var realismNames = []string{"unknown", "pass", "fail", "insufficient", "unmeasured", "could_not_look"}

func (s RealismStatus) String() string {
	if s < 0 || int(s) >= len(realismNames) {
		return "unknown"
	}
	return realismNames[s]
}

func (s RealismStatus) Describe() string {
	switch s {
	case RealismPass:
		return "measured: the judges cannot tell the generated captures from real ones"
	case RealismFail:
		return "measured: a judge tells the generated captures from real ones; fix the features it names"
	case RealismInsufficient:
		return "not decided: the real or generated captures are too few to decide"
	case RealismUnmeasured:
		return "unmeasured: no real reference pool exists for this population"
	case RealismCouldNotLook:
		return "not measured: something the measurement needed could not be read; it never settles"
	default:
		return "not stated"
	}
}

func (s RealismStatus) Settles() bool {
	switch s {
	case RealismPass, RealismInsufficient, RealismUnmeasured:
		return true
	}
	return false
}

func (s RealismStatus) Waivable() bool { return s == RealismFail || s == RealismUnmeasured }

func (s RealismStatus) MarshalText() ([]byte, error) { return []byte(s.String()), nil }

func (s *RealismStatus) UnmarshalText(b []byte) error {
	i := slices.Index(realismNames, string(b))
	if i < 0 {
		return fmt.Errorf("unknown realism status %q", b)
	}
	*s = RealismStatus(i)
	return nil
}
