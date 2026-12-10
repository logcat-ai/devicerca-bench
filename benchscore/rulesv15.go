// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

func (k Key) gradedLists(v int, p places) [][]candidate {
	var out [][]candidate
	for _, c := range k.acceptedCauses(v) {
		if len(c.repaired.Coordinates) > 0 {
			out = append(out, c.headlineRefs(p))
		}
	}
	for _, f := range k.Further {
		out = append(out, []candidate{{p.canonical(f.Repaired.Coordinates), RelationExact, LocusMatchedRepaired, false}})
	}
	if len(k.Explanation.Coordinates) > 0 {
		out = append(out, []candidate{{p.canonical(k.Explanation.Coordinates), RelationExact, LocusMatchedRepaired, true}})
	}
	return out
}

func matchesFinest(r Relation) bool { return r == RelationExact || r == RelationAdjacent }

func (p places) locateStoodIn(refs [][]string, ranked []candidate, lists [][]candidate, s StatedCause) []string {
	base := p.locate(refs, s.Place, s.Absent)
	located, _ := p.matchCanonical(base, ranked)
	out, best := base, located
	if located != RelationExact {
		if f, ok := p.fileNamed(ranked, s, base); ok {
			if rel, _ := p.matchCanonical(f, ranked); rank(rel) > rank(best) && p.noLower(f, base, lists) {
				out, best = f, rel
			}
		}
	}
	if matchesFinest(located) {
		if best == located {
			if alt, ok := p.deepestReading(refs, lists, s, base); ok {
				return alt
			}
		}
		return out
	}
	for _, alt := range p.v15Readings(refs, s) {
		if rel, _ := p.matchCanonical(alt, ranked); matchesFinest(rel) && rank(rel) > rank(best) && (!p.guardsReadings() || p.noLower(alt, base, lists)) {
			out, best = alt, rel
		}
	}
	return out
}

func (p places) noLower(alt, base []string, lists [][]candidate) bool {
	return !slices.ContainsFunc(lists, func(l []candidate) bool {
		a, _ := p.matchCanonical(alt, l)
		b, _ := p.matchCanonical(base, l)
		return rank(a) < rank(b)
	})
}

func (p places) v15Readings(refs [][]string, s StatedCause) [][]string {
	member, names, stated, moved, last, ok := p.statedRelabeled(refs, s)
	if !ok {
		return nil
	}
	var out [][]string
	if f, ok := p.standIn(member, s); ok {
		standing := p.statedOf(PlaceLevel{Level: FinerPlaceLevel, Value: f}, true)
		if last+1 < len(names) {
			out = append(out, p.standInAt(refs, s, member, names, moved, last+1, standing))
		}
		if p.guardsReadings() && last > p.coarsestCoordinate() {
			if in := p.standInAt(refs, s, member, names, moved, last, standing); !p.dropsKeyCoordinate(refs, moved[last], last, in) {
				out = append(out, in)
			}
		} else if !p.guardsReadings() && (!p.shape.IsBundle() || last > 0) {
			out = append(out, p.standInAt(refs, s, member, names, moved, last, standing))
		}
	}
	if p.shape.foldsAnyWords() {
		words := p
		words.words = true
		out = append(out, words.locate(refs, s.Place, s.Absent))
	}
	for _, split := range p.tagPairs(refs, member, stated) {
		out = append(out, p.locateFrom(refs, s.Place, member, names, p.relabeled(refs, split), s.Absent))
	}
	if r, ok := p.configReading(refs, s, member, names, moved, last); ok {
		out = append(out, r)
	}
	return out
}

func (p places) statedRelabeled(refs [][]string, s StatedCause) (member, names []string, stated, moved map[int]statedLevel, last int, ok bool) {
	member, names, stated, ok = p.statedIn(s.Place)
	if !ok || len(stated) == 0 {
		return nil, nil, nil, nil, 0, false
	}
	moved = p.relabeled(refs, stated)
	return member, names, stated, moved, slices.Max(slices.Collect(maps.Keys(moved))), true
}

func (p places) standInAt(refs [][]string, s StatedCause, member, names []string, moved map[int]statedLevel, at int, standing statedLevel) []string {
	return p.locateFrom(refs, s.Place, member, names, withLevel(moved, at, standing), s.Absent)
}

func (p places) coarsestCoordinate() int {
	if p.shape.IsBundle() {
		return 1
	}
	return 0
}

func (p places) dropsKeyCoordinate(refs [][]string, d statedLevel, i int, read []string) bool {
	return slices.ContainsFunc(refs, func(ref []string) bool {
		return len(ref) > i && p.resolveLevel(ref[:i], d) == ref[i] && !slices.Contains(read, ref[i])
	})
}

func (sh Shape) foldsAnyWords() bool {
	return slices.ContainsFunc(sh.surfacesOf(), func(s Surface) bool { return len(sh.spec(s).FoldsWords) > 0 })
}

func withLevel(stated map[int]statedLevel, i int, s statedLevel) map[int]statedLevel {
	out := maps.Clone(stated)
	out[i] = s
	return out
}

