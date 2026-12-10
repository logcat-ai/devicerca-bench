// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var keyDefects = []struct {
	mechanism Mechanism
	accepts   Accept
	why       string
}{
	{MechNoFault, AcceptOpenChoice, "a choice between faults asserts that one of them is the cause"},
}

func KeyDefect(k Key) error {
	for _, d := range keyDefects {
		if k.Mechanism == d.mechanism && slices.Contains(k.Accepts, d.accepts) {
			return fmt.Errorf("key defect: mechanism %s accepts %s: %s", d.mechanism, d.accepts, d.why)
		}
	}
	return nil
}

func (k Key) validateExplanation(shape Shape) error {
	if len(k.Explanation.Coordinates) == 0 && len(k.Explanation.Spellings) == 0 && k.Explanation.Note == "" {
		return nil
	}
	if k.Mechanism != MechNoFault || !k.Kind.GradesMechanism() {
		return errors.New("an explanation belongs to a no-fault key grading its cause")
	}
	if len(k.Explanation.Coordinates) == 0 {
		return errors.New("explanation names no coordinates")
	}
	return shape.validateLocations("explanation ", k.Explanation, LocusRef{}, nil)
}

func keyDefectsRule() string {
	var out []string
	for _, d := range keyDefects {
		out = append(out, fmt.Sprintf("a `%s` key never accepts `%s`: %s.", d.mechanism, d.accepts, d.why))
	}
	return strings.Join(out, " ")
}

func keyDefectUnder(v int, k Key) error {
	if v < equivalencesFrom {
		return nil
	}
	return KeyDefect(k)
}

func (k Key) placesUnder(r ruling) places {
	p := k.places()
	p.aliased = r.v >= equivalencesFrom && !r.drafts
	p.addresses = r.v >= addressGroupsFrom
	p.trims = r.v >= placeTrimsFrom && r.report
	if r.report && r.v >= pidNamesFrom {
		p.pids = r.pids
	}
	p.finer = r.report && r.v >= finerPlacesFrom
	p.tokens = r.report && r.v >= logTokensFrom
	p.relevels = r.report && r.v >= relevelsFrom
	p.alike = r.report && r.v >= namesAlikeFrom
	p.paths = r.report && r.v >= installPathsFrom
	p.standIns = r.report && r.v >= standInsFrom
	if r.report {
		p.rules = r.v
	}
	if p.rules >= valueFormsFrom {
		p.formCache, p.splitCache = map[formKey][]string{}, map[string]nameSplit{}
	}
	if p.standIns && p.shape.foldsAnyWords() {
		p.folded = make([]string, len(p.entries))
		for i, e := range p.entries {
			p.folded[i] = p.wordsOf(e.spelling)
		}
	}
	return p
}

func (p places) alias(prefix []string, ids []ident) (string, bool) {
	coords := append(slices.Clone(prefix), "")
	spec, level, ok := p.shape.levelAt(coords, len(prefix))
	if !ok || spec.Closed[level] != nil {
		return "", false
	}
	at, found := fmt.Sprintf("%q", prefix), ""
	for _, e := range p.entries {
		if e.prefix != at {
			continue
		}
		if eid := identOf(e.spelling); !slices.ContainsFunc(ids, func(x ident) bool { return p.aliasIdent(x, eid) }) {
			continue
		}
		if found != "" && found != e.canonical {
			return "", false
		}
		found = e.canonical
	}
	return found, found != ""
}

func (p places) contradicts(prefix []string, canonical string, ids []ident) bool {
	if !p.aliased {
		return false
	}
	at := fmt.Sprintf("%q", prefix)
	var names, numbers []string
	for _, e := range p.entries {
		if e.prefix != at || e.canonical != canonical {
			continue
		}
		id := identOf(e.spelling)
		if id.name != "" {
			names = append(names, id.name)
		}
		if id.number != "" {
			numbers = append(numbers, id.number)
		}
	}
	for _, id := range ids {
		if id.name == "" || id.number == "" {
			continue
		}
		if len(numbers) > 0 && !slices.ContainsFunc(numbers, func(n string) bool { return sameNumber(id.number, n) }) ||
			len(names) > 0 && !slices.ContainsFunc(names, func(n string) bool { return sameIdent(ident{name: id.name}, ident{name: n}) }) {
			return true
		}
	}
	return false
}

