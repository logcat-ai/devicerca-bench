// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var sourcePosition = regexp.MustCompile(`(?i)(?::\d+(?::\d+)?|\s*\((?:[^()\s]+:\d+(?::\d+)?|line\s+\d+)\)|,?\s+(?:at\s+)?line\s+\d+)$`)

var positioned = regexp.MustCompile(`^(?:[^\s:]*[^./\\\s:]\.[A-Za-z0-9]{1,8}|(?:[\p{L}_$][\w$-]*|<\w+>)(?:[.#](?:[\p{L}_$][\w$-]*|<\w+>))*)$`)

func positionless(v string) string {
	m := sourcePosition.FindStringIndex(v)
	if m == nil {
		return ""
	}
	rest := strings.TrimSpace(v[:m[0]])
	if holdsNoLetter(rest) || !positioned.MatchString(rest) {
		return ""
	}
	return rest
}

func holdsNoLetter(s string) bool {
	return !strings.ContainsFunc(s, unicode.IsLetter)
}

var fileName = regexp.MustCompile(`[/\\]|[^./\\]\.[A-Za-z0-9]{1,8}$`)

func (p places) setAside(refs [][]string, stated map[int]statedLevel) map[int]statedLevel {
	labels := slices.Sorted(maps.Keys(stated))
	if len(labels) < 2 {
		return stated
	}
	coords := make([]string, labels[len(labels)-1]+1)
	for l, s := range stated {
		coords[l] = s.value
	}
	var drop []int
	for _, i := range labels[:len(labels)-1] {
		s := stated[i]
		spec, level, ok := p.shape.levelAt(coords, i)
		if !ok || len(p.holding(refs, i, s)) > 0 {
			continue
		}
		next, hasNext := stated[i+1]
		switch {
		case level == spec.FileLevel:
			if spec.FileIsCapture && !p.shape.IsBundle() && !fileName.MatchString(cmp.Or(s.bare, s.value)) {
				drop = append(drop, i)
			}
		case level != spec.Locus[0] && hasNext && restatesQualifier(s.value, next) &&
			nestsAt(p.holding(refs, i+1, next), i, s.value, slices.Contains(spec.Nests, level)) && !p.refusedAt(refs, i, s):
			drop = append(drop, i)
		}
	}
	if len(drop) == 0 {
		return stated
	}
	out := map[int]statedLevel{}
	for l, s := range stated {
		if !slices.Contains(drop, l) {
			out[l] = s
		}
	}
	return out
}

func (p places) refusedAt(refs [][]string, i int, s statedLevel) bool {
	return slices.ContainsFunc(refs, func(ref []string) bool {
		if len(ref) <= i {
			return false
		}
		to, ok := p.names(ref[:i], s)
		return ok && p.qualifiedApart(ref[:i], s, to)
	})
}

func (p places) holding(refs [][]string, i int, s statedLevel) [][]string {
	return slices.DeleteFunc(slices.Clone(refs), func(ref []string) bool { return len(ref) <= i || p.resolveLevel(ref[:i], s) != ref[i] })
}

func restatesQualifier(middle string, next statedLevel) bool {
	return extends(aliasForm(cmp.Or(next.bare, next.value)), aliasForm(middle))
}

func nestsAt(refs [][]string, i int, v string, under bool) bool {
	fv := aliasForm(v)
	return slices.ContainsFunc(refs, func(ref []string) bool { return len(ref) > i && nests(fv, aliasForm(ref[i]), under) })
}

func nests(a, b string, under bool) bool {
	return b != "" && (a == b || qualifies(a, b) || qualifies(b, a) || under && extends(a, b))
}

func extends(a, b string) bool {
	return b != "" && len(a) > len(b)+1 && strings.HasPrefix(a, b) && strings.ContainsRune(qualifiers, rune(a[len(b)]))
}

func (p places) levelOf(prefix []string) (SurfaceSpec, string, bool) {
	return p.shape.levelAt(append(slices.Clone(prefix), ""), len(prefix))
}

func (p places) refusesQualifier(prefix []string) (own []string, ok bool) {
	spec, level, ok := p.levelOf(prefix)
	if !ok || level == spec.Locus[0] || level == spec.FileLevel {
		return nil, false
	}
	return spec.OwnNamespace[level], true
}

func (p places) qualifiedApart(prefix []string, s statedLevel, to string) bool {
	own, ok := p.refusesQualifier(prefix)
	if !ok {
		return false
	}
	var quals []string
	for _, v := range []string{s.value, s.bare} {
		if v == "" {
			continue
		}
		if p.paths && p.installPath(prefix, v, to) {
			return false
		}
		fv := aliasForm(v)
		for _, sp := range p.spellingsOf(prefix, to) {
			switch fs := aliasForm(identOf(sp).name); {
			case fv == fs:
				return false
			case qualifies(fv, fs) && slices.ContainsFunc(own, func(j string) bool { return strings.HasSuffix(fv[:len(fv)-len(fs)], j) }):
				return false
			case qualifies(fv, fs):
				quals = append(quals, strings.Trim(fv[:len(fv)-len(fs)], qualifiers))
			}
		}
	}
	return len(quals) > 0 && !slices.ContainsFunc(quals, func(q string) bool { return p.qualifierWithin(prefix, q) })
}

func (p places) qualifierWithin(prefix []string, q string) bool {
	for j := range prefix {
		for _, sp := range p.spellingsOf(prefix[:j], prefix[j]) {
			fs := aliasForm(sp)
			switch {
			case fs == "":
			case q == fs || qualifies(fs, q) || qualifies(q, fs):
				return true
			case extends(q, fs) && (p.nestsAfter(prefix[:j]) || holdsNoLetter(q[len(fs):]) || p.qualifierWithin(prefix, strings.Trim(q[len(fs):], qualifiers))):
				return true
			}
		}
	}
	return false
}

func (p places) nestsAfter(prefix []string) bool {
	spec, level, ok := p.levelOf(prefix)
	return ok && slices.Contains(spec.Nests, level)
}

func (p places) spellingsOf(prefix []string, c string) []string {
	at, out := fmt.Sprintf("%q", prefix), []string{c}
	for _, e := range p.entries {
		if e.prefix == at && e.canonical == c {
			out = append(out, e.spelling)
		}
	}
	return out
}
