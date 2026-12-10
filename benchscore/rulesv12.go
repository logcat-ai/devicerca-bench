// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
)

type pidNames map[string]string

const pidName = "`?" + `([A-Za-z_$@./][\w$@./:+-]*)` + "`?"

var pidTies = []struct {
	re       *regexp.Regexp
	pidFirst bool
	shaped   bool
}{
	{regexp.MustCompile(`(?:^|[\s(\[>|*'"])` + pidName + `\s*\(\s*(?i:pid)\s*[:=]?\s*(\d+)\s*\)`), false, true},
	{regexp.MustCompile(`(?i:\b(?:pid|process))\s*[:=]?\s*(\d+)\s*\(\s*` + pidName + `\s*[,)]`), true, false},
	{regexp.MustCompile(`(?i:\bpid)\s*[:=]?\s*(\d+)\s*(?:→|->|=>)\s*` + pidName), true, false},
	{regexp.MustCompile(`(?i:\bprocess):\s*` + pidName + `\s*,\s*(?i:pid):\s*(\d+)\b`), false, false},
}

func nameShaped(name string) bool {
	return strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) }) ||
		strings.ContainsFunc(name, unicode.IsUpper) && strings.ContainsFunc(name, unicode.IsLower)
}

func pidNamesOf(report []byte) pidNames {
	text := string(report)
	tied := map[string][]string{}
	for _, t := range pidTies {
		for _, m := range t.re.FindAllStringSubmatch(text, -1) {
			name, pid := m[1], m[2]
			if t.pidFirst {
				name, pid = m[2], m[1]
			}
			name = strings.TrimRight(name, ".:-")
			if holdsNoLetter(name) || len(name) > MaxLocusCoordinateBytes || t.shaped && !nameShaped(name) {
				continue
			}
			tied[pid] = append(tied[pid], name)
		}
	}
	out := pidNames{}
	for pid, names := range tied {
		one := true
		for i := range names {
			for _, other := range names[i+1:] {
				one = one && sameIdent(ident{name: names[i]}, ident{name: other})
			}
		}
		if one {
			out[pid] = names[0]
		}
	}
	return out
}

func (p places) namedPid(member []string, i int, s statedLevel) statedLevel {
	if len(p.pids) == 0 || s.alias != "" || !decimalIdentifier.MatchString(s.value) {
		return s
	}
	if spec, level, ok := p.shape.levelAt(member, i); ok && spec.PidLevel != "" && level == spec.PidLevel {
		s.alias = p.pids[s.value]
	}
	return s
}

const FinerPlaceLevel = "function"

func finerLine(level string) (byLevels, byWords *regexp.Regexp) {
	if f, ok := finerLines.Load(level); ok {
		pair := f.([2]*regexp.Regexp)
		return pair[0], pair[1]
	}
	l := regexp.QuoteMeta(level)
	pair := [2]*regexp.Regexp{regexp.MustCompile(`\b` + l + `:\s*([^>]*?)\s*>\s*` + FinerPlaceLevel + `:\s*([^>]*)`),
		regexp.MustCompile(FinerPlaceLevel + "\\s+`([^`]+)`,\\s+in\\s+" + l + "\\s+`([^`]+)`")}
	finerLines.Store(level, pair)
	return pair[0], pair[1]
}

var finerLines sync.Map

func finerName(quote, level, value string) string {
	if blank(quote) {
		return ""
	}
	byLevels, byWords := finerLine(level)
	var at, finer string
	if m := byLevels.FindStringSubmatch(quote); m != nil {
		at, finer = m[1], m[2]
	} else if m := byWords.FindStringSubmatch(quote); m != nil {
		at, finer = m[2], "`"+m[1]+"`"
	} else {
		return ""
	}
	at = strings.TrimLeft(at, "`* ")
	if rest, ok := strings.CutPrefix(at, value); !ok || rest != "" && !strings.ContainsAny(rest[:1], " `(,") {
		return ""
	}
	finer = strings.TrimSpace(finer)
	var name, rest string
	if quoted, ok := strings.CutPrefix(finer, "`"); ok {
		name, _, _ = strings.Cut(quoted, "`")
	} else if m := finerHead.FindString(finer); m != "" {
		name, rest = m, strings.TrimSpace(finer[len(m):])
	}
	name = trailingParameters.ReplaceAllString(name, "$1")
	if name == "" || holdsNoLetter(name) || strings.ContainsFunc(name, unicode.IsSpace) || rest != "" && !strings.ContainsAny(rest[:1], "([") {
		return ""
	}
	return name
}

var finerHead = regexp.MustCompile(`^[^\s(]+(?:\([^()]*\))?`)

func classesOf(name string) []string {
	var ends []int
	for i := 0; i < len(name); i++ {
		switch {
		case strings.HasPrefix(name[i:], "::"):
			ends = append(ends, i)
			i++
		case strings.ContainsRune(".$/", rune(name[i])):
			ends = append(ends, i)
		}
	}
	var out []string
	start := 0
	for _, end := range ends {
		if seg := name[start:end]; seg != "" {
			out = append(out, seg, name[:end])
		}
		start = end + 1
		if strings.HasPrefix(name[end:], "::") {
			start++
		}
	}
	return out
}

func (p places) finerClass(refs [][]string, place []PlaceLevel, member, names []string, stated map[int]statedLevel) map[int]statedLevel {
	last := len(names) - 1
	spec, level, ok := p.shape.levelAt(member, last)
	if !ok || slices.Contains(spec.Locus, FinerPlaceLevel) {
		return stated
	}
	if s, ok := stated[last]; ok && len(p.holding(refs, last, s)) > 0 {
		return stated
	}
	i := slices.IndexFunc(place, func(l PlaceLevel) bool { return l.Level == level })
	if i < 0 {
		return stated
	}
	classes := classesOf(finerName(place[i].Quote, level, place[i].Value))
	named, by := "", ""
	for _, ref := range refs {
		if len(ref) <= last {
			continue
		}
		for _, c := range classes {
			to, ok := p.spelled(ref[:last], []string{c})
			switch {
			case !ok:
			case named != "" && to != named:
				return stated
			case named == "":
				named, by = to, c
			}
		}
	}
	if named == "" {
		return stated
	}
	out := map[int]statedLevel{}
	for l, s := range stated {
		out[l] = s
	}
	out[last] = statedLevel{value: by}
	return out
}

func logToken(v string) string {
	lead, rest, ok := strings.Cut(v, ":")
	if !ok || strings.HasPrefix(rest, ":") || holdsNoLetter(lead) || holdsNoLetter(rest) || strings.ContainsFunc(lead, unicode.IsSpace) {
		return ""
	}
	return lead
}

func (p places) tokenNames(prefix []string, v string) (string, bool) {
	lead := logToken(v)
	if lead == "" {
		return "", false
	}
	if spec, level, ok := p.shape.levelAt(append(slices.Clone(prefix), ""), len(prefix)); !ok || spec.Closed[level] != nil {
		return "", false
	}
	to, ok := p.spelled(prefix, []string{lead})
	return to, ok && !p.contradicts(prefix, to, identsOf(lead, ""))
}
