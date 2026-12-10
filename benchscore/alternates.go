// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
)

const MaxMechanismAlternates = 2

var MechanismAlternatesRule = fmt.Sprintf("At most %d other fault values that name this same cause as the files show it, only when `mechanism` is a fault; never `%s` or `%s`.",
	MaxMechanismAlternates, MechNoFault, MechUndetermined)

type MechanismMatched string

const (
	MechanismMatchedUnknown   MechanismMatched = ""
	MechanismMatchedPrimary   MechanismMatched = "primary"
	MechanismMatchedAlternate MechanismMatched = "alternate"
)

func AllMechanismMatched() []MechanismMatched {
	return []MechanismMatched{MechanismMatchedUnknown, MechanismMatchedPrimary, MechanismMatchedAlternate}
}

func (k Key) validateMechanismAlternates() error {
	if len(k.MechanismAlternates) == 0 {
		return nil
	}
	if !k.Kind.GradesMechanism() || !IsFault(k.Mechanism) {
		return fmt.Errorf("mechanism alternates belong to a key whose cause is a fault graded on its mechanism")
	}
	if err := ValidateMechanismAlternates(k.MechanismAlternates, k.Mechanism); err != nil {
		if len(k.MechanismAlternates) > MaxMechanismAlternates {
			return fmt.Errorf("key has %w", err)
		}
		return err
	}
	return nil
}

func ValidateMechanismAlternates(alts []Mechanism, primary Mechanism) error {
	if len(alts) > MaxMechanismAlternates {
		return fmt.Errorf("%d mechanism alternates, limit %d", len(alts), MaxMechanismAlternates)
	}
	for i, m := range alts {
		switch {
		case !IsFault(m):
			return fmt.Errorf("mechanism_alternates[%d] %q is not a fault", i, clip(string(m), 64))
		case m == primary || slices.Index(alts, m) != i:
			return fmt.Errorf("mechanism_alternates[%d] repeats a mechanism the key names", i)
		}
	}
	return nil
}

type AlternateNames struct {
	Mechanism    Mechanism  `json:"mechanism"`
	MustName     []string   `json:"must_name"`
	MustAlsoName [][]string `json:"must_also_name,omitempty"`
}

func (a AlternateNames) Groups() [][]string {
	return append([][]string{a.MustName}, a.MustAlsoName...)
}

func (k Key) validateAlternateNames() error {
	if len(k.MechanismAlternateNames) == 0 {
		return nil
	}
	if len(k.MustName) == 0 {
		return errors.New("mechanism_alternate_names lists an alternate's names on a key whose must_name lists none")
	}
	seen := map[Mechanism]bool{}
	for i, a := range k.MechanismAlternateNames {
		switch {
		case !slices.Contains(k.MechanismAlternates, a.Mechanism):
			return fmt.Errorf("mechanism_alternate_names[%d] names %q, which is no mechanism alternate of the key", i, clip(string(a.Mechanism), 64))
		case seen[a.Mechanism]:
			return fmt.Errorf("mechanism_alternate_names[%d] repeats an alternate", i)
		}
		seen[a.Mechanism] = true
		if err := ValidateMustNames(a.Groups()); err != nil {
			return fmt.Errorf("mechanism_alternate_names[%d]: %w", i, err)
		}
	}
	return nil
}

func (k Key) EveryMustName() []string {
	all := slices.Concat(k.MustNameGroups()...)
	for _, a := range k.MechanismAlternateNames {
		all = append(all, slices.Concat(a.Groups()...)...)
	}
	out, seen := all[:0:0], map[string]bool{}
	for _, n := range all {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func (k Key) mechanismMatch(m Mechanism) (MechanismMatched, bool) {
	return k.primary().mechanismMatch(m)
}
