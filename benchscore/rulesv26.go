// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
)

func (k Key) unnamedLevels() []string {
	var out []string
	for _, r := range k.everyPlace() {
		if level := r.OutsideLevel(); r.UnnamedOutside() && !slices.Contains(out, level) {
			out = append(out, level)
		}
	}
	return out
}

func (k Key) unnamedUnread(v int) error {
	if v >= unnamedOutsideFrom {
		return nil
	}
	if levels := k.unnamedLevels(); len(levels) > 0 {
		return fmt.Errorf("item %s places a cause outside the device at %s naming no value, which %s do not read: score it under %s or later",
			clip(k.ItemID, 64), levels[0], rulesNamed(v), rulesNamed(unnamedOutsideFrom))
	}
	return nil
}

func (k Key) checkOutsideNaming() error {
	named, unnamed := map[string]bool{}, map[string]bool{}
	for _, r := range k.everyPlace() {
		level := r.OutsideLevel()
		if level == "" {
			continue
		}
		if r.UnnamedOutside() {
			unnamed[level] = true
		} else {
			named[level] = true
		}
		if named[level] && unnamed[level] {
			return fmt.Errorf("the key places something outside the device at %s both naming a value and naming none: name the value at every place there, or at none", level)
		}
	}
	return nil
}