type ident struct{ name, number string }

func identOf(s string) ident {
	s = strings.TrimSpace(s)

	if !strings.HasSuffix(s, ")") {
		if isNumber(s) {
			return ident{number: s}
		}
		return ident{name: s}
	}
	if m := displayPair.FindStringSubmatch(s); m != nil {
		x, y := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
		switch {
		case isNumber(y) && !isNumber(x):
			return ident{x, y}
		case isNumber(x) && !isNumber(y):
			return ident{y, x}
		}
	}
	if isNumber(s) {
		return ident{number: s}
	}
	return ident{name: s}
}

func identsOf(value, alias string) []ident {
	v := identOf(value)
	if alias == "" {
		return []ident{v}
	}
	a := identOf(alias)
	switch {
	case v.number == "" && a.name == "" && v.name != "" && a.number != "":
		return []ident{{v.name, a.number}}
	case v.name == "" && a.number == "" && v.number != "" && a.name != "":
		return []ident{{a.name, v.number}}
	}
	return []ident{v, a}
}

func sameIdent(a, b ident) bool {
	compared := false
	if a.number != "" && b.number != "" {
		if !sameNumber(a.number, b.number) {
			return false
		}
		compared = true
	}
	if a.name != "" && b.name != "" {
		fa, fb := aliasForm(a.name), aliasForm(b.name)
		if fa == "" || fa != fb && !qualifies(fa, fb) && !qualifies(fb, fa) {
			return false
		}
		compared = true
	}
	return compared
}

func isNumber(s string) bool {
	_, hex := statedHexDigits(s)
	return hex || isDecimal(s)
}

func isDecimal(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

func sameNumber(x, y string) bool {
	dx, hx := statedHexDigits(x)
	dy, hy := statedHexDigits(y)
	if hx && hy {
		return dx == dy
	}
	return strings.EqualFold(x, y)
}

var (
	displayPair = regexp.MustCompile(`^(.+?)\s*\(([^()]+)\)$`)

	decimalIdentifier = regexp.MustCompile(`^[0-9]+$`)

	trailingParameters = regexp.MustCompile("(?:" + parameterList.String() + ")$")

	separatorRun = regexp.MustCompile(`[\s_` + strings.ReplaceAll(dashes, "-", `\-`) + `]+`)
)

const qualifiers = `./\:#$>`

func aliasForm(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, ")") {
		s = trailingParameters.ReplaceAllString(s, "$1")
	}
	s = strings.Trim(strings.ToLower(s), qualifiers)
	lead := len(s) - len(strings.TrimLeft(s, "_"))
	trail := len(s) - len(strings.TrimRight(s, "_"))
	if lead == len(s) {
		return s
	}
	core := s[lead : len(s)-trail]
	if strings.ContainsAny(core, separators) {
		core = separatorRun.ReplaceAllString(core, "-")
	}
	return s[:lead] + strings.Trim(core, "-") + s[len(s)-trail:]
}

const separators = "\t\n\f\r _" + dashes

func qualifies(q, bare string) bool {
	n := len(q) - len(bare)
	return n > 0 && strings.HasSuffix(q, bare) && strings.ContainsRune(qualifiers, rune(q[n-1]))
}

func (p places) locate(refs [][]string, place []PlaceLevel, absent bool) []string {
	member, names, stated, ok := p.statedIn(place)
	if !ok {
		return nil
	}
	return p.locateFrom(refs, place, member, names, p.relabeled(refs, stated), absent)
}

