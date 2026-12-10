// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"regexp"
	"slices"
)

func (p places) fileAt(answer []string, r candidate, refs []candidate) []string {
	if p.rules < fileLevelsFrom || len(answer) < 2 {
		return answer
	}
	for _, j := range p.fileCoordinates(r.coords) {
		above := r.coords[:j]
		for i := 1; i < len(answer); i++ {
			if i != j && fileHome(answer[:i], above, refs) && p.resolve(above, answer[i]) == r.coords[j] {
				return append(slices.Clone(r.coords[:j+1]), answer[i+1:]...)
			}
		}
	}
	return answer
}

func (p places) keyFile(coords []string) bool {
	j := len(coords) - 1
	return slices.ContainsFunc(p.spellingsOf(coords[:j], coords[j]), namedFile.MatchString)
}

var namedFile = regexp.MustCompile(`[/\\]|^[^.\s/\\]+\.[A-Za-z0-9]{1,4}$`)

func fileHome(stated, above []string, refs []candidate) bool {
	if len(stated) == 0 || commonPrefix(stated, above) < min(len(stated), len(above)) {
		return false
	}
	if len(stated) <= len(above) {
		return true
	}
	return slices.ContainsFunc(refs, func(o candidate) bool {
		return o.matched == LocusMatchedReported && len(o.coords) > len(stated) && commonPrefix(stated, o.coords) == len(stated)
	})
}
