// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"regexp"
	"strconv"
)

var (
	relTimeRE = regexp.MustCompile(`^\s*\[?\s*(\d{1,10})\.(\d{1,9})\]?`)

	clockTimeRE = regexp.MustCompile(`^\s*\[?(?:\d{4}-\d{2}-\d{2}[ T]|\d{2}-\d{2}\s+|[A-Z][a-z]{2}\s+\d{1,2}\s+)?(\d{1,2}):(\d{2}):(\d{2})(?:[.,](\d{1,9}))?(?:[^\d:]|$)`)
)

const maxLineTimeHead = 64

func LineTime(line string) (float64, bool) {
	head := line[:min(len(line), maxLineTimeHead)]
	if m := relTimeRE.FindStringSubmatch(head); m != nil {
		v, err := strconv.ParseFloat(m[1]+"."+m[2], 64)
		return v, err == nil
	}
	m := clockTimeRE.FindStringSubmatch(head)
	if m == nil {
		return 0, false
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	s, _ := strconv.Atoi(m[3])
	if h > 23 || mi > 59 || s > 60 {
		return 0, false
	}
	v := float64(h*3600 + mi*60 + s)
	if m[4] != "" {
		frac, _ := strconv.ParseFloat("0."+m[4], 64)
		v += frac
	}
	return v, true
}
