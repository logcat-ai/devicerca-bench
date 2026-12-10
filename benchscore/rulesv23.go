// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"slices"
	"strings"
)

func (p places) locateOwned(refs [][]string, ranked []candidate, lists [][]candidate, s StatedCause) []string {
	out := p.locateStoodIn(refs, ranked, lists, s)
	if p.rules < ownElementsFrom {
		return out
	}
	rel, _ := p.matchCanonical(out, ranked)
	if rel == RelationExact {
		return out
	}
	alt, ok := p.elementReading(refs, ranked, s)
	if !ok {
		return out
	}
	if a, _ := p.matchCanonical(alt, ranked); rank(a) > rank(rel) && p.noLower(alt, out, lists) {
		return alt
	}
	return out
}

func (p places) elementReading(refs [][]string, ranked []candidate, s StatedCause) ([]string, bool) {
	report := s.labelledPlace()
	var own [][]string
	for _, c := range ranked {
		if len(c.coords) > 0 && c.matched == LocusMatchedRepaired {
			own = append(own, c.coords)
		}
	}
	all := slices.Concat(refs, p.elsewhere)
	levels, depth := p.reportLevels(report)
	everywhere := func([]string, int) bool { return true }
	deepest := -1
	for i := range report {
		if p.namesWhere(levels[i], all, everywhere) && (deepest < 0 || depth[i] >= depth[deepest]) {
			deepest = i
		}
	}
	if deepest < 0 {
		return nil, false
	}
	l := levels[deepest]
	var hit []string
	for _, o := range own {
		if p.namesCoordinate(l, o, len(o)-1) {
			if hit != nil && !slices.Equal(hit, o) {
				return nil, false
			}
			hit = o
		}
	}
	if hit == nil || !p.selfNamed(hit) && !p.pinnedAbove(s, levels, deepest, hit) {
		return nil, false
	}

	if p.namesWhere(l, all, func(loc []string, j int) bool { return j != len(hit)-1 || commonPrefix(loc, hit) != len(hit) }) {
		return nil, false
	}

	if q := elementQualifier(l.value); q != "" && p.placesElsewhere(p.statedOf(PlaceLevel{Value: q}, true), hit, all) {
		return nil, false
	}
	for i, o := range levels {
		if i != deepest && p.placesElsewhere(o, hit, all) {
			return nil, false
		}
	}
	if p.statesOtherBetween(s, hit, report[deepest], all) {
		return nil, false
	}
	return hit, true
}

func (p places) reportLevels(report []PlaceLevel) (levels []statedLevel, depth []int) {
	member := placeValues(p.shape, report)
	names, _, _ := p.shape.coordinates(member)
	read, from, _ := surfaceReading(p.shape, report)
	levels, depth = make([]statedLevel, len(report)), make([]int, len(report))
	deepest := -1
	for i, l := range report {
		levels[i], depth[i] = p.statedOf(l, true), deepest
		if d := slices.Index(from, l.Level); d >= 0 {
			levels[i], depth[i] = p.statedAt(member, slices.Index(names, read[d].Level), l), d
		} else if l.Level == FinerPlaceLevel {
			depth[i] = len(from)
		}
		deepest = max(deepest, depth[i])
	}
	return levels, depth
}

func (p places) namesCoordinate(s statedLevel, loc []string, j int) bool {
	return !blank(s.value) && p.resolveLevel(loc[:j], s) == loc[j]
}

func (p places) namesWhere(s statedLevel, locs [][]string, at func(loc []string, j int) bool) bool {
	return slices.ContainsFunc(locs, func(loc []string) bool {
		for j := range loc {
			if at(loc, j) && p.namesCoordinate(s, loc, j) {
				return true
			}
		}
		return false
	})
}

func (p places) placesElsewhere(s statedLevel, hit []string, locs [][]string) bool {
	return p.namesWhere(s, locs, func(loc []string, j int) bool { return commonPrefix(loc, hit) <= j })
}

func elementQualifier(v string) string {
	v = strings.TrimSpace(v)
	q := ""
	if _, inside, ok := splitParenthetical(v); ok {
		q = inside
	} else if i := strings.LastIndexAny(v, qualifiers); i > 0 {
		q = v[:i]
	}
	return strings.Trim(strings.NewReplacer("/", ".", `\`, ".").Replace(strings.TrimSpace(q)), qualifiers)
}

func (p places) statesOtherBetween(s StatedCause, at []string, element PlaceLevel, locs [][]string) bool {
	_, _, stated, ok := p.statedIn(s.Place)
	if !ok {
		return false
	}
	for i, st := range stated {
		if i == p.coarsestCoordinate() || i >= len(at)-1 || st.value == element.Value || blank(st.value) {
			continue
		}
		if p.namesCoordinate(st, at, i) {
			continue
		}
		if strings.ContainsAny(strings.TrimRight(st.value, `/\`), `/\`) && !strings.ContainsAny(at[i], `/\`) || p.codebaseBeside(s, st, i, at, locs) {
			continue
		}
		return true
	}
	return false
}

func (p places) selfNamed(at []string) bool {
	spec, level, ok := p.shape.levelAt(at, len(at)-1)
	if !ok {
		return false
	}
	_, own := spec.OwnNamespace[level]
	return own
}
