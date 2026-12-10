// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"regexp"
)

type Reading struct {
	Commitment ReportCommitment `json:"commitment"`
	Answer     Answer           `json:"answer"`
	Ambiguous  bool             `json:"ambiguous,omitempty"`

	configVerdicts *ConfigVerdicts

	conclusionText []string

	kindsCarried func(Mechanism) bool
}

var plainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func ValidName(field, v string, limit int) error {
	if len(v) > limit || !plainName.MatchString(v) {
		return fmt.Errorf("%s %q is a plain name of letters, digits, '.', '_' and '-', at most %d bytes", field, clip(v, 64), limit)
	}
	return nil
}
