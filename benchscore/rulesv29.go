// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"regexp"
	"slices"
	"strings"
)

var resourceReference = regexp.MustCompile(`^@\*?(?:[A-Za-z][\w.]*:)?[a-z][a-z-]*/([A-Za-z_][\w.]*)$`)

func resourceName(v int, setting string) string {
	if v < resourceNamesFrom {
		return ""
	}
	if m := resourceReference.FindStringSubmatch(settingIdentity(v, setting)); m != nil {
		return m[1]
	}
	return ""
}

func (k Key) repairedDocument(v int, doc string) bool {
	return doc != "" && slices.ContainsFunc(k.repairedDocuments(v), func(path string) bool { return documentStated(doc, path) })
}

func (k Key) repairedDocuments(v int) []string {
	if v < repairedDocumentsFrom {
		return nil
	}
	coords := k.Repaired.Coordinates
	from := slices.IndexFunc(coords, func(c string) bool { return strings.ContainsAny(c, `/\`) })
	if from < 0 {
		return nil
	}
	start := from + 1
	if v >= repairedFileFirstFrom {
		start = from
	}
	for j := start; j < len(coords); j++ {
		if extensioned(coords[j]) {
			return []string{strings.Join(coords[from:j+1], "/")}
		}
	}
	return nil
}

func (p places) codebaseBeside(c StatedCause, l statedLevel, i int, got []string, locs [][]string) bool {
	return p.rules >= codebaseLevelsFrom && p.codebaseLevel(l, i, locs) && p.qualifiedElement(c.labelledPlace(), got)
}

func (p places) qualifiedElement(place []PlaceLevel, got []string) bool {
	if len(got) < 2 {
		return false
	}
	el := got[len(got)-1]
	last := func(s string) string { return s[strings.LastIndexAny(s, qualifiers)+1:] }
	return slices.ContainsFunc(place, func(l PlaceLevel) bool {
		v := strings.TrimSpace(l.Value)
		q := elementQualifier(v)
		return q != "" && (last(q) == el || last(v) == el) && p.namesCoordinate(p.statedOf(l, true), got, len(got)-1)
	})
}

func (p places) codebaseLevel(s statedLevel, i int, locs [][]string) bool {
	v := strings.TrimSpace(s.value)
	if v == "" || packageShaped.MatchString(lastSegment(strings.TrimRight(v, `/\`))) || p.namesWhere(s, locs, func([]string, int) bool { return true }) {
		return false
	}
	_, ok := p.keyPackagesAt(i, locs)
	return ok
}
