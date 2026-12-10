// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"slices"
	"strings"
	"unicode"
)

var reportFileLevels = []string{SourceFileLevel, ConfigDocumentLevel}

var configLevelsBelowDocument = []string{ConfigSectionLevel, ConfigSettingLevel}

func lastSegment(s string) string { return s[strings.LastIndexAny(s, `/\`)+1:] }

func extensioned(v string) bool { return fileName.MatchString(lastSegment(v)) }

func (p places) fileCoordinates(coords []string) []int {
	last := len(coords) - 1
	var out []int
	if last >= 1 && p.keyFile(coords) {
		out = append(out, last)
	}
	if p.rules < fileAnyLevelFrom {
		return out
	}
	for j := last - 1; j >= 1; j-- {
		if spec, level, ok := p.shape.levelAt(coords, j); ok && level != spec.FileLevel && p.ownFileName(coords[:j+1]) {
			out = append(out, j)
		}
	}
	return out
}

func (p places) ownFileName(coords []string) bool {
	j := len(coords) - 1
	c := coords[j]
	switch {
	case !extensioned(c):
		return false
	case namedFile.MatchString(c):
		return true
	}
	return slices.ContainsFunc(p.spellingsOf(coords[:j], c), func(s string) bool {
		return strings.ContainsAny(s, `/\`) && lastSegment(s) == c
	})
}

func (p places) fileNamed(ranked []candidate, s StatedCause, base []string) ([]string, bool) {
	if p.rules < fileAnyLevelFrom || len(s.ReportPlace) == 0 {
		return nil, false
	}
	_, _, dropped := surfaceReading(p.shape, s.ReportPlace)
	var files []string
	for _, l := range s.ReportPlace {
		v := strings.TrimSpace(l.Value)
		if slices.Contains(reportFileLevels, l.Level) && slices.Contains(dropped, l.Level) && extensioned(v) &&
			!strings.ContainsFunc(v, unicode.IsSpace) && !slices.Contains(files, v) {
			files = append(files, v)
		}
	}
	if len(files) != 1 {
		return nil, false
	}
	finer := p.configLevels(s.ReportPlace, dropped)
	var out []string
	best := RelationWrong
	for _, r := range ranked {
		if rank(r.full) <= rank(best) {
			continue
		}
		for _, j := range p.fileCoordinates(r.coords) {
			if !p.namesFileAt(files[0], r.coords, j, base) {
				continue
			}
			read := slices.Clone(r.coords[:j+1])
			names, _, _ := p.shape.coordinates(r.coords)
			for _, f := range finer {
				if len(read) >= len(names) {
					break
				}
				read = append(read, p.resolve(read, f))
			}
			best, out = r.full, read
			break
		}
	}
	return out, out != nil
}

func (p places) namesFileAt(v string, coords []string, j int, base []string) bool {
	fv := aliasForm(v)
	for _, sp := range p.spellingsOf(coords[:j], coords[j]) {
		joined := aliasForm(strings.Join(append(slices.Clone(coords[:j]), sp), "/"))
		if joined != "" && (fv == joined || qualifies(fv, joined)) {
			return true
		}
	}
	return commonPrefix(base, coords[:j]) == j && p.resolve(coords[:j], v) == coords[j]
}

func (p places) configLevels(report []PlaceLevel, dropped []string) []string {
	var out []string
	for _, level := range configLevelsBelowDocument {
		if !slices.Contains(dropped, level) {
			continue
		}
		for _, l := range report {
			if l.Level != level || blank(l.Value) {
				continue
			}
			v := strings.TrimSpace(l.Value)
			if level == ConfigSettingLevel {
				v = settingIdentity(p.rules, v)
			}
			if v != "" {
				out = append(out, v)
			}
			break
		}
	}
	return out
}

func (p places) configReading(refs [][]string, s StatedCause, member, names []string, moved map[int]statedLevel, last int) ([]string, bool) {
	if p.rules < settingIdentityFrom || len(s.ReportPlace) == 0 {
		return nil, false
	}
	_, _, dropped := surfaceReading(p.shape, s.ReportPlace)
	finer := p.configLevels(s.ReportPlace, dropped)
	if len(finer) == 0 {
		return nil, false
	}
	for _, f := range finer {
		if last+1 >= len(names) {
			break
		}
		last++
		moved = withLevel(moved, last, p.statedOf(PlaceLevel{Value: f}, true))
	}
	return p.locateFrom(refs, s.Place, member, names, moved, s.Absent), true
}

func (p places) deepestReading(refs [][]string, lists [][]candidate, s StatedCause, base []string) ([]string, bool) {
	if p.rules < deepestLevelFrom {
		return nil, false
	}
	member, names, _, moved, last, ok := p.statedRelabeled(refs, s)
	if !ok {
		return nil, false
	}
	f, ok := p.standIn(member, s)
	if !ok {
		return nil, false
	}
	standing := p.statedOf(PlaceLevel{Value: f}, true)
	var alts [][]string
	if last+1 < len(names) {
		alts = append(alts, p.standInAt(refs, s, member, names, moved, last+1, standing))
	}
	if last > p.coarsestCoordinate() {
		alts = append(alts, p.standInAt(refs, s, member, names, moved, last, standing))
	}
	type match struct {
		rel Relation
		at  int
	}
	located := make([]match, len(lists))
	for i, l := range lists {
		located[i].rel, located[i].at = p.bestRef(base, l)
	}
	for _, alt := range alts {
		if slices.Equal(alt, base) {
			continue
		}
		for i, l := range lists {
			b, bi := located[i].rel, located[i].at
			a, ai := p.bestRef(alt, l)
			if matchesFinest(b) && matchesFinest(a) && ai != bi && len(l[ai].coords) >= len(l[bi].coords) && !nestsInCause(l[ai], l[bi]) {
				return alt, true
			}
		}
	}
	return nil, false
}

func configDocument(v int, c configStated, keyed []string) string {
	if v < qualifiedNamesFrom {
		return c.document
	}
	if doc := documentWithoutPosition(v, withoutParenthetical(c.document)); doc != "" {
		return doc
	}
	if f := documentWithoutPosition(v, withoutParenthetical(c.file)); f != "" {
		if i := slices.IndexFunc(keyed, func(k string) bool { return documentStated(f, k) }); i >= 0 {
			return keyed[i]
		}
	}
	return ""
}

func documentStated(file, keyed string) bool {
	norm := func(s string) string { return strings.TrimPrefix(strings.ReplaceAll(s, `\`, "/"), "/") }
	f, k := norm(file), norm(keyed)
	switch {
	case k == "" || f == "":
		return false
	case f == k || strings.HasSuffix(f, "/"+k):
		return true
	}
	return !strings.Contains(k, "/") && lastSegment(f) == k
}

func (p places) qualifiedNames(prefix []string, s statedLevel) (string, bool) {
	whole := strings.TrimSpace(s.value)
	if p.rules < qualifiedNamesFrom || !strings.HasSuffix(whole, ")") {
		return "", false
	}
	if id := identOf(whole); id.name != "" && id.number != "" {
		return "", false
	}
	name, qualifier, ok := splitParenthetical(whole)
	if !ok {
		return "", false
	}
	read := statedLevel{value: name, alias: s.alias}
	if p.trims {
		read.bare = positionless(name)
	}
	if words := strings.Fields(qualifier); len(words) > 0 {
		if n := strings.Trim(words[len(words)-1], "#:"); isNumber(n) {
			read.alias = n
		}
	}
	to, ok := p.namesWhole(prefix, read)
	if !ok {
		return "", false
	}
	if other, named := p.namesWhole(prefix, statedLevel{value: qualifier}); named && other != to {
		return "", false
	}
	return to, true
}

func settingIdentity(v int, setting string) string {
	if v < settingIdentityFrom {
		return settingKey(setting)
	}
	s := strings.TrimSpace(setting)
	tag := strings.HasPrefix(s, "<")
	if tag {
		s = s[1:]
	}
	s = strings.TrimSuffix(strings.TrimSpace(beforeUnquoted(s, '>')), "/")
	cut := len(s)
	for i := 0; i < len(s); i++ {
		if s[i] == '=' && !attributeAt(s, i, tag) {
			cut = i
			break
		}
	}
	return strings.TrimSpace(s[:cut])
}

func beforeUnquoted(s string, c byte) string {
	var quote byte
	for i := 0; i < len(s); i++ {
		switch {
		case quote != 0 && s[i] == quote:
			quote = 0
		case quote == 0 && (s[i] == '"' || s[i] == '\''):
			quote = s[i]
		case quote == 0 && s[i] == c:
			return s[:i]
		}
	}
	return s
}

func attributeAt(s string, i int, inTag bool) bool {
	rest := strings.TrimLeft(s[i+1:], " \t")
	if rest == "" || rest[0] != '"' && rest[0] != '\'' {
		return false
	}
	end := len(strings.TrimRight(s[:i], " \t"))
	start := end
	for start > 0 && isNameByte(s[start-1]) {
		start--
	}
	if start == end || start == 0 || s[start-1] != ' ' && s[start-1] != '\t' {
		return false
	}
	closing := strings.IndexByte(rest[1:], rest[0])
	return closing >= 0 && (inTag || strings.TrimSpace(rest[closing+2:]) != "")
}

func isNameByte(b byte) bool {
	return b == '_' || b == '-' || b == '.' || b == ':' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func (c acceptedCause) notCarried(carried func(Mechanism) bool) bool {
	if carried == nil {
		return false
	}
	for _, m := range append([]Mechanism{c.mechanism}, c.alternates...) {
		if !IsFault(m) || carried(m) {
			return false
		}
	}
	return true
}

func (e Reading) WithKindsCarried(carried func(Mechanism) bool) Reading {
	e.kindsCarried = carried
	return e
}
