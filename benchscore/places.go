// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const MaxSpellings = 4

var SpellingsRule = fmt.Sprintf("One list per coordinate, in coordinate order (`[]` for a coordinate with none; leave out trailing empty lists), "+
	"each at most %d other spellings the files use for that same coordinate. None for a bundle's member or a coordinate with a closed set of values; "+
	"none the grader already folds (a coordinate it compares ignoring case); never one that names another place, which is an `adjacent` location.",
	MaxSpellings)

type places struct {
	shape Shape
	to    map[placeKey]string

	listed map[placeKey]bool

	entries []placeEntry
	aliased bool

	addresses bool

	trims bool

	pids          pidNames
	finer, tokens bool

	relevels, alike, paths bool

	standIns, words bool

	folded []string

	rules int

	elsewhere [][]string

	formCache map[formKey][]string

	splitCache map[string]nameSplit
}

func (p places) causesOnly() bool { return p.rules >= causePlacesFrom }

func (p places) guardsReadings() bool { return p.rules >= readingGuardsFrom }

type placeKey struct{ prefix, spelling string }

type placeEntry struct{ prefix, spelling, canonical string }

func (k *Key) placeRefs() []*LocusRef {
	out := []*LocusRef{&k.Repaired}
	if len(k.Reported.Coordinates) > 0 {
		out = append(out, &k.Reported)
	}
	for i := range k.Adjacent {
		out = append(out, &k.Adjacent[i])
	}
	for i := range k.Further {
		out = append(out, &k.Further[i].Repaired)
	}
	for i := range k.LeadingCauses {
		c := &k.LeadingCauses[i]
		out = append(out, &c.Repaired)
		if len(c.Reported.Coordinates) > 0 {
			out = append(out, &c.Reported)
		}
		for j := range c.Adjacent {
			out = append(out, &c.Adjacent[j])
		}
	}
	if len(k.Explanation.Coordinates) > 0 {
		out = append(out, &k.Explanation)
	}
	return out
}

func (k Key) everyPlace() []LocusRef {
	places := k.refs()
	for _, s := range k.Chain {
		places = append(places, s.Locus)
	}
	if k.FixTarget != nil {
		places = append(places, k.FixTarget.Locus)
	}
	return places
}

func (k Key) refs() []LocusRef {
	var out []LocusRef
	for _, r := range k.placeRefs() {
		out = append(out, *r)
	}
	return out
}

func (k Key) Refs() []LocusRef { return k.refs() }

func (k *Key) MapPlaces(f func(LocusRef) LocusRef) {
	k.Adjacent, k.Further = slices.Clone(k.Adjacent), slices.Clone(k.Further)
	k.LeadingCauses = slices.Clone(k.LeadingCauses)
	for i := range k.LeadingCauses {
		k.LeadingCauses[i].Adjacent = slices.Clone(k.LeadingCauses[i].Adjacent)
	}
	for _, r := range k.placeRefs() {
		*r = f(*r)
	}
}

func (k Key) placesOf() (places, error) {
	p := places{shape: k.Shape(), to: map[placeKey]string{}, listed: map[placeKey]bool{}}
	for _, ref := range k.refs() {
		canon := make([]string, len(ref.Coordinates))
		for i, c := range ref.Coordinates {
			prefix := fmt.Sprintf("%q", canon[:i])
			own := placeKey{prefix, p.norm(ref.Coordinates, i, c)}
			if to, ok := p.to[own]; ok {
				if p.listed[own] && to != c {
					return p, fmt.Errorf("spelling %q names both %q and %q at one position", clip(c, 64), clip(to, 64), clip(c, 64))
				}
				c = to
			}
			canon[i] = c
			if err := p.add(own, c, false); err != nil {
				return p, err
			}
			p.entries = append(p.entries, placeEntry{prefix, ref.Coordinates[i], c})
			if i >= len(ref.Spellings) {
				continue
			}
			for _, s := range ref.Spellings[i] {
				if err := p.add(placeKey{prefix, p.norm(ref.Coordinates, i, s)}, c, true); err != nil {
					return p, err
				}
				p.entries = append(p.entries, placeEntry{prefix, s, c})
			}
		}
	}
	return p, nil
}

func (p places) add(at placeKey, canonical string, listed bool) error {
	prior, ok := p.to[at]
	switch {
	case !ok:
		p.to[at], p.listed[at] = canonical, listed
	case prior != canonical && (listed || p.listed[at]):
		return fmt.Errorf("spelling %q names both %q and %q at one position", clip(at.spelling, 64), clip(prior, 64), clip(canonical, 64))
	}
	return nil
}

func (k Key) places() places {
	p, _ := k.placesOf()
	return p
}

func (p places) canonical(coords []string) []string {
	out := make([]string, len(coords))
	for i, c := range coords {
		out[i] = p.resolve(out[:i], c)
	}
	return out
}

func (p places) compared(coords []string) []string {
	out := p.canonical(coords)
	for i, c := range out {
		out[i] = p.norm(out, i, c)
	}
	return out
}

func (p places) resolve(prefix []string, c string) string {
	return p.resolveLevel(prefix, statedLevel{value: c})
}