func (p places) statedIn(place []PlaceLevel) (member, names []string, stated map[int]statedLevel, ok bool) {
	member = placeValues(p.shape, place)
	names, _, err := p.shape.coordinates(member)
	if err != nil {
		return nil, nil, nil, false
	}
	stated = map[int]statedLevel{}
	for _, l := range place {
		if i := slices.Index(names, l.Level); i >= 0 {
			stated[i] = p.statedAt(member, i, l)
		}
	}
	return member, names, stated, true
}

func (p places) statedAt(member []string, i int, l PlaceLevel) statedLevel {
	return p.namedPid(member, i, p.statedOf(l, !p.shape.foldsCase(member, i)))
}

func (p places) relabeled(refs [][]string, stated map[int]statedLevel) map[int]statedLevel {
	if moved, ok := p.relabel(refs, stated); ok {
		return moved
	}
	return stated
}

func (p places) locateFrom(refs [][]string, place []PlaceLevel, member, names []string, stated map[int]statedLevel, absent bool) []string {
	if p.trims {
		stated = p.setAside(refs, stated)
	}
	if p.finer {
		stated = p.finerClass(refs, place, member, names, stated)
	}
	last := -1
	for i := range stated {
		last = max(last, i)
	}
	var out []string
	for i := 0; i <= last; i++ {
		if s, ok := stated[i]; ok {
			out = append(out, p.resolveLevel(out, s))
			continue
		}
		spec, level, _ := p.shape.levelAt(append(slices.Clone(out), ""), i)
		fileGap := level != "" && level == spec.FileLevel && (absent || spec.FileIsCapture && !p.shape.IsBundle() && statesFrom(stated, i+1, last))
		if i == 0 && !fileGap {
			break
		}
		v, ok := p.determined(refs, out, stated)
		if !ok && p.alike {
			v, ok = p.namedAlike(refs, out, stated)
		}
		if !ok {
			break
		}
		out = append(out, v)
	}
	if p.alike && last >= 0 && len(out) == last+1 {
		if v, ok := p.namedAlike(refs, out, stated); ok {
			out = append(out, v)
		}
	}
	return out
}

func statesFrom(stated map[int]statedLevel, i, last int) bool {
	for j := i; j <= last; j++ {
		if _, ok := stated[j]; !ok {
			return false
		}
	}
	return true
}

func (p places) relabel(refs [][]string, stated map[int]statedLevel) (map[int]statedLevel, bool) {
	labels := slices.Sorted(maps.Keys(stated))
	if len(labels) == 0 {
		return nil, false
	}
	for _, ref := range refs {
		if p.agrees(ref, stated) && !(p.relevels && skipsFinest(ref, stated)) {
			return nil, false
		}
	}
	var found []int
	for _, ref := range refs {
		at, ok := p.placeOn(ref, stated, labels, 0, 0, nil)
		switch {
		case !ok || slices.Equal(at, labels):
		case found != nil && !slices.Equal(found, at):
			return nil, false
		default:
			found = at
		}
	}
	if found == nil {
		return nil, false
	}
	coords := make([]string, labels[len(labels)-1]+1)
	for l, s := range stated {
		coords[l] = s.value
	}
	out := map[int]statedLevel{}
	for i, l := range labels {
		if spec, level, ok := p.shape.levelAt(coords, l); found[i] != l && ok && level == spec.FileLevel && !(p.relevels && p.foreignFile(spec, stated[l])) {
			return nil, false
		}
		out[found[i]] = stated[l]
	}
	return out, true
}

func (p places) agrees(ref []string, stated map[int]statedLevel) bool {
	checked := 0
	for j, s := range stated {
		if j < len(ref) {
			if p.resolveLevel(ref[:j], s) != ref[j] {
				return false
			}
			checked++
		}
	}
	return checked > 0
}

