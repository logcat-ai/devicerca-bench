// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
)

const StructuredFrom = "devicerca-bench/key/v6"

type Structured struct {
	Basis        Basis             `json:"basis,omitempty"`
	Candidates   []Candidate       `json:"candidates,omitempty"`
	Claims       []StructuredClaim `json:"claims,omitempty"`
	Lookups      []Lookup          `json:"lookups,omitempty"`
	Tests        []StructuredTest  `json:"tests,omitempty"`
	Stops        []EvidenceStop    `json:"stops,omitempty"`
	Observations []Observation     `json:"observations,omitempty"`

	Chain            []StructuredStep `json:"chain,omitempty"`
	Fixes            []StructuredFix  `json:"fixes,omitempty"`
	BesideNotCarried bool             `json:"beside_not_carried,omitempty"`
}

type StructuredStep struct {
	Role      ChainRole    `json:"role,omitempty"`
	Mechanism Mechanism    `json:"mechanism,omitempty"`
	Place     []PlaceLevel `json:"place,omitempty"`

	ReportPlace []PlaceLevel `json:"report_place,omitempty"`
}

type StructuredFix struct {
	Target   *StructuredFixTarget `json:"target,omitempty"`
	Upstream []UpstreamChange     `json:"upstream,omitempty"`
}

type StructuredFixTarget struct {
	Kind   ChangeKind   `json:"kind"`
	Place  []PlaceLevel `json:"place,omitempty"`
	Before string       `json:"before,omitempty"`
	After  string       `json:"after,omitempty"`

	ReportPlace []PlaceLevel `json:"report_place,omitempty"`
}

type UpstreamChange struct {
	Kind     UpstreamKind `json:"kind"`
	Ref      string       `json:"ref"`
	Codebase string       `json:"codebase,omitempty"`
}

type UpstreamKind string

const (
	UpstreamKindUnknown      UpstreamKind = ""
	UpstreamKindURL          UpstreamKind = "url"
	UpstreamKindCommit       UpstreamKind = "commit"
	UpstreamKindChangeNumber UpstreamKind = "change_number"
)

func AllUpstreamKinds() []UpstreamKind {
	return []UpstreamKind{UpstreamKindUnknown, UpstreamKindURL, UpstreamKindCommit, UpstreamKindChangeNumber}
}

type Candidate struct {
	ID          string       `json:"id"`
	Rank        int          `json:"rank,omitempty"`
	Tied        bool         `json:"tied,omitempty"`
	Standing    Standing     `json:"standing,omitempty"`
	Mechanism   Mechanism    `json:"mechanism,omitempty"`
	Place       []PlaceLevel `json:"place,omitempty"`
	Confidence  Confidence   `json:"confidence,omitempty"`
	SupportedBy []string     `json:"supported_by,omitempty"`

	ReportPlace []PlaceLevel `json:"report_place,omitempty"`
}

type StructuredClaim struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Cites []Cite `json:"cites"`
}

type Cite struct {
	Member string       `json:"member,omitempty"`
	Kind   CitationKind `json:"kind"`
	Ref    string       `json:"ref"`
	Quote  string       `json:"quote,omitempty"`
}

type Lookup struct {
	ID      string      `json:"id"`
	Member  string      `json:"member,omitempty"`
	Term    string      `json:"term,omitempty"`
	Scope   LookScope   `json:"scope,omitempty"`
	Window  string      `json:"window,omitempty"`
	Outcome LookOutcome `json:"outcome"`
	Bounded bool        `json:"bounded,omitempty"`
	Claim   string      `json:"claim,omitempty"`
}

type StructuredTest struct {
	ID       string       `json:"id"`
	Between  []string     `json:"between"`
	Results  []TestResult `json:"results"`
	Lookup   string       `json:"lookup,omitempty"`
	Observed string       `json:"observed,omitempty"`
}

type TestResult struct {
	Candidate string        `json:"candidate"`
	Result    TestedOutcome `json:"result"`
}

type EvidenceStop struct {
	Text    string   `json:"text"`
	Member  string   `json:"member,omitempty"`
	Affects []string `json:"affects,omitempty"`
}

type Observation struct {
	Claim  string   `json:"claim,omitempty"`
	Kind   FactKind `json:"kind,omitempty"`
	Label  string   `json:"label,omitempty"`
	Value  string   `json:"value"`
	Member string   `json:"member,omitempty"`
}