func (p places) spelled(prefix []string, spellings []string) (string, bool) {
	at := fmt.Sprintf("%q", prefix)
	for _, s := range spellings {
		if to, ok := p.to[placeKey{at, p.norm(append(slices.Clone(prefix), s), len(prefix), s)}]; ok {
			return to, true
		}
	}
	return "", false
}

func (p places) norm(coords []string, i int, v string) string {
	if p.shape.foldsCase(coords, i) {
		return strings.ToLower(v)
	}
	return v
}

func (sh Shape) foldsCase(coords []string, i int) bool {
	spec, level, ok := sh.levelAt(coords, i)
	return ok && slices.Contains(spec.FoldCase, level)
}

func (sh Shape) levelAt(coords []string, i int) (spec SurfaceSpec, level string, ok bool) {
	if outside := outsideLevelOf(coords); outside != "" {
		if i != 1 || !sh.readsOutside(outside) {
			return spec, "", false
		}
		return outsideSpecs[outside], outside, true
	}
	surface, at := sh.Surface, i
	if sh.IsBundle() {
		if i == 0 || len(coords) == 0 {
			return spec, "", false
		}
		s, err := sh.memberSurface(coords[0])
		if err != nil {
			return spec, "", false
		}
		surface, at = s, i-1
	}
	spec = sh.spec(surface)
	if at >= len(spec.Locus) {
		return spec, "", false
	}
	return spec, spec.Locus[at], true
}

func (sh Shape) validateSpellings(field string, ref LocusRef) error {
	n := len(ref.Spellings)
	switch {
	case n == 0:
		return nil
	case n > len(ref.Coordinates):
		return fmt.Errorf("%s lists spellings for %d coordinates, it names %d", field, n, len(ref.Coordinates))
	case len(ref.Spellings[n-1]) == 0:
		return fmt.Errorf("%s spellings end in an empty list; leave out the coordinates that have none", field)
	}
	names, closed, err := sh.coordinates(ref.Coordinates)
	if err != nil {
		return fmt.Errorf("%s: %w", field, err)
	}
	for i, list := range ref.Spellings {
		if len(list) == 0 {
			continue
		}
		switch {
		case len(list) > MaxSpellings:
			return fmt.Errorf("%s coordinate %d (%s) lists %d spellings, limit %d", field, i, names[i], len(list), MaxSpellings)
		case sh.IsBundle() && i == 0:
			return fmt.Errorf("%s coordinate 0 (member) takes no spellings; a member is named as declared", field)
		case closed[i] != nil:
			return fmt.Errorf("%s coordinate %d (%s) is closed and takes no spellings", field, i, names[i])
		}
		seen := map[string]bool{sh.normAt(ref.Coordinates, i, ref.Coordinates[i]): true}
		for _, s := range list {
			switch {
			case blank(s) || s != strings.TrimSpace(s):
				return fmt.Errorf("%s coordinate %d (%s) has a blank or padded spelling", field, i, names[i])
			case isOutsideMark(s):
				return fmt.Errorf("%s coordinate %d (%s) spelling %q is reserved: it opens an outside place", field, i, names[i], s)
			case len(s) > MaxLocusCoordinateBytes:
				return fmt.Errorf("%s coordinate %d spelling is %d bytes, limit %d", field, i, len(s), MaxLocusCoordinateBytes)
			case seen[sh.normAt(ref.Coordinates, i, s)]:
				return fmt.Errorf("%s coordinate %d (%s) spelling %q repeats the coordinate or another spelling", field, i, names[i], clip(s, 64))
			}
			seen[sh.normAt(ref.Coordinates, i, s)] = true
		}
	}
	return nil
}

const MaxCoordinateWords = 5

var CoordinateRule = fmt.Sprintf(`Every coordinate and spelling is an identifier a report can name: at most %d words and no clause break (", " or "; "). A sentence is refused.`,
	MaxCoordinateWords)

func CheckAuthoredCoordinates(k Key) error {
	sh := k.Shape()
	for _, ref := range k.refs() {
		names, closed, err := sh.coordinates(ref.Coordinates)
		if err != nil {
			return err
		}
		for i, c := range ref.Coordinates {
			if i >= len(names) || closed[i] != nil || sh.canonicalAt(ref.Coordinates, i) {
				continue
			}
			spellings := []string{c}
			if i < len(ref.Spellings) {
				spellings = append(spellings, ref.Spellings[i]...)
			}
			for _, s := range spellings {
				if bare := parameterList.ReplaceAllString(s, "$1"); len(strings.Fields(bare)) > MaxCoordinateWords || strings.Contains(bare, ", ") || strings.Contains(bare, "; ") {
					return fmt.Errorf("coordinate %q reads as a sentence; name the place by its identifier, at most %d words, and list other spellings",
						clip(s, 64), MaxCoordinateWords)
				}
			}
		}
	}
	return nil
}

var parameterList = regexp.MustCompile(`([\w>])\([^()]*\)`)

func (sh Shape) canonicalAt(coords []string, i int) bool {
	spec, level, ok := sh.levelAt(coords, i)
	return ok && slices.Contains(spec.Canonical, level)
}

func (sh Shape) normAt(coords []string, i int, v string) string {
	return places{shape: sh}.norm(coords, i, v)
}