func (p places) placeOn(ref []string, stated map[int]statedLevel, labels []int, n, from int, at []int) ([]int, bool) {
	if n == len(labels) {
		return at, true
	}
	for pos := from; pos < len(ref); pos++ {
		if p.shape.IsBundle() && (labels[n] == 0) != (pos == 0) {
			continue
		}
		if p.resolveLevel(ref[:pos], stated[labels[n]]) != ref[pos] {
			continue
		}
		if out, ok := p.placeOn(ref, stated, labels, n+1, pos+1, append(slices.Clone(at), pos)); ok {
			return out, true
		}
	}
	return nil, false
}

type statedLevel struct{ value, alias, bare, label string }

func (p places) statedOf(l PlaceLevel, source bool) statedLevel {
	s := statedLevel{value: l.Value, alias: l.Alias, label: l.Level}
	if p.trims && source {
		s.bare = positionless(l.Value)
	}
	return s
}

func (p places) resolveLevel(prefix []string, s statedLevel) string {
	if outsideLevelOf(prefix) != "" {

		if to, ok := p.spelled(prefix, []string{s.value}); ok {
			return to
		}
		return s.value
	}
	if to, ok := p.names(prefix, s); ok && !(p.trims && p.qualifiedApart(prefix, s, to)) {
		return to
	}
	if ids := identsOf(s.value, s.alias); s.alias != "" && len(ids) == 1 {
		return PairSpelling(ids[0].name, ids[0].number)
	}
	return s.value
}

func PairSpelling(name, number string) string { return name + " (" + number + ")" }

func (p places) names(prefix []string, s statedLevel) (string, bool) {
	if to, ok := p.namesWhole(prefix, s); ok {
		return to, true
	}
	if p.tokens {
		if to, ok := p.tokenNames(prefix, s.value); ok {
			return to, true
		}
	}
	if p.words {
		if to, ok := p.wordsNames(prefix, s.value); ok || p.rules < qualifiedNamesFrom {
			return to, ok
		}
	}
	if to, ok := p.qualifiedNames(prefix, s); ok {
		return to, true
	}
	return p.formNames(prefix, s)
}

func (p places) namesWhole(prefix []string, s statedLevel) (string, bool) {
	for _, v := range []string{s.value, s.bare} {
		if v == "" {
			continue
		}
		spellings := []string{v}
		if s.alias != "" {
			spellings = append(spellings, s.alias)
		}
		ids := identsOf(v, s.alias)
		if to, ok := p.spelled(prefix, spellings); ok && !p.contradicts(prefix, to, ids) {
			return to, true
		}
		if p.aliased {
			if to, ok := p.alias(prefix, ids); ok && !p.contradicts(prefix, to, ids) {
				return to, true
			}
		}
	}
	return "", false
}

func (p places) determined(refs [][]string, prefix []string, stated map[int]statedLevel) (string, bool) {
	i, found := len(prefix), ""
	for _, ref := range refs {
		if len(ref) <= i || commonPrefix(ref, prefix) != i {
			continue
		}
		checked, agrees := 0, true
		for j, s := range stated {
			if j > i && j < len(ref) {
				checked++
				agrees = agrees && p.resolveLevel(ref[:j], s) == ref[j]
			}
		}
		switch {
		case checked == 0 || !agrees:
		case found != "" && found != ref[i]:
			return "", false
		default:
			found = ref[i]
		}
	}
	return found, found != ""
}

func (k Key) keyLocations(p places) [][]string {
	var out [][]string
	for _, r := range k.refs() {
		out = append(out, p.canonical(r.Coordinates))
	}
	return out
}

func (e Reading) headlineUnder(v int, k Key, p places) (Answer, Commitment, *Answer, error) {
	rc, locate := e.readUnder(v, k, p)
	a, c, hypothesis, err := e.headlineBy(k.Kind, rc, locate, v >= dedupPartsFrom)

	if v >= deviceClearedFrom {
		a.cleared = clearsDevice(v, k.Shape(), rc)
	}
	return a, c, hypothesis, err
}

