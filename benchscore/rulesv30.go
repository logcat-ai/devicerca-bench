// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"slices"
	"strings"
)

const PathLevel = "path"

func LevelsReadBeside() []string { return []string{PathLevel} }

func pathOf(place, report []PlaceLevel) []string {
	if report == nil {
		report = place
	}
	var out []string
	for _, l := range report {
		if v := strings.TrimSpace(l.Value); l.Level == PathLevel && v != "" {
			out = append(out, v)
		}
	}
	return out
}

func (k Key) pathMatch(v int, values []string) Relation {
	if v < pathPlacesFrom || k.PathPlace == nil {
		return RelationWrong
	}
	for _, value := range values {
		if k.pathNamed(value) {
			return RelationExact
		}
	}
	return RelationWrong
}

var pathArrow = strings.NewReplacer("->", " ", "→", " ")

func pathTokenBreak(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || strings.ContainsRune(",;()\"'`", r)
}

func (k Key) pathNamed(value string) bool {
	p := k.PathPlace
	host := EndpointHost
	firstHop := map[string]bool{host(p.FirstHop): true}
	if len(k.Repaired.Spellings) > 0 {
		for _, s := range k.Repaired.Spellings[0] {
			if h := host(s); h != "" {
				firstHop[h] = true
			}
		}
	}
	from, name := host(p.From), host(p.Name)
	to := map[string]bool{}
	for _, a := range p.To {
		to[host(a)] = true
	}
	nameLabel := ""
	if name != "" {
		nameLabel, _, _ = strings.Cut(name, ".")
	}

	destination := func(h string) bool {
		return to[h] || name != "" && h == name || nameLabel != "" && strings.HasPrefix(h, nameLabel+".")
	}
	var namesFrom, namesDestination bool
	for _, token := range strings.FieldsFunc(pathArrow.Replace(value), pathTokenBreak) {
		switch h := host(token); {
		case h == "":
		case firstHop[h]:
			return true
		case h == from:
			namesFrom = true
		case destination(h):
			namesDestination = true
		}
	}
	return namesFrom && namesDestination
}

func (f Fact) inAskedUnit(v int, stated *StatedFact) *StatedFact {
	if v < askedUnitsFrom || stated == nil || f.Kind != FactKindValue {
		return stated
	}
	unit, ok := f.postedUnit()
	if !ok {
		return stated
	}
	s := unwrap(stated.Value)
	unitless := false
	if got, read := readStated(f.Kind, s); read == readOne {
		unitless = got.unit == ""
	} else if a, b, ok := rangeEnds(f.Kind, s); ok {
		unitless = a.unit == "" && b.unit == ""
	}
	if !unitless {
		return stated
	}
	in := *stated
	in.Value = s + " " + unit
	return &in
}

func (f Fact) postedUnit() (string, bool) {
	forms := f.ask().Forms
	if len(forms) == 0 {
		return "", false
	}
	unit := forms[0].Unit
	for _, form := range forms {
		if form.Unit == "" {
			return "", false
		}
		if sameUnitWord(form.Unit, unit) {
			continue
		}
		if sf, kf, ok := unitFactors(form.Unit, unit); !ok || sf != kf {
			return "", false
		}
	}
	return unit, true
}

var unitSpellings = [][]string{{"B", "byte", "bytes"}}

func sameUnitWord(a, b string) bool {
	return slices.ContainsFunc(unitSpellings, func(s []string) bool { return slices.Contains(s, a) && slices.Contains(s, b) })
}