func (p places) specIn(member []string) (SurfaceSpec, bool) {
	if !p.shape.IsBundle() {
		return p.shape.spec(p.shape.Surface), true
	}
	if len(member) == 0 {
		return SurfaceSpec{}, false
	}
	s, err := p.shape.memberSurface(member[0])
	if err != nil {
		return SurfaceSpec{}, false
	}
	return p.shape.spec(s), true
}

func (p places) standIn(member []string, s StatedCause) (string, bool) {
	spec, ok := p.specIn(member)
	if !ok || spec.StandIn == "" || len(s.ReportPlace) == 0 {
		return "", false
	}
	read, from, dropped := surfaceReading(p.shape, s.ReportPlace)
	if !slices.Equal(read, s.Place) || len(from) == 0 || !slices.Contains(dropped, spec.StandIn) ||
		len(spec.StandInFrom) > 0 && !slices.Contains(spec.StandInFrom, from[len(from)-1]) {
		return "", false
	}
	i := slices.IndexFunc(s.ReportPlace, func(l PlaceLevel) bool { return l.Level == spec.StandIn })
	if blank(s.ReportPlace[i].Value) {
		return "", false
	}
	return s.ReportPlace[i].Value, true
}

func wordsForm(v string) string {
	return wordSeparators.ReplaceAllString(strings.ToLower(withoutParenthetical(v)), "_")
}

func dashWordsForm(v string) string {
	return mustNameForm(withoutParenthetical(v))
}

func (p places) wordsOf(v string) string {
	if p.guardsReadings() {
		return dashWordsForm(v)
	}
	return wordsForm(v)
}

func isPhrase(v string) bool {
	v = strings.TrimSpace(v)
	at := separatorRun.FindStringIndex(v)
	if at == nil {
		return false
	}
	r, _ := utf8.DecodeRuneInString(v[at[0]:])
	return unicode.IsSpace(r)
}

func (p places) foldedAt(i int) string {
	if p.folded != nil {
		return p.folded[i]
	}
	return p.wordsOf(p.entries[i].spelling)
}

var (
	trailingParenthetical = regexp.MustCompile(`\s*\([^()]*\)$`)
	wordSeparators        = regexp.MustCompile(`[\s_-]+`)
)

func withoutParenthetical(v string) string {
	return strings.TrimSpace(trailingParenthetical.ReplaceAllString(strings.TrimSpace(v), ""))
}

func splitParenthetical(v string) (name, inside string, ok bool) {
	v = strings.TrimSpace(v)
	name = withoutParenthetical(v)
	if name == "" || name == v {
		return "", "", false
	}
	return name, strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(v[len(name):]), "("), ")"), true
}

func (p places) wordsNames(prefix []string, v string) (string, bool) {
	spec, level, ok := p.shape.levelAt(append(slices.Clone(prefix), ""), len(prefix))
	fv := p.wordsOf(v)
	if !ok || !slices.Contains(spec.FoldsWords, level) || fv == "" {
		return "", false
	}
	parts := !p.guardsReadings() || isPhrase(v)
	at := fmt.Sprintf("%q", prefix)
	found, longest, tied := "", 0, false
	for i, e := range p.entries {
		if e.prefix != at {
			continue
		}
		fs := p.foldedAt(i)
		if fs == "" || fv != fs && !(parts && strings.HasPrefix(fv, fs+"_")) {
			continue
		}
		switch {
		case len(fs) > longest:
			found, longest, tied = e.canonical, len(fs), false
		case len(fs) == longest && e.canonical != found:
			tied = true
		}
	}
	return found, found != "" && !tied
}

var tagPair = regexp.MustCompile(`^\[([^\[\]]+)\]\[([^\[\]]+)\]$`)

func (p places) tagPairs(refs [][]string, member []string, stated map[int]statedLevel) []map[int]statedLevel {
	if spec, ok := p.specIn(member); !ok || !spec.TagPairs {
		return nil
	}
	var out []map[int]statedLevel
	for _, l := range slices.Sorted(maps.Keys(stated)) {
		m := tagPair.FindStringSubmatch(strings.TrimSpace(stated[l].value))
		if m == nil {
			continue
		}
		a, b := statedLevel{value: strings.TrimSpace(m[1])}, statedLevel{value: strings.TrimSpace(m[2])}
		for _, ref := range refs {
			for j := 0; j+1 < len(ref); j++ {
				if p.shape.IsBundle() && j == 0 || p.resolveLevel(ref[:j], a) != ref[j] || p.resolveLevel(ref[:j+1], b) != ref[j+1] ||
					slices.ContainsFunc(slices.Collect(maps.Keys(stated)), func(k int) bool { return k < l && k >= j || k > l && k <= j+1 }) {
					continue
				}
				split := maps.Clone(stated)
				delete(split, l)
				split[j], split[j+1] = a, b
				if !slices.ContainsFunc(out, func(o map[int]statedLevel) bool { return maps.Equal(o, split) }) {
					out = append(out, split)
				}
			}
		}
	}
	return out
}
