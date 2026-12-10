// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type ChainOutcome string

const (
	ChainOutcomeUnknown ChainOutcome = ""

	ChainNotApplicable ChainOutcome = "not_applicable"

	ChainNotStated ChainOutcome = "not_stated"

	ChainMeasured ChainOutcome = "measured"
)

func AllChainOutcomes() []ChainOutcome {
	return []ChainOutcome{ChainOutcomeUnknown, ChainNotApplicable, ChainNotStated, ChainMeasured}
}

func (o ChainOutcome) Describe() string {
	switch o {
	case ChainNotApplicable:
		return "the key states no causal chain"
	case ChainNotStated:
		return "the report states no causal chain"
	case ChainMeasured:
		return "the report's causal chain was read against the key's"
	default:
		return "the causal chain was not read"
	}
}

type ChainDepth struct {
	Outcome     ChainOutcome `json:"outcome,omitempty"`
	Keyed       int          `json:"keyed,omitempty"`
	Matched     int          `json:"matched,omitempty"`
	RootMatched bool         `json:"root_matched,omitempty"`
}

type FixTargetMatch string

const (
	FixTargetUnknown       FixTargetMatch = ""
	FixTargetNotApplicable FixTargetMatch = "not_applicable"
	FixTargetNotStated     FixTargetMatch = "not_stated"

	FixTargetMatched   FixTargetMatch = "matched"
	FixTargetKindOnly  FixTargetMatch = "kind_only"
	FixTargetLocusOnly FixTargetMatch = "locus_only"
	FixTargetMissed    FixTargetMatch = "missed"
)

func AllFixTargetMatches() []FixTargetMatch {
	return []FixTargetMatch{FixTargetUnknown, FixTargetNotApplicable, FixTargetNotStated, FixTargetMatched,
		FixTargetKindOnly, FixTargetLocusOnly, FixTargetMissed}
}

func (m FixTargetMatch) Describe() string {
	switch m {
	case FixTargetNotApplicable:
		return "the key states no fix target"
	case FixTargetNotStated:
		return "the report states no fix target"
	case FixTargetMatched:
		return "a fix target of the key's kind at the key's place"
	case FixTargetKindOnly:
		return "a fix target of the key's kind, elsewhere or to another value"
	case FixTargetLocusOnly:
		return "a fix target at the key's place, of another kind"
	case FixTargetMissed:
		return "no fix target of the key's kind or at its place"
	default:
		return "the fix target was not read"
	}
}

type FixNamed string

const (
	FixNamedUnknown       FixNamed = ""
	FixNamedNotApplicable FixNamed = "not_applicable"
	FixNamedNotStated     FixNamed = "not_stated"
	FixNamedNamed         FixNamed = "named"
	FixNamedNotNamed      FixNamed = "not_named"
)

func AllFixNamed() []FixNamed {
	return []FixNamed{FixNamedUnknown, FixNamedNotApplicable, FixNamedNotStated, FixNamedNamed, FixNamedNotNamed}
}

func (n FixNamed) Describe() string {
	switch n {
	case FixNamedNotApplicable:
		return "the key names no upstream fix by identifier"
	case FixNamedNotStated:
		return "the report names no upstream change"
	case FixNamedNamed:
		return "the report names the key's upstream fix"
	case FixNamedNotNamed:
		return "the report names upstream changes, none the key's fix"
	default:
		return "the upstream fix was not read"
	}
}

func (d ChainDepth) check() error {
	switch {
	case !slices.Contains(AllChainOutcomes(), d.Outcome):
		return errors.New("its chain outcome is none the roster names")
	case d.Outcome != ChainMeasured && (d.Keyed != 0 || d.Matched != 0 || d.RootMatched):
		return errors.New("it counts chain steps on a chain it did not measure")
	case d.Outcome == ChainMeasured && (d.Keyed < 1 || d.Keyed > MaxChainSteps || d.Matched < 0 || d.Matched > d.Keyed || (d.RootMatched && d.Matched == 0)):
		return errors.New("its chain counts cannot be")
	}
	return nil
}