type Basis string

const (
	BasisUnstated      Basis = ""
	BasisDecidedByTest Basis = "decided_by_test"
	BasisRivalsRemain  Basis = "rivals_remain"
	BasisUnconfirmed   Basis = "unconfirmed"
	BasisContradicted  Basis = "contradicted"
)

func AllBases() []Basis {
	return []Basis{BasisUnstated, BasisDecidedByTest, BasisRivalsRemain, BasisUnconfirmed, BasisContradicted}
}

type Standing string

const (
	StandingUnstated            Standing = ""
	StandingConsistentWithTests Standing = "consistent_with_tests"
	StandingUntested            Standing = "untested"
	StandingRuledOutByTest      Standing = "ruled_out_by_test"
	StandingRefuted             Standing = "refuted"
)

func AllStandings() []Standing {
	return []Standing{StandingUnstated, StandingConsistentWithTests, StandingUntested, StandingRuledOutByTest, StandingRefuted}
}

func (s Standing) Stands() bool {
	switch s {
	case StandingUnstated, StandingConsistentWithTests, StandingUntested:
		return true
	case StandingRuledOutByTest, StandingRefuted:
		return false
	default:
		return false
	}
}

type LookOutcome string

const (
	LookUnknown      LookOutcome = ""
	LookFound        LookOutcome = "found"
	LookNone         LookOutcome = "none"
	LookCouldNotLook LookOutcome = "could_not_look"
)

func AllLookOutcomes() []LookOutcome {
	return []LookOutcome{LookUnknown, LookFound, LookNone, LookCouldNotLook}
}

type LookScope string

const (
	LookScopeUnstated    LookScope = ""
	LookScopeWholeMember LookScope = "whole_member"
	LookScopeSearched    LookScope = "searched"
	LookScopeRead        LookScope = "read"
)

func AllLookScopes() []LookScope {
	return []LookScope{LookScopeUnstated, LookScopeWholeMember, LookScopeSearched, LookScopeRead}
}

type TestedOutcome string

const (
	TestedUnknown    TestedOutcome = ""
	TestedSupported  TestedOutcome = "supported"
	TestedEliminated TestedOutcome = "eliminated"
	TestedUntested   TestedOutcome = "untested"
)

func AllTestedOutcomes() []TestedOutcome {
	return []TestedOutcome{TestedUnknown, TestedSupported, TestedEliminated, TestedUntested}
}

const (
	MaxStructuredCandidates = MaxCauses
	MaxStructuredClaims     = 256
	MaxStructuredLookups    = 256
	MaxStructuredTests      = 64
	MaxStructuredStops      = 64
	MaxStructuredItems      = 256
	MaxCitesPerClaim        = 8
	MaxStructuredIDBytes    = 128
	MaxStructuredTextBytes  = 4096
	MaxStructuredPlace      = 8
	MaxStructuredFixes      = 64
	MaxUpstreamPerFix       = 16
)

func ValidStructuredID(s string) bool { return PlainText(s, MaxStructuredIDBytes) }

func Stated(s string) bool { return !blank(s) }

func CheckRank(at string, rank int, tied bool) error {
	switch {
	case rank < 0 || rank > MaxStructuredCandidates:
		return fmt.Errorf("%s rank %d is not 1 to %d, or absent", at, rank, MaxStructuredCandidates)
	case tied && rank == 0:
		return fmt.Errorf("%s is tied at no rank", at)
	}
	return nil
}

func CheckTestShape(at string, between []string, results int, candidate func(j int) string) error {
	return CheckTestShapeIn(TestShapeWords06, at, between, results, candidate)
}

type TestShapeWords struct{ Judges, NotJudged, Results string }

var TestShapeWords06 = TestShapeWords{Judges: "is between", NotJudged: "the test is not between", Results: "results"}

