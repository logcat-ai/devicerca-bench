// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"net"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxEntries = 2

const (
	maxFormParts    = 8
	maxFormSegments = 32
)

const flowLevel = "flow"

var positionTail = regexp.MustCompile(`(?i)(?:` +
	`:L?\d+(?:\s*[-–]\s*L?\d+)?(?::\d+)?` +
	`|#L\d+(?:-L?\d+)?` +
	`|,?\s+(?:at\s+)?lines?\s+\d+(?:\s*[-–]\s*\d+)?` +
	`|\s*\((?:lines?\s+|l\.\s*)\d+(?:\s*[-–]\s*\d+)?\)` +
	`|\s*\(pid\s*[:=]?\s*\d+\)` +
	`|\+0x[0-9a-f]+(?:/0x[0-9a-f]+)?` +
	`|\+\d+` +
	`)$`)

var bracketed = regexp.MustCompile(`^(?:\[([^\[\]]+)\]|<([^<>/][^<>]*?)/?>)$`)

var jvmSourceFile = regexp.MustCompile(`^([A-Z][\w$]*)\.(?:java|kt|kts|scala|groovy)$`)

var jvmSymbol = regexp.MustCompile(`^[\p{L}_$][\w$]*(?:\.(?:[\p{L}_$][\w$]*|<c?init>))+$|^[\p{L}_][\w]*\$[\w$]+(?:\.[\p{L}_$<][\w$<>]*)?$`)

var cppSymbol = regexp.MustCompile(`^~?[\p{L}_][\w]*(?:::~?[\p{L}_][\w]*)+$`)

var syntheticMethods = []string{"invoke", "invokeSuspend", "run", "call", "accept", "apply", "get", "onChanged", "emit", "handleMessage"}

var codeCoordinates = []string{"component", "behaviour"}

type formKey struct {
	value          string
	code, endpoint bool
	path           bool
}

func formStem(v string) string {
	c := strings.Trim(strings.TrimSpace(v), "`'\"")
	c = withoutPosition(c, func(rest string) bool { return positioned.MatchString(rest) || cppSymbol.MatchString(rest) })
	if m := bracketed.FindStringSubmatch(c); m != nil {
		c = strings.TrimSpace(m[1] + m[2])
	}
	return c
}