func besideRuling(v int, k Key, at LocusRef, m Mechanism, root bool, elsewhere [][]string, pids pidNames, checks FactChecks) (headlineRuling, error) {
	ks := Key{ItemID: k.ItemID, Kind: k.Kind, Surface: k.Surface, Members: k.Members, Question: k.Question, LocusRevision: k.LocusRevision,
		Verdict: k.Verdict, Source: k.Source, Difficulty: k.Difficulty, Facts: k.Facts, Mechanism: m, Repaired: at}
	if root {
		for _, a := range append([]Mechanism{k.Mechanism}, k.MechanismAlternates...) {
			if a != m && !slices.Contains(ks.MechanismAlternates, a) {
				ks.MechanismAlternates = append(ks.MechanismAlternates, a)
			}
		}
	}
	if err := ValidateKey(ks); err != nil {
		return headlineRuling{}, fmt.Errorf("the key a measure beside the headline reads %s at does not validate: %w", m, err)
	}
	h := headlineRulingOf(v, ks, pids, checks)
	h.p.elsewhere = elsewhere
	return h, nil
}

func elsewhereOf(v int, k Key) func(at LocusRef) [][]string {
	if v < ownElementsFrom {
		return func(LocusRef) [][]string { return nil }
	}
	full := k.places()
	locs := k.keyLocations(full)
	return func(at LocusRef) [][]string {
		own := full.canonical(at.Coordinates)
		return slices.DeleteFunc(slices.Clone(locs), func(loc []string) bool { return slices.Equal(loc, own) })
	}
}

func placed(h headlineRuling, locate func(StatedCause) []string, m Mechanism, place, report []PlaceLevel) (mechanism, locus bool) {
	sc := h.committed(Answer{Verdict: "beside", Mechanism: m, Locus: locate(besideCause(h.r.v, place, report))})
	return sc.Mechanism == RelationExact, sc.Locus == RelationExact || sc.Locus == RelationAdjacent
}

func besideCause(v int, place, report []PlaceLevel) StatedCause {
	if v < besidePlacesFrom {
		report = nil
	}
	return StatedCause{Place: place, ReportPlace: report}
}

func chainDepth(v int, k Key, s *Structured, pids pidNames, checks FactChecks) (ChainDepth, error) {
	switch {
	case len(k.Chain) == 0:
		return ChainDepth{Outcome: ChainNotApplicable}, nil
	case len(s.Chain) == 0:
		return ChainDepth{Outcome: ChainNotStated}, nil
	}
	d := ChainDepth{Outcome: ChainMeasured, Keyed: len(k.Chain)}
	used := make([]bool, len(s.Chain))
	elsewhere := elsewhereOf(v, k)
	for _, ks := range k.Chain {
		root := ks.Role == ChainRoleRoot
		for j, as := range s.Chain {
			if used[j] || as.Role != ks.Role {
				continue
			}
			want, got := ks.Mechanism, as.Mechanism
			if want == "" {
				want = cmp.Or(got, k.Mechanism)
				got = want
			}
			if got == "" {
				got = MechUndetermined
			}
			if !IsFault(want) {
				continue
			}
			h, err := besideRuling(v, k, ks.Locus, want, root, elsewhere(ks.Locus), pids, checks)
			if err != nil {
				return ChainDepth{}, err
			}
			if mech, loc := placed(h, h.locate(), got, as.Place, as.ReportPlace); mech && loc {
				used[j], d.Matched = true, d.Matched+1
				d.RootMatched = d.RootMatched || root
				break
			}
		}
	}
	return d, nil
}