func CheckTestShapeIn(w TestShapeWords, at string, between []string, results int, candidate func(j int) string) error {
	switch {
	case len(between) < 1 || len(between) > MaxStructuredCandidates:
		return fmt.Errorf("%s %s 1 to %d candidates, not %d", at, w.Judges, MaxStructuredCandidates, len(between))
	case results > len(between):
		return fmt.Errorf("%s states %d %s for %d candidates", at, results, w.Results, len(between))
	}
	for j := range results {
		if c := candidate(j); !slices.Contains(between, c) {
			return fmt.Errorf("%s.%s[%d] names candidate %q, which %s", at, w.Results, j, clip(c, 64), w.NotJudged)
		}
	}
	return nil
}

func ValidateStructured(s *Structured) error {
	if s == nil {
		return nil
	}
	if err := validateStructuredCore(s); err != nil {
		return err
	}
	if s.BesideNotCarried && (len(s.Chain) > 0 || len(s.Fixes) > 0) {
		return errors.New("structured block carries a chain or fixes beside its record that it carries neither")
	}
	return ValidateBeside(s)
}

func validateStructuredCore(s *Structured) error {
	if !slices.Contains(AllBases(), s.Basis) {
		return fmt.Errorf("structured basis %q is not one of %v", clip(string(s.Basis), 64), declared(AllBases()))
	}
	for _, b := range []struct {
		what   string
		n, max int
	}{
		{"candidates", len(s.Candidates), MaxStructuredCandidates}, {"claims", len(s.Claims), MaxStructuredClaims},
		{"lookups", len(s.Lookups), MaxStructuredLookups}, {"tests", len(s.Tests), MaxStructuredTests},
		{"stops", len(s.Stops), MaxStructuredStops}, {"observations", len(s.Observations), MaxStructuredItems},
	} {
		if b.n > b.max {
			return fmt.Errorf("structured %s has %d entries, limit %d", b.what, b.n, b.max)
		}
	}
	cands, err := IDSet("candidates", s.Candidates, func(c Candidate) string { return c.ID })
	if err != nil {
		return err
	}
	claims, err := IDSet("claims", s.Claims, func(c StructuredClaim) string { return c.ID })
	if err != nil {
		return err
	}
	looks, err := IDSet("lookups", s.Lookups, func(l Lookup) string { return l.ID })
	if err != nil {
		return err
	}
	if _, err := IDSet("tests", s.Tests, func(t StructuredTest) string { return t.ID }); err != nil {
		return err
	}
	for i, c := range s.Candidates {
		if err := validateCandidate(i, c, claims); err != nil {
			return err
		}
	}
	for i, c := range s.Claims {
		if err := validateStructuredClaim(i, c); err != nil {
			return err
		}
	}
	for i, l := range s.Lookups {
		switch {
		case !slices.Contains(AllLookScopes(), l.Scope):
			return fmt.Errorf("lookups[%d] scope %q is not one of %v", i, clip(string(l.Scope), 64), declared(AllLookScopes()))
		case !slices.Contains(AllLookOutcomes(), l.Outcome):
			return fmt.Errorf("lookups[%d] outcome %q is not one of %v", i, clip(string(l.Outcome), 64), declared(AllLookOutcomes()))
		case !bounded(MaxStructuredTextBytes, l.Member, l.Term, l.Window):
			return fmt.Errorf("lookups[%d] holds a field over %d bytes", i, MaxStructuredTextBytes)
		case l.Claim != "" && !claims[l.Claim]:
			return fmt.Errorf("lookups[%d] names claim %q, which the answer does not state", i, clip(l.Claim, 64))
		}
	}
	for i, t := range s.Tests {
		if err := validateStructuredTest(i, t, cands, claims, looks); err != nil {
			return err
		}
	}
	for i, st := range s.Stops {
		switch {
		case blank(st.Text) || !bounded(MaxStructuredTextBytes, st.Text, st.Member):
			return fmt.Errorf("stops[%d] states its text, at most %d bytes", i, MaxStructuredTextBytes)
		case len(st.Affects) > MaxStructuredCandidates:
			return fmt.Errorf("stops[%d] names %d candidates, limit %d", i, len(st.Affects), MaxStructuredCandidates)
		}
		if err := resolves(fmt.Sprintf("stops[%d] affects", i), st.Affects, cands); err != nil {
			return err
		}
	}
	for i, o := range s.Observations {
		switch {
		case blank(o.Value) || !bounded(MaxStructuredTextBytes, o.Value, o.Label, o.Member):
			return fmt.Errorf("observations[%d] states its value, at most %d bytes", i, MaxStructuredTextBytes)
		case !slices.Contains(AllFactKinds(), o.Kind):
			return fmt.Errorf("observations[%d] kind %q is not one of %v", i, clip(string(o.Kind), 64), declared(AllFactKinds()))
		case o.Claim != "" && !claims[o.Claim]:
			return fmt.Errorf("observations[%d] names claim %q, which the answer does not state", i, clip(o.Claim, 64))
		}
	}
	return nil
}

