// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxMustNames = 8

const MaxMustNameGroups = 3

var MustNameRule = fmt.Sprintf("`must_name` lists at most %d spellings of ONE thing a right answer must name (a setting, a class, an event), "+
	"each an identifier of at most %d words; a report's verdict, a fault or none, is right only where its conclusion's own words state one of them. "+
	"Where a right answer must name more than one thing, `must_also_name` lists each further thing as its own list of at most %d spellings, "+
	"at most %d things in all, and the verdict is right only where the conclusion states a spelling from every list. "+
	"Case and the separators between words (space, underscore, dash) are folded, and a spelling matches only as a whole word; "+
	"a spelling begins and ends with a letter or digit, except that an absolute path begins with `/` and is then stated only where no letter or digit precedes it; "+
	"list a spelling only where its letters differ, and in one list only.",
	MaxMustNames, MaxCoordinateWords, MaxMustNames, MaxMustNameGroups)

type MustNameCheck struct {
	Named     string    `json:"named,omitempty"`
	Also      []string  `json:"also,omitempty"`
	LinesRead int       `json:"lines_read"`
	Alternate Mechanism `json:"alternate,omitempty"`
	AnyNamed  bool      `json:"any_named,omitempty"`
}

func (c *MustNameCheck) allows() bool {
	return c == nil || c.Named != "" && !slices.Contains(c.Also, "")
}

func (c *MustNameCheck) check(kind ItemKind, sc ItemScore) error {
	rules := sc.Ruler.Rules
	switch {
	case c == nil:
		return nil
	case !rulesFrom(rules, mustNamesFrom) || kind.Axis() != AxisCause:
		return fmt.Errorf("it records a must-name check under rules %q on a %s item, which read none", clip(rules, 64), kind)
	case c.LinesRead < 0 || len(c.Also) >= MaxMustNameGroups:
		return errors.New("its must-name check reads a negative count of lines, or more lists than a key may hold")
	case c.Alternate != "" && !IsFault(c.Alternate):
		return errors.New("its must-name check reads the names of an alternate that is no fault, which no key could list")
	case (c.Alternate != "" || c.AnyNamed) && !rulesFrom(rules, alternateNamesFrom):
		return fmt.Errorf("its must-name check reads an alternate's names under rules %q: only rules v31 or later read them", clip(rules, 64))
	case c.Alternate != "" && (sc.LeadingCause != 0 || sc.MechanismMatched != MechanismMatchedAlternate):
		return fmt.Errorf("its must-name check reads an alternate's names beside a verdict at leading cause %d matching mechanism %q: only an answer matched to the primary cause's alternate reads them",
			sc.LeadingCause, clip(string(sc.MechanismMatched), 64))
	case c.Alternate != "" && sc.Mechanism != RelationExact:
		return fmt.Errorf("its must-name check reads an alternate's names beside mechanism %s: only an exact match reads them", clip(string(sc.Mechanism), 64))
	case c.Alternate != "" && c.allows() && !c.AnyNamed:
		return errors.New("its must-name check states every list of the alternate it read beside no alternate's or primary's lists stated")
	case c.AnyNamed && c.LinesRead == 0:
		return errors.New("its must-name check states a key's lists in full over no line of the conclusion's text")
	case sc.Correct && !c.allows():
		return errors.New("it is correct beside a must-name check its conclusion's text failed")
	}
	for _, n := range append([]string{c.Named}, c.Also...) {
		if n != "" && (c.LinesRead == 0 || len(n) > MaxLocusCoordinateBytes || strings.TrimSpace(n) != n) {
			return errors.New("its must-name check names a name it read no text for, or one no key could list")
		}
	}
	return nil
}

func (k Key) validateMustName() error {
	if err := k.validateAlternateNames(); err != nil {
		return err
	}
	if len(k.MustName) == 0 {
		if len(k.MustAlsoName) > 0 {
			return errors.New("must_also_name lists further things beside must_name, which lists none")
		}
		return nil
	}
	switch {
	case k.Kind.Axis() != AxisCause:
		return fmt.Errorf("must_name is read only on an item grading a cause, not a %s key", k.Kind)
	case k.MultiPart:
		return errors.New("must_name is not read on a multi-part key, whose headline is its parts")
	}
	return ValidateMustNames(k.MustNameGroups())
}