func fixTargetMatch(v int, k Key, s *Structured, pids pidNames, checks FactChecks) (FixTargetMatch, error) {
	kt := k.FixTarget
	if kt == nil {
		return FixTargetNotApplicable, nil
	}
	best := FixTargetNotStated
	rank := map[FixTargetMatch]int{FixTargetNotStated: 0, FixTargetMissed: 1, FixTargetLocusOnly: 2, FixTargetKindOnly: 3, FixTargetMatched: 4}
	m := k.Mechanism
	h, err := besideRuling(v, k, kt.Locus, m, false, elsewhereOf(v, k)(kt.Locus), pids, checks)
	if err != nil {
		return FixTargetUnknown, err
	}
	locate := h.locate()

	side := func(key, stated string) bool { return key == "" || stated == "" || sameFixValue(key, stated) }
	for _, f := range s.Fixes {
		t := f.Target
		if t == nil {
			continue
		}
		kind := t.Kind == kt.Kind
		_, at := placed(h, locate, m, t.Place, t.ReportPlace)
		values := side(kt.Before, t.Before) && side(kt.After, t.After)
		got := FixTargetMissed
		switch {
		case kind && at && values:
			got = FixTargetMatched
		case kind:
			got = FixTargetKindOnly
		case at:
			got = FixTargetLocusOnly
		}
		if rank[got] > rank[best] {
			best = got
		}
	}
	return best, nil
}

func fixTargetsOffered(s *Structured) int {
	n := 0
	for _, f := range s.Fixes {
		if f.Target != nil {
			n++
		}
	}
	return n
}

func sameFixValue(key, stated string) bool {
	if _, err := parseFactValue(FactKindValue, key); err == nil {
		if _, err := parseFactValue(FactKindValue, stated); err == nil {
			return ScoreFact(Fact{Kind: FactKindValue, Value: key}, &StatedFact{Value: stated}) == FactResultCorrect
		}
	}
	return strings.EqualFold(strings.TrimSpace(key), strings.TrimSpace(stated))
}

func normalURL(u string) string {
	u, _, _ = strings.Cut(strings.TrimSpace(u), "#")
	u, _, _ = strings.Cut(u, "?")
	u = strings.TrimRight(u, "/")
	scheme, rest, ok := strings.Cut(u, "://")
	if !ok {
		return u
	}
	host, path, _ := strings.Cut(rest, "/")
	out := strings.ToLower(scheme) + "://" + strings.ToLower(host)
	if path != "" {
		out += "/" + path
	}
	return out
}

func urlSegments(u string) []string {
	_, rest, ok := strings.Cut(normalURL(u), "://")
	if !ok {
		return nil
	}
	_, path, _ := strings.Cut(rest, "/")
	return strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
}

func SameCommit(a, b string) bool {
	a, b = strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b))
	return IsCommitID(a) && IsCommitID(b) && (strings.HasPrefix(a, b) || strings.HasPrefix(b, a))
}

func sameUpstream(a, b UpstreamChange) bool {
	if a.Kind == UpstreamKindURL && b.Kind != UpstreamKindURL {
		a, b = b, a
	}
	ra := strings.TrimSpace(a.Ref)
	switch {
	case a.Kind == UpstreamKindCommit && b.Kind == UpstreamKindCommit:
		return SameCommit(ra, b.Ref)
	case a.Kind == UpstreamKindChangeNumber && b.Kind == UpstreamKindChangeNumber:
		return keyChange.MatchString(strings.TrimLeft(ra, "#")) && strings.TrimLeft(ra, "#") == strings.TrimLeft(strings.TrimSpace(b.Ref), "#")
	case a.Kind == UpstreamKindURL && b.Kind == UpstreamKindURL:
		return normalURL(ra) == normalURL(b.Ref)
	case a.Kind == UpstreamKindCommit && b.Kind == UpstreamKindURL:
		return slices.ContainsFunc(urlSegments(b.Ref), func(s string) bool { return SameCommit(ra, s) })
	case a.Kind == UpstreamKindChangeNumber && b.Kind == UpstreamKindURL:
		n := strings.TrimLeft(ra, "#")
		return keyChange.MatchString(n) && slices.Contains(urlSegments(b.Ref), n)
	default:
		return false
	}
}

func fixNamed(k Key, s *Structured) FixNamed {
	if len(k.UpstreamFix) == 0 {
		return FixNamedNotApplicable
	}
	stated := false
	for _, f := range s.Fixes {
		for _, u := range f.Upstream {
			stated = true
			if slices.ContainsFunc(k.UpstreamFix, func(want UpstreamChange) bool { return sameUpstream(want, u) }) {
				return FixNamedNamed
			}
		}
	}
	if !stated {
		return FixNamedNotStated
	}
	return FixNamedNotNamed
}