func (e Reading) readUnder(v int, k Key, p places) (ReportCommitment, func(StatedCause) []string) {
	if v < equivalencesFrom {
		return e.Commitment, k.locateUnder(v, p)
	}
	return v8Commitment(k, e.Commitment), k.locateUnder(v, p)
}

func (k Key) locateUnder(v int, p places) func(StatedCause) []string {
	if v < outsidePlacesFrom {
		return k.locateOnDevice(v, p)
	}
	var unnamed []string
	if v >= unnamedOutsideFrom {
		unnamed = k.unnamedLevels()
	}
	sh := k.Shape()
	if v < entriesFrom {
		return locateOutside(sh, unnamed, k.locateOnDevice(v, p), nil)
	}
	v26 := p
	v26.rules = min(p.rules, unnamedOutsideFrom)

	lists, locs := k.gradedLists(v, p), k.keyLocations(p)

	whole := locateOutside(sh, unnamed, k.locateOnDevice(v, v26), k.captureEndpointReading(v, sh, p, lists, unnamed))
	return p.readEntries(lists, locs, whole, locateOutside(sh, unnamed, p.locateOnDeviceAt(locs, lists), nil))
}

func (k Key) locateOnDevice(v int, p places) func(StatedCause) []string {
	if v < equivalencesFrom {
		return positional(k.Shape())
	}
	var lists [][]candidate
	if p.standIns {
		lists = k.gradedLists(v, p)
	}
	return p.locateOnDeviceAt(k.keyLocations(p), lists)
}

func (p places) locateOnDeviceAt(locs [][]string, lists [][]candidate) func(StatedCause) []string {

	refs := slices.DeleteFunc(slices.Clone(locs), func(r []string) bool { return outsideLevelOf(r) != "" })
	if !p.standIns {
		return func(s StatedCause) []string { return p.locate(refs, s.Place, s.Absent) }
	}
	device := make([][]candidate, len(lists))
	for i, l := range lists {
		device[i] = slices.DeleteFunc(slices.Clone(l), func(c candidate) bool { return outsideLevelOf(c.coords) != "" })
	}
	ranked := slices.Concat(device...)
	return func(s StatedCause) []string { return p.locateOwned(refs, ranked, device, s) }
}

func v8Commitment(k Key, rc ReportCommitment) ReportCommitment {
	if !k.Kind.GradesMechanism() {
		return rc
	}
	rc = cloneCommitment(rc)
	i := slices.IndexFunc(rc.Causes, func(s StatedCause) bool { return s.Role == CauseRoleFirst })
	switch {
	case rc.Conclusion != ConclusionCause || i < 0 || rc.Causes[i].Reading.commits():
	case bodyGoverns(k, rc):
		body := rc.Conflict
		rc.Causes[i].Mechanism, rc.Causes[i].Place, rc.Causes[i].Absent, rc.Causes[i].Reading = body.BodyMechanism, body.BodyPlace, body.BodyAbsent, CauseReadingFirm
		rc.Causes[i].ReportPlace = nil
	case k.Mechanism == MechUndetermined && rc.Causes[i].Mechanism == MechUndetermined:
		rc.Conclusion = ConclusionUndetermined
	default:
		rc = ReportCommitment{Conclusion: ConclusionNone}
	}
	return rc
}

func cloneCommitment(c ReportCommitment) ReportCommitment {
	c.Causes, c.Rivals, c.CauseRivals = slices.Clone(c.Causes), slices.Clone(c.Rivals), slices.Clone(c.CauseRivals)
	if c.Conflict != nil {
		f := *c.Conflict
		c.Conflict = &f
	}
	return c
}

func bodyGoverns(k Key, rc ReportCommitment) bool {
	first, ok := rc.First()
	return k.Kind.GradesMechanism() && rc.Conclusion == ConclusionCause && ok && !first.Reading.commits() && rc.Conflict != nil
}