func valueForms(v string, code, path, endpoint bool) []string {
	var out []string
	add := func(f string) {
		if f = strings.TrimSpace(f); f != "" && f != v && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	if endpoint {
		if h := EndpointHost(withoutParenthetical(strings.Trim(strings.TrimSpace(v), "`'\""))); h != "" {
			add(h)
		}
		return out
	}
	c := formStem(v)
	add(c)
	if (code || path) && strings.ContainsAny(c, `/\`) {
		segs := strings.FieldsFunc(c, func(r rune) bool { return r == '/' || r == '\\' })
		if len(segs) == 0 {
			return out
		}
		segs = segs[max(0, len(segs)-maxFormSegments):]
		for i := range segs {
			if i > 0 && segs[i] != "..." && segs[i] != "…" {
				add(strings.Join(segs[i:], "/"))
			}
		}
		c = segs[len(segs)-1]
	}
	if !code {
		return out
	}
	if m := jvmSourceFile.FindStringSubmatch(c); m != nil {
		add(m[1])
		return out
	}
	forms := jvmForms
	if cppSymbol.MatchString(c) {
		forms = cppForms
	} else if !jvmSymbol.MatchString(c) {
		return out
	}
	for _, f := range forms(c) {
		add(f)
	}
	return out
}

func withoutPosition(v string, named func(rest string) bool) string {
	for range 3 {
		next := strings.TrimSpace(trailingParameters.ReplaceAllString(positionTail.ReplaceAllString(v, ""), "$1"))
		if next == v || next == "" || holdsNoLetter(next) || !named(next) {
			break
		}
		v = next
	}
	return v
}

func documentWithoutPosition(v int, doc string) string {
	if v < valueFormsFrom {
		return doc
	}
	return withoutPosition(doc, func(string) bool { return true })
}

func upperInitial(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsUpper(r)
}

func jvmForms(c string) []string {
	segs := strings.Split(c, ".")
	u := slices.IndexFunc(segs, upperInitial)
	if u < 0 {
		return nil
	}
	pkg, rest := segs[:u], segs[u:]
	method := ""
	if last := rest[len(rest)-1]; len(rest) > 1 && !upperInitial(last) {
		method, rest = last, rest[:len(rest)-1]
	}
	chain := strings.Join(rest, ".")
	var parts []string
	source := ""
	for _, seg := range rest {
		for i, part := range strings.Split(seg, "$") {
			switch {
			case part == "" || isCompiledPart(part):
			case i > 0 && !upperInitial(part):
				if source == "" {
					source = part
				}
			default:
				if len(parts) == 0 || source == "" {
					parts = append(parts, part)
				}
			}
		}
	}
	switch {
	case strings.HasPrefix(method, "lambda$"):
		if name := strings.Split(method, "$"); len(name) > 1 && name[1] != "" {
			source, method = name[1], ""
		}
	case slices.Contains(syntheticMethods, method) && (source != "" || strings.Contains(chain, "$")), strings.HasPrefix(method, "access$"):
		method = ""
	}
	if len(parts) == 0 || len(parts) > maxFormParts {
		return nil
	}
	var out []string
	if len(pkg) > 0 {
		out = append(out, strings.Join(pkg, ".")+"."+chain)
	}
	if method != "" {
		out = append(out, chain+"."+method)
	}
	out = append(out, chain)
	outer := strings.Join(parts, "$")
	if method != "" && outer != chain {
		out = append(out, outer+"."+method)
	}
	if source != "" {
		out = append(out, outer+"."+source)
	}
	for i := len(parts); i >= 1; i-- {
		out = append(out, strings.Join(parts[:i], "$"))
	}
	return out
}

func isCompiledPart(part string) bool {
	return isDecimal(part) || strings.HasPrefix(part, "lambda") || strings.HasPrefix(part, "ExternalSynthetic")
}

func cppForms(c string) []string {
	parts := strings.Split(c, "::")
	u := slices.IndexFunc(parts, func(s string) bool { return upperInitial(strings.TrimPrefix(s, "~")) })
	if u < 0 || len(parts)-u > maxFormParts {
		return nil
	}
	rest := parts[u:]
	var out []string
	for i := len(rest); i >= 1; i-- {
		out = append(out, strings.Join(rest[:i], "::"))
	}
	return out
}

func (p places) formNames(prefix []string, s statedLevel) (string, bool) {
	if p.rules < valueFormsFrom || blank(s.value) {
		return "", false
	}
	spec, level, _ := p.levelOf(prefix)
	_, own := spec.OwnNamespace[level]
	key := formKey{value: s.value, code: own && slices.Contains(codeCoordinates, level), endpoint: level == EndpointLevel}
	key.path = key.code || level == spec.FileLevel || slices.Contains(reportFileLevels, s.label)
	var read *formRead
	for _, f := range p.formsOf(key) {
		form := statedLevel{value: f, alias: s.alias, label: s.label}
		to, ok := p.namesWhole(prefix, form)
		if !ok || p.trims && p.qualifiedApart(prefix, form, to) || !p.keepsStatedPrefix(prefix, s.value, to) {
			continue
		}
		if read == nil {
			_, stated := p.nameAndQualifier(s.value)
			read = &formRead{at: fmt.Sprintf("%q", prefix), stated: stated}
		}
		if p.formResolves(prefix, *read, key, f, to) {
			return to, true
		}
	}
	return "", false
}

type formRead struct {
	at     string
	stated []string
}

func (p places) formResolves(prefix []string, read formRead, key formKey, f, to string) bool {
	if key.endpoint {
		return true
	}
	own := p.qualifiersOf(prefix, to)
	if len(read.stated) > 0 && len(own) > 0 && !endsInAny(read.stated, own) {
		return false
	}
	var toStems []string
	for _, sp := range p.spellingsOf(prefix, to) {
		name, _ := p.nameAndQualifier(sp)
		toStems = append(toStems, name)
	}
	for _, e := range p.entries {
		if e.prefix != read.at || e.canonical == to {
			continue
		}
		name, eq := p.nameAndQualifier(e.spelling)
		forms := p.formsOf(formKey{value: name, code: key.code, path: key.path})
		element := elementName(name)

		if (len(eq) == 0 || endsInAny(eq, own)) && slices.ContainsFunc(forms, func(o string) bool { return o != element && slices.Contains(toStems, o) }) {
			continue
		}
		if !strings.EqualFold(name, f) && !slices.ContainsFunc(forms, func(o string) bool { return strings.EqualFold(o, f) }) {
			continue
		}
		other := p.qualifiersOf(prefix, e.canonical)
		if len(read.stated) == 0 || len(other) == 0 || endsInAny(read.stated, other) {
			return false
		}
	}
	return true
}

func elementName(stem string) string {
	if strings.ContainsAny(stem, `/\`) {
		return lastSegment(stem)
	}
	ns := statedNamespace(stem)
	if ns == "" {
		return stem
	}
	if cppSymbol.MatchString(stem) {
		return stem[len(strings.ReplaceAll(ns, ".", "::"))+len("::"):]
	}
	return stem[len(ns)+1:]
}

func (p places) formsOf(k formKey) []string {
	if forms, ok := p.formCache[k]; ok {
		return forms
	}
	forms := valueForms(k.value, k.code, k.path, k.endpoint)
	if p.formCache != nil {
		p.formCache[k] = forms
	}
	return forms
}

func (p places) qualifiersOf(prefix []string, to string) [][]string {
	var out [][]string
	for _, sp := range p.spellingsOf(prefix, to) {
		if _, q := p.nameAndQualifier(sp); len(q) > 0 && !slices.ContainsFunc(out, func(o []string) bool { return slices.Equal(o, q) }) {
			out = append(out, q)
		}
	}
	return out
}

type nameSplit struct {
	name      string
	qualifier []string
}

func (p places) nameAndQualifier(v string) (string, []string) {
	if s, ok := p.splitCache[v]; ok {
		return s.name, s.qualifier
	}
	name, q := nameAndQualifier(v)
	if p.splitCache != nil {
		p.splitCache[v] = nameSplit{name, q}
	}
	return name, q
}

func nameAndQualifier(v string) (string, []string) {
	stem := formStem(v)
	if name, inside, ok := splitParenthetical(stem); ok {
		return name, qualifierSegments(inside)
	}
	return stem, qualifierOf(stem)
}

func qualifierOf(v string) []string {
	stem := strings.ReplaceAll(v, `\`, "/")
	if i := strings.LastIndex(stem, "/"); i >= 0 {
		return qualifierSegments(pastElision(stem[:i]))
	}
	return qualifierSegments(statedNamespace(stem))
}

func qualifierSegments(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r == '.' || r == '/' || r == '\\' || r == ':' })
}

func pastElision(dirs string) string {
	for _, elided := range []string{"...", "…"} {
		if i := strings.LastIndex(dirs, elided); i >= 0 {
			dirs = dirs[i+len(elided):]
		}
	}
	return dirs
}

func endsInAny(q []string, quals [][]string) bool {
	return slices.ContainsFunc(quals, func(o []string) bool { return len(o) <= len(q) && slices.Equal(q[len(q)-len(o):], o) })
}

func (p places) keepsStatedPrefix(prefix []string, v, to string) bool {
	stem := strings.TrimPrefix(strings.ReplaceAll(formStem(v), `\`, "/"), "/")
	if strings.Contains(stem, "/") {
		var pathy []string
		for _, sp := range p.spellingsOf(prefix, to) {
			if strings.ContainsAny(sp, `/\`) {
				pathy = append(pathy, sp)
			}
		}
		if len(pathy) > 0 {
			return slices.ContainsFunc(pathy, func(sp string) bool { return documentStated(stem, sp) })
		}
		dirs := pastElision(stem[:strings.LastIndex(stem, "/")])
		return strings.Trim(dirs, "/.…") == "" || p.packageWithin(prefix, to, dirs)
	}
	q := statedNamespace(stem)
	return q == "" || p.packageWithin(prefix, to, q)
}

func statedNamespace(c string) string {
	sep := "."
	if cppSymbol.MatchString(c) {
		sep = "::"
	} else if !jvmSymbol.MatchString(c) {
		return ""
	}
	parts := strings.Split(c, sep)
	u := slices.IndexFunc(parts, func(s string) bool { return upperInitial(strings.TrimPrefix(s, "~")) })
	if u <= 0 {
		return ""
	}
	return strings.Join(parts[:u], ".")
}

func (p places) packageWithin(prefix []string, to, q string) bool {
	qs := qualifierSegments(q)
	var pkgs [][]string
	for j := range prefix {
		for _, sp := range p.spellingsOf(prefix[:j], prefix[j]) {
			pkgs = append(pkgs, qualifierSegments(sp))
		}
	}
	pkgs = append(pkgs, p.qualifiersOf(prefix, to)...)
	return slices.ContainsFunc(pkgs, func(ps []string) bool {
		if len(qs) >= 2 && len(qs) < len(ps) && slices.Equal(ps[:len(qs)], qs) {
			return true
		}
		for i := 0; len(ps) > 0 && i+len(ps) <= len(qs); i++ {
			if slices.Equal(qs[i:i+len(ps)], ps) {
				return true
			}
		}
		return false
	})
}

func (p places) pinnedAbove(s StatedCause, levels []statedLevel, at int, hit []string) bool {
	if p.rules < valueFormsFrom || len(hit) < 2 {
		return false
	}
	named := func(j int) bool {
		spellings := p.spellingsOf(hit[:j], hit[j])
		for i, l := range levels {
			if i != at && p.namesCoordinate(l, hit, j) && slices.ContainsFunc(spellings, func(sp string) bool { return pathEndsWith(l.value, sp) }) {
				return true
			}
		}
		return false
	}
	if !named(len(hit) - 2) {
		return false
	}
	for j := range len(hit) - 1 {
		if spec, level, ok := p.shape.levelAt(hit, j); ok && level == spec.FileLevel && !spec.FileIsCapture && !named(j) {
			return false
		}
	}
	_, _, stated, ok := p.statedIn(s.Place)
	if !ok {
		return false
	}
	for i, st := range stated {
		if i < len(hit) && st.value != levels[at].value && !p.namesCoordinate(st, hit, i) {
			return false
		}
	}
	return true
}

func pathEndsWith(stated, keyed string) bool {
	return !strings.ContainsAny(keyed, `/\`) || documentStated(formStem(stated), keyed)
}

var packageShaped = regexp.MustCompile(`^[a-z][a-z0-9_]*(?:\.[a-z0-9_]+)*$`)

var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

func (p places) foreignLevel(s statedLevel, i int, locs [][]string) bool {
	if p.rules < entriesFrom || blank(s.value) || p.namesWhere(s, locs, func([]string, int) bool { return true }) {
		return false
	}
	v := strings.TrimRight(strings.TrimSpace(s.value), `/\`)
	if strings.ContainsAny(v, `/\`) {
		v = lastSegment(v)
	} else if packageShaped.MatchString(v) {
		return false
	}
	words := strings.FieldsFunc(camelBoundary.ReplaceAllString(v, "$1 $2"), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	joined := strings.ToLower(strings.Join(words, ""))
	names := func(pkg string) bool {
		if p.rules >= segmentRunsFrom {
			return segmentRun(pkg, joined)
		}
		return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(pkg, strings.ToLower(w)) })
	}
	pkgs, ok := p.keyPackagesAt(i, locs)
	return ok && len(words) > 0 && !slices.ContainsFunc(pkgs, func(pkg string) bool { return !names(pkg) })
}

func (p places) keyPackagesAt(i int, locs [][]string) (pkgs []string, ok bool) {
	for _, loc := range locs {
		if i >= len(loc) {
			continue
		}
		if spec, level, at := p.shape.levelAt(loc, i); !at || !slices.Contains(spec.Nests, level) || !packageShaped.MatchString(loc[i]) {
			return nil, false
		}
		pkgs = append(pkgs, loc[i])
	}
	return pkgs, len(pkgs) > 0
}

func segmentRun(pkg, joined string) bool {
	segs := strings.Split(pkg, ".")
	for i := range segs {
		run := ""
		for _, s := range segs[i:] {
			run += s
			if run == joined {
				return true
			}
			if len(run) >= len(joined) {
				break
			}
		}
	}
	return false
}

func (p places) holds(s StatedCause, got []string, locs [][]string) bool {
	names, _, err := p.shape.coordinates(placeValues(p.shape, s.Place))
	if err != nil {
		return true
	}
	for _, l := range s.Place {
		if i := slices.Index(names, l.Level); i >= 0 && i < len(got) && !blank(l.Value) && !p.namesCoordinate(p.statedOf(l, true), got, i) &&
			!p.codebaseBeside(s, p.statedOf(l, true), i, got, locs) {
			return false
		}
	}
	return true
}

func (p places) readEntries(lists [][]candidate, locs [][]string, plain, locate func(StatedCause) []string) func(StatedCause) []string {
	ranked := slices.Concat(lists...)
	exactOn := func(got []string) int {
		return slices.IndexFunc(lists, func(l []candidate) bool { r, _ := p.matchCanonical(got, l); return r == RelationExact })
	}
	return func(s StatedCause) []string {
		base := plain(s)
		if exactOn(base) >= 0 {
			return base
		}
		if _, most := levelCounts(s.labelledPlace()); most > maxEntries {
			return base
		}
		keeps := func(got []string, at StatedCause) bool { return p.noLower(got, base, lists) && p.holds(at, got, locs) }
		best, at := base, len(lists)
		read := locate(s)
		if i := exactOn(read); i >= 0 && keeps(read, s) {
			best, at = read, i
		}
		if at > 0 {
			for _, alt := range p.placeEntries(locs, s) {
				got := locate(alt)
				if i := exactOn(got); i >= 0 && i < at && keeps(got, alt) {
					if best, at = got, i; at == 0 {
						break
					}
				}
			}
		}
		if at == len(lists) {
			r, _ := p.matchCanonical(read, ranked)
			if b, _ := p.matchCanonical(base, ranked); rank(r) > rank(b) && keeps(read, s) {
				return read
			}
		}
		return best
	}
}

func (p places) placeEntries(locs [][]string, s StatedCause) []StatedCause {
	report := s.labelledPlace()
	counts, most := levelCounts(report)
	if len(report) == 0 || most > maxEntries {
		return nil
	}
	entries := [][]PlaceLevel{report}
	if most == maxEntries {
		entries = nil
		for k := range maxEntries {
			seen := map[string]int{}
			var e, own, once, other []PlaceLevel
			for _, l := range report {
				switch {
				case counts[l.Level] == maxEntries && seen[l.Level] == k:
					e, own = append(e, l), append(own, l)
				case counts[l.Level] == maxEntries:
					other = append(other, l)
				case l.Level == MemberLevel || l.Level == "process":
					e, own = append(e, l), append(own, l)
				default:
					e, once = append(e, l), append(once, l)
				}
				seen[l.Level]++
			}
			entries = append(entries, e)
			if len(own) < len(e) && p.eachSharesForm(once, other) {
				entries = append(entries, own)
			}
		}
	}
	var hosts []string
	for _, l := range report {
		for _, h := range hostsOf(l) {
			if !slices.Contains(hosts, h) {
				hosts = append(hosts, h)
			}
		}
	}
	var out []StatedCause
	for _, e := range entries {
		if len(entries) > 1 {
			out = append(out, p.asStated(s, e))
		}
		if kept := p.withoutForeign(locs, e); len(kept) < len(e) && len(kept) > 0 {
			out = append(out, p.asStated(s, kept))
		}
		if len(hosts) <= maxEntries {
			for _, a := range p.addressEntries(locs, e) {
				out = append(out, p.asStated(s, a))
			}
		}
	}
	return out
}

func levelCounts(place []PlaceLevel) (map[string]int, int) {
	counts, most := map[string]int{}, 0
	for _, l := range place {
		counts[l.Level]++
		most = max(most, counts[l.Level])
	}
	return counts, most
}

func (p places) eachSharesForm(once, other []PlaceLevel) bool {
	namings := func(l PlaceLevel) []string {
		return append(slices.Clone(p.formsOf(formKey{value: l.Value, code: true, path: true})), strings.TrimSpace(l.Value))
	}
	others := make([][]string, len(other))
	for i, o := range other {
		others[i] = namings(o)
	}
	return !slices.ContainsFunc(once, func(l PlaceLevel) bool {
		mine := namings(l)
		return !slices.ContainsFunc(others, func(theirs []string) bool {
			return slices.ContainsFunc(mine, func(f string) bool { return slices.Contains(theirs, f) })
		})
	})
}

func (p places) asStated(s StatedCause, place []PlaceLevel) StatedCause {
	s.ReportPlace = slices.Clone(place)
	s.Place, _ = AtSurfaceLevels(p.shape, place)
	return s
}

func (p places) withoutForeign(locs [][]string, place []PlaceLevel) []PlaceLevel {
	member := placeValues(p.shape, place)
	names, _, err := p.shape.coordinates(member)
	if err != nil {
		return place
	}
	read, from, _ := surfaceReading(p.shape, place)
	var out []PlaceLevel
	for i, l := range place {
		if i == len(place)-1 || l.Level == MemberLevel {
			out = append(out, l)
			continue
		}
		at := -1
		if j := slices.Index(from, l.Level); j >= 0 {
			at = slices.Index(names, read[j].Level)
		}
		switch {
		case at >= 0 && p.foreignLevel(p.statedOf(l, true), at, locs):
		case at < 0 && !slices.Contains(GenericLevels(), l.Level) && !slices.Contains(reportFileLevels, l.Level) &&
			!slices.Contains(configLevelsBelowDocument, l.Level) && !p.shape.readsLevel(l.Level):
		default:
			out = append(out, l)
		}
	}
	return out
}

func (sh Shape) readsLevel(level string) bool {
	for _, s := range sh.surfacesOf() {
		spec := sh.spec(s)
		if spec.readsOnDevice(level) || spec.readsOutside(level) {
			return true
		}
		for _, ls := range spec.ReportLevels {
			if slices.Contains(ls, level) {
				return true
			}
		}
	}
	return false
}

var addressPattern = regexp.MustCompile(`(?i)[0-9a-f]{2}(?::[0-9a-f]{2}){5}|\d{1,3}(?:\.\d{1,3}){3}|[0-9a-f]{0,4}(?::[0-9a-f]{0,4}){2,7}`)

func addressesIn(value string) []string {
	ident := func(i int) bool {
		if i < 0 || i >= len(value) {
			return false
		}
		c := value[i]
		return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	var ips, macs []string
	for _, m := range addressPattern.FindAllStringIndex(value, -1) {
		s := value[m[0]:m[1]]
		if ident(m[0]-1) || ident(m[1]) {
			continue
		}
		if ip := net.ParseIP(s); ip != nil && !ip.IsUnspecified() {
			if t := ip.String(); !slices.Contains(ips, t) {
				ips = append(ips, t)
			}
		} else if hw, err := net.ParseMAC(s); err == nil {
			if t := hw.String(); !slices.Contains(macs, t) {
				macs = append(macs, t)
			}
		}
	}
	if len(ips) > 0 {
		return ips
	}
	return macs
}

func hostsOf(l PlaceLevel) []string {
	if l.Level == MemberLevel {
		return nil
	}
	hosts := addressesIn(l.Value)
	if h := EndpointHost(withoutParenthetical(l.Value)); l.Level == EndpointLevel && len(hosts) == 0 && h != "" {
		hosts = []string{h}
	}
	return hosts
}

func (p places) addressEntries(locs [][]string, place []PlaceLevel) [][]PlaceLevel {
	if p.rules < entriesFrom || !slices.ContainsFunc(p.shape.surfacesOf(), func(s Surface) bool { return p.shape.spec(s).readsOnDevice(EndpointLevel) }) {
		return nil
	}
	var member []PlaceLevel
	for _, l := range place {
		if l.Level == MemberLevel {
			member = append(member, l)
		}
	}
	if len(place) == len(member)+1 && place[len(place)-1].Level == EndpointLevel {
		return nil
	}
	var out [][]PlaceLevel
	for _, l := range place {
		for _, h := range hostsOf(l) {
			if l.Level == flowLevel && hostsFiner(locs, h) {
				continue
			}
			out = append(out, append(slices.Clone(member), PlaceLevel{Level: EndpointLevel, Value: h, Quote: l.Quote}))
		}
	}
	return out
}

func hostsFiner(locs [][]string, h string) bool {
	return slices.ContainsFunc(locs, func(loc []string) bool {
		i := slices.IndexFunc(loc, func(c string) bool { return strings.EqualFold(c, h) })
		return i >= 0 && i < len(loc)-1
	})
}