func ValidateBeside(s *Structured) error {
	if len(s.Chain) > MaxChainSteps {
		return fmt.Errorf("structured chain has %d entries, limit %d", len(s.Chain), MaxChainSteps)
	}
	if len(s.Fixes) > MaxStructuredFixes {
		return fmt.Errorf("structured fixes has %d entries, limit %d", len(s.Fixes), MaxStructuredFixes)
	}
	for i, st := range s.Chain {
		switch {
		case !slices.Contains(AllChainRoles(), st.Role):
			return fmt.Errorf("chain[%d] role %q is not one of %v", i, clip(string(st.Role), 64), declared(AllChainRoles()))
		case st.Mechanism != "" && !ValidMechanism(st.Mechanism):
			return fmt.Errorf("chain[%d] mechanism %q is not in the closed vocabulary", i, clip(string(st.Mechanism), 64))
		}
		if err := checkStructuredPlaces(fmt.Sprintf("chain[%d]", i), st.Place, st.ReportPlace); err != nil {
			return err
		}
	}
	for i, f := range s.Fixes {
		if len(f.Upstream) > MaxUpstreamPerFix {
			return fmt.Errorf("fixes[%d] names %d upstream changes, limit %d", i, len(f.Upstream), MaxUpstreamPerFix)
		}
		for j, u := range f.Upstream {
			switch {
			case u.Kind == UpstreamKindUnknown || !slices.Contains(AllUpstreamKinds(), u.Kind):
				return fmt.Errorf("fixes[%d].upstream[%d] kind %q is not one of %v", i, j, clip(string(u.Kind), 64), declared(AllUpstreamKinds()))
			case blank(u.Ref) || !bounded(MaxCitationRefBytes, u.Ref, u.Codebase):
				return fmt.Errorf("fixes[%d].upstream[%d] states a ref, at most %d bytes", i, j, MaxCitationRefBytes)
			}
		}
		t := f.Target
		if t == nil {
			continue
		}
		switch {
		case t.Kind == ChangeKindUnknown || !slices.Contains(AllChangeKinds(), t.Kind):
			return fmt.Errorf("fixes[%d].target kind %q is not one of %v", i, clip(string(t.Kind), 64), declared(AllChangeKinds()))
		case !bounded(MaxStructuredTextBytes, t.Before, t.After):
			return fmt.Errorf("fixes[%d].target before or after is over %d bytes", i, MaxStructuredTextBytes)
		}
		if err := checkStructuredPlaces(fmt.Sprintf("fixes[%d].target", i), t.Place, t.ReportPlace); err != nil {
			return err
		}
	}
	return nil
}

func checkStructuredPlaces(at string, place, report []PlaceLevel) error {
	if err := checkStructuredPlace(at, place); err != nil {
		return err
	}
	return checkStructuredPlace(at+" report", report)
}

func checkStructuredPlace(at string, place []PlaceLevel) error {
	if len(place) > MaxStructuredPlace {
		return fmt.Errorf("%s place has %d levels, limit %d", at, len(place), MaxStructuredPlace)
	}
	for j, p := range place {
		if blank(p.Level) || blank(p.Value) || !bounded(MaxLocusCoordinateBytes, p.Level, p.Value, p.Quote, p.Alias) {
			return fmt.Errorf("%s place[%d] states a level and a value, each at most %d bytes", at, j, MaxLocusCoordinateBytes)
		}
	}
	return nil
}