func ValidateMustNames(groups [][]string) error {
	if len(groups) > MaxMustNameGroups {
		return fmt.Errorf("must_name and must_also_name list %d things, limit %d", len(groups), MaxMustNameGroups)
	}
	seen := map[string]bool{}
	for i, list := range groups {
		field := "must_name"
		if i > 0 {
			field = fmt.Sprintf("must_also_name[%d]", i-1)
		}
		switch {
		case len(list) == 0:
			return fmt.Errorf("%s lists no names", field)
		case len(list) > MaxMustNames:
			return fmt.Errorf("%s lists %d names, limit %d", field, len(list), MaxMustNames)
		}
		for _, n := range list {
			folded := mustNameForm(n)
			switch {
			case blank(n) || strings.TrimSpace(n) != n:
				return fmt.Errorf("%s has a blank or padded name", field)
			case len(n) > MaxLocusCoordinateBytes:
				return fmt.Errorf("%s name is %d bytes, limit %d", field, len(n), MaxLocusCoordinateBytes)
			case len(strings.Fields(n)) > MaxCoordinateWords || strings.Contains(n, ", ") || strings.Contains(n, "; "):
				return fmt.Errorf("%s %q reads as a sentence; name the thing by its identifier, at most %d words", field, clip(n, 64), MaxCoordinateWords)
			case !letterOrDigit(firstRune(strings.TrimPrefix(folded, "/"))) || !letterOrDigit(lastRune(folded)):
				return fmt.Errorf("%s %q begins or ends with no letter or digit", field, clip(n, 64))
			case seen[folded]:
				return fmt.Errorf("%s %q repeats another name once case and separators are folded", field, clip(n, 64))
			}
			seen[folded] = true
		}
	}
	return nil
}

func (k Key) MustNameGroups() [][]string {
	return append([][]string{k.MustName}, k.MustAlsoName...)
}

func (k Key) mustNameCheck(v int, m Mechanism, sc ItemScore, text []string) *MustNameCheck {
	if len(k.MustName) == 0 {
		return nil
	}
	groups, alternate := k.mustNameGroupsFor(v, m, sc)
	c := &MustNameCheck{LinesRead: len(text), Alternate: alternate}
	folded := make([]string, len(text))
	for i, l := range text {
		folded[i] = mustNameForm(l)
	}
	var kept []string
	if v >= fieldPrefixesFrom {
		kept = make([]string, len(text))
		for i, l := range text {
			kept[i] = separatorForm(l)
		}
	}
	stated := func(list []string) string {
		for _, n := range list {
			name, field := mustNameForm(n), separatorForm(n)
			for i, l := range folded {
				if statesName(l, name) || kept != nil && statesPrefixedField(kept[i], field) {
					return n
				}
			}
		}
		return ""
	}
	c.Named = stated(groups[0])
	for _, list := range groups[1:] {
		c.Also = append(c.Also, stated(list))
	}
	c.AnyNamed = k.anyNamed(v, func(groups [][]string) bool {
		return !slices.ContainsFunc(groups, func(list []string) bool { return stated(list) == "" })
	})
	return c
}

func mustNameForm(v string) string { return separatorForm(strings.ToLower(v)) }

func separatorForm(v string) string { return separatorRun.ReplaceAllString(v, "_") }

func SameMustName(a, b string) bool { return mustNameForm(a) == mustNameForm(b) }

func statesName(text, name string) bool {
	for from := 0; from <= len(text)-len(name); {
		at := strings.Index(text[from:], name)
		if at < 0 {
			return false
		}
		at += from
		if !letterOrDigit(lastRune(text[:at])) && !letterOrDigit(firstRune(text[at+len(name):])) {
			return true
		}
		from = at + 1
	}
	return false
}

func letterOrDigit(r rune) bool {
	return r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

func firstRune(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

func lastRune(s string) rune {
	r, _ := utf8.DecodeLastRuneInString(s)
	return r
}

func (e Reading) WithConclusionText(lines []string) Reading {
	e.conclusionText = lines
	return e
}