func validateCandidate(i int, c Candidate, claims map[string]bool) error {
	if err := CheckRank(fmt.Sprintf("candidates[%d]", i), c.Rank, c.Tied); err != nil {
		return err
	}
	switch {
	case !slices.Contains(AllStandings(), c.Standing):
		return fmt.Errorf("candidates[%d] standing %q is not one of %v", i, clip(string(c.Standing), 64), declared(AllStandings()))
	case c.Mechanism != "" && !ValidMechanism(c.Mechanism):
		return fmt.Errorf("candidates[%d] mechanism %q is not in the closed vocabulary", i, clip(string(c.Mechanism), 64))
	case !ValidConfidence(c.Confidence):
		return fmt.Errorf("candidates[%d] confidence %q is not one of %v", i, clip(string(c.Confidence), 64), declared(AllConfidences()))
	case len(c.SupportedBy) > MaxStructuredClaims:
		return fmt.Errorf("candidates[%d] names %d supporting claims, limit %d", i, len(c.SupportedBy), MaxStructuredClaims)
	}
	if err := checkStructuredPlaces(fmt.Sprintf("candidates[%d]", i), c.Place, c.ReportPlace); err != nil {
		return err
	}
	return resolves(fmt.Sprintf("candidates[%d] supported_by", i), c.SupportedBy, claims)
}

func validateStructuredClaim(i int, c StructuredClaim) error {
	switch {
	case blank(c.Text) || len(c.Text) > MaxStructuredTextBytes:
		return fmt.Errorf("claims[%d] states its text, at most %d bytes", i, MaxStructuredTextBytes)
	case len(c.Cites) > MaxCitesPerClaim:
		return fmt.Errorf("claims[%d] cites %d places, limit %d", i, len(c.Cites), MaxCitesPerClaim)
	}
	for j, ct := range c.Cites {
		switch {
		case !ValidCitationKind(ct.Kind):
			return fmt.Errorf("claims[%d] cites[%d] kind %q is not one of %v", i, j, clip(string(ct.Kind), 64), AllCitationKinds())
		case blank(ct.Ref) || len(ct.Ref) > MaxCitationRefBytes:
			return fmt.Errorf("claims[%d] cites[%d] states a ref, at most %d bytes", i, j, MaxCitationRefBytes)
		case !bounded(MaxCitationClaimBytes, ct.Quote, ct.Member):
			return fmt.Errorf("claims[%d] cites[%d] quote or member is over %d bytes", i, j, MaxCitationClaimBytes)
		}
	}
	return nil
}

func validateStructuredTest(i int, t StructuredTest, cands, claims, looks map[string]bool) error {
	if err := CheckTestShape(fmt.Sprintf("tests[%d]", i), t.Between, len(t.Results), func(j int) string { return t.Results[j].Candidate }); err != nil {
		return err
	}
	switch {
	case t.Lookup != "" && !looks[t.Lookup]:
		return fmt.Errorf("tests[%d] names lookup %q, which the answer does not state", i, clip(t.Lookup, 64))
	case t.Observed != "" && !claims[t.Observed]:
		return fmt.Errorf("tests[%d] names claim %q, which the answer does not state", i, clip(t.Observed, 64))
	}
	if err := resolves(fmt.Sprintf("tests[%d] between", i), t.Between, cands); err != nil {
		return err
	}
	for j, r := range t.Results {
		if !slices.Contains(AllTestedOutcomes(), r.Result) || r.Result == TestedUnknown {
			return fmt.Errorf("tests[%d].results[%d] result %q is not one of %v", i, j, clip(string(r.Result), 64), declared(AllTestedOutcomes()))
		}
	}
	return nil
}

func IDSet[T any](what string, list []T, id func(T) string) (map[string]bool, error) {
	out := make(map[string]bool, len(list))
	for i, v := range list {
		switch s := id(v); {
		case !ValidStructuredID(s):
			return nil, fmt.Errorf("%s[%d] states a printable id, at most %d bytes", what, i, MaxStructuredIDBytes)
		case out[s]:
			return nil, fmt.Errorf("%s[%d] repeats id %q", what, i, clip(s, 64))
		default:
			out[s] = true
		}
	}
	return out, nil
}

func resolves(field string, refs []string, known map[string]bool) error {
	for _, r := range refs {
		if !known[r] {
			return fmt.Errorf("%s names %q, which the answer does not state", field, clip(r, 64))
		}
	}
	return nil
}

func bounded(limit int, vs ...string) bool {
	return !slices.ContainsFunc(vs, func(v string) bool { return len(v) > limit })
}

var errStructuredBefore = errors.New("answer carries structured fields, which no contract version before " + StructuredFrom + " names")
