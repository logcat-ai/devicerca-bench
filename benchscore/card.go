// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

type ReportCard struct {
	CatalogVersion string `json:"catalog_version"`

	Ruler Ruler `json:"ruler"`

	Concurrency []int `json:"concurrency,omitempty"`

	SourceGrounding SourceGrounding `json:"source_grounding,omitempty"`

	Totals KeyedTally `json:"totals"`

	TierTotals []TierTally `json:"tier_totals,omitempty"`

	Absences AbsenceTally `json:"absences"`

	GridTally

	ClaimTiers []ClaimTierTally `json:"claim_tiers,omitempty"`
	Surfaces   []SurfaceCard    `json:"surfaces"`

	Beside []ReportCard `json:"beside,omitempty"`

	CauseAgreementDerived bool `json:"cause_agreement_derived"`

	Consistency *Consistency `json:"consistency,omitempty"`
}

func BuildCardBeside(items []ScoredItem, reports []GradedReport, beside ...[]ScoredItem) (ReportCard, error) {
	head, err := BuildCard(items, reports)
	if err != nil || len(beside) == 0 {
		return head, err
	}
	ids := func(its []ScoredItem) []string {
		out := make([]string, len(its))
		for i, it := range its {
			out[i] = it.Score.ItemID
		}
		slices.Sort(out)
		return out
	}
	headV, _ := rulesVersion(head.Ruler.Rules)
	seen := map[string]bool{head.Ruler.Rules: true}
	for _, b := range beside {
		c, err := BuildCard(b, nil)
		if err != nil {
			return ReportCard{}, err
		}
		v, _ := rulesVersion(c.Ruler.Rules)
		switch {

		case rulesPinOf(v) != "" && rulesPinOf(headV) != "" && (c.Ruler.RulesPin == "") != (head.Ruler.RulesPin == ""):
			return ReportCard{}, fmt.Errorf("the card under %s is pinned %s and the headline under %s is pinned %s: rescore the unpinned one so every card on the page names its rule set",
				c.Ruler.Rules, shortDigest(c.Ruler.RulesPin), head.Ruler.Rules, shortDigest(head.Ruler.RulesPin))
		case seen[c.Ruler.Rules] || v >= headV:
			return ReportCard{}, fmt.Errorf("a card beside rules %s is under %s: each card beside a headline is under its own, older rules", head.Ruler.Rules, c.Ruler.Rules)
		case c.Ruler.KeySet != head.Ruler.KeySet || c.Ruler.KeySetSHA256 != head.Ruler.KeySetSHA256:
			return ReportCard{}, fmt.Errorf("the card under %s is of key set %q, the headline's of %q", c.Ruler.Rules, clip(c.Ruler.KeySet, 64), clip(head.Ruler.KeySet, 64))
		case !slices.Equal(ids(b), ids(items)):
			return ReportCard{}, fmt.Errorf("the card under %s scores other items than the headline's", c.Ruler.Rules)
		}
		seen[c.Ruler.Rules] = true

		c.Consistency = nil
		head.Beside = append(head.Beside, c)
	}
	slices.SortFunc(head.Beside, newestFirst)
	return head, nil
}

func newestFirst(a, b ReportCard) int {
	va, _ := rulesVersion(a.Ruler.Rules)
	vb, _ := rulesVersion(b.Ruler.Rules)
	return cmp.Compare(vb, va)
}

type TierTally struct {
	Source KeySource `json:"source"`
	KeyedTally
}

func sortTiers(tiers iter.Seq[KeySource]) []KeySource {
	roster := AllKeySources()
	rank := func(s KeySource) int {
		if i := slices.Index(roster, s); i >= 0 {
			return i
		}
		return len(roster)
	}
	return slices.SortedFunc(tiers, func(a, b KeySource) int {
		if c := rank(a) - rank(b); c != 0 {
			return c
		}
		return strings.Compare(string(a), string(b))
	})
}

func tiersOf(m map[KeySource]*KeyedTally) []TierTally {
	var out []TierTally
	for _, s := range sortTiers(maps.Keys(m)) {
		out = append(out, TierTally{Source: s, KeyedTally: *m[s]})
	}
	return out
}

type KeyedTally struct {
	Items    int                 `json:"items"`
	Graded   int                 `json:"graded"`
	Outcomes map[ItemOutcome]int `json:"outcomes,omitempty"`

	NoAnswers map[string]int `json:"no_answers,omitempty"`

	Cause      AxisTally          `json:"cause"`
	Origin     AxisTally          `json:"origin"`
	FactsItems FactsTally         `json:"facts_items"`
	Mechanism  map[Relation]int   `json:"mechanism,omitempty"`
	Locus      map[Relation]int   `json:"locus,omitempty"`
	Facts      map[FactResult]int `json:"facts,omitempty"`

	Unverified map[RerunOutcome]int `json:"unverified,omitempty"`

	RerunRevised int `json:"rerun_revised_facts"`

	CauseApart map[CauseAgreement]*AxisTally `json:"cause_apart,omitempty"`

	CauseGrounding GroundingTally `json:"cause_grounding"`

	FurtherMatched int `json:"further_matched,omitempty"`
	FurtherOf      int `json:"further_of,omitempty"`

	PartsMatched int `json:"parts_matched,omitempty"`
	Parts        int `json:"parts,omitempty"`

	ExtraFindings  int `json:"extra_findings"`
	Uncited        int `json:"uncited"`
	VocabularyGaps int `json:"vocabulary_gaps"`

	KindsNotCarried int `json:"kinds_not_carried,omitempty"`

	Hypotheses *HypothesisTally `json:"hypotheses"`

	FactsNotAsked int `json:"graded_items_facts_not_asked"`

	Contract ContractTally `json:"contract"`

	Fix *FixTally `json:"fix,omitempty"`
}

type FixTally struct {
	Graded             int                 `json:"graded"`
	Unrecorded         int                 `json:"unrecorded"`
	Keyed              int                 `json:"keyed"`
	KeyLacksFixElement int                 `json:"key_lacks_fix_element"`
	PointHalves        int                 `json:"point_halves"`
	Full               int                 `json:"full"`
	Half               int                 `json:"half"`
	HalfBy             map[PlaceCredit]int `json:"half_by,omitempty"`
	RightHalves        int                 `json:"right_halves"`
	RightFull          int                 `json:"right_full"`
	RightHalf          int                 `json:"right_half"`
	RightHalfBy        map[PlaceCredit]int `json:"right_half_by,omitempty"`
	RightAllOrNothing  int                 `json:"right_all_or_nothing"`

	Cleared int `json:"cleared,omitempty"`

	ByLevel map[DifficultyLevel]*FixTally `json:"by_difficulty_level,omitempty"`
}

func (f *FixTally) add(sc ItemScore, level DifficultyLevel) {
	if f.ByLevel == nil {
		f.ByLevel = map[DifficultyLevel]*FixTally{}
	}
	if f.ByLevel[level] == nil {
		f.ByLevel[level] = &FixTally{}
	}
	f.ByLevel[level].count(sc)
	f.count(sc)
}

func (f *FixTally) count(sc ItemScore) {
	if sc.Fix == nil {
		f.Unrecorded++
		return
	}
	if f.HalfBy == nil {
		f.HalfBy, f.RightHalfBy = map[PlaceCredit]int{}, map[PlaceCredit]int{}
	}
	f.Graded++
	f.RightAllOrNothing += count(sc.Correct)
	f.Cleared += count(sc.Fix.Place == PlaceCreditDeviceCleared)
	tier := func(points float64, halves, full, half *int, by map[PlaceCredit]int) {
		switch points {
		case 1:
			*full, *halves = *full+1, *halves+2
		case 0.5:
			*half, *halves = *half+1, *halves+1
			by[sc.Fix.Place]++
		}
	}
	tier(sc.Fix.Right, &f.RightHalves, &f.RightFull, &f.RightHalf, f.RightHalfBy)
	if sc.Fix.KeyLacksFixElement {
		f.KeyLacksFixElement++
		return
	}
	f.Keyed++
	tier(sc.Fix.Points, &f.PointHalves, &f.Full, &f.Half, f.HalfBy)
}

func (f FixTally) Line() string {
	cleared := ""
	if f.Cleared > 0 {
		cleared = fmt.Sprintf(" cleared=%d", f.Cleared)
	}
	return fmt.Sprintf("fix_headline points=%s/%d full=%d half=%d zero=%d from_half=%s half_by=%s key_lacks_fix_element=%d "+
		"right_points=%s/%d right_full=%d right_half=%d right_zero=%d right_from_half=%s right_half_by=%s right_all_or_nothing=%d/%d unrecorded=%d%s",
		HalfPoints(f.PointHalves), f.Keyed, f.Full, f.Half, f.Keyed-f.Full-f.Half, HalfPoints(f.Half), counts(f.HalfBy), f.KeyLacksFixElement,
		HalfPoints(f.RightHalves), f.Graded, f.RightFull, f.RightHalf, f.Graded-f.RightFull-f.RightHalf, HalfPoints(f.RightHalf), counts(f.RightHalfBy),
		f.RightAllOrNothing, f.Graded, f.Unrecorded, cleared)
}

func (f *FixTally) levelsRated() bool {
	if f == nil {
		return false
	}
	for l, t := range f.ByLevel {
		if l != DifficultyLevelUnrated && t.Graded > 0 {
			return true
		}
	}
	return false
}

func (rc *ReportCard) settleFixLevels() {
	if rc.Totals.Fix.levelsRated() {
		return
	}
	drop := func(t *KeyedTally) {
		if t.Fix != nil {
			t.Fix.ByLevel = nil
		}
	}
	drop(&rc.Totals)
	for i := range rc.TierTotals {
		drop(&rc.TierTotals[i].KeyedTally)
	}
	for i := range rc.Surfaces {
		drop(&rc.Surfaces[i].KeyedTally)
		for j := range rc.Surfaces[i].Tiers {
			drop(&rc.Surfaces[i].Tiers[j].KeyedTally)
		}
	}
}

func (f FixTally) levelLines() []string {
	var out []string
	for _, l := range AllDifficultyLevels() {
		if t := f.ByLevel[l]; t != nil {
			out = append(out, fmt.Sprintf("fix_by_difficulty level=%s points=%s/%d key_lacks_fix_element=%d right_points=%s/%d right_all_or_nothing=%d/%d unrecorded=%d",
				l, HalfPoints(t.PointHalves), t.Keyed, t.KeyLacksFixElement, HalfPoints(t.RightHalves), t.Graded, t.RightAllOrNothing, t.Graded, t.Unrecorded))
		}
	}
	return out
}

func HalfPoints(h int) string { return fmt.Sprintf("%d.%d", h/2, 5*(h%2)) }

type ContractTally struct {
	Levels            map[string]int         `json:"levels,omitempty"`
	Chain             map[ChainOutcome]int   `json:"chain,omitempty"`
	ChainMatched      int                    `json:"chain_matched"`
	ChainKeyed        int                    `json:"chain_keyed"`
	ChainRoots        int                    `json:"chain_roots"`
	FixTarget         map[FixTargetMatch]int `json:"fix_target,omitempty"`
	FixTargetsOffered int                    `json:"fix_targets_offered"`
	FixNamed          map[FixNamed]int       `json:"fix_named,omitempty"`
}

func (b *ContractTally) add(d *ContractDetail) {
	if d == nil {
		return
	}
	if b.Levels == nil {
		b.Levels, b.Chain, b.FixTarget, b.FixNamed = map[string]int{}, map[ChainOutcome]int{}, map[FixTargetMatch]int{}, map[FixNamed]int{}
	}
	b.Levels[d.Level]++
	b.Chain[d.Chain.Outcome]++
	b.ChainMatched, b.ChainKeyed = b.ChainMatched+d.Chain.Matched, b.ChainKeyed+d.Chain.Keyed
	b.ChainRoots += count(d.Chain.RootMatched)
	b.FixTarget[d.FixTarget]++
	b.FixTargetsOffered += d.FixTargetsOffered
	b.FixNamed[d.FixNamed]++
}

func (b ContractTally) Line() string {
	word := func(s string) string { return cmp.Or(s, "unknown") }
	levels := map[string]int{}
	for k, n := range b.Levels {
		levels[word(k)] += n
	}
	chain, target, named := map[string]int{}, map[string]int{}, map[string]int{}
	for k, n := range b.Chain {
		chain[word(string(k))] += n
	}
	for k, n := range b.FixTarget {
		target[word(string(k))] += n
	}
	for k, n := range b.FixNamed {
		named[word(string(k))] += n
	}
	return fmt.Sprintf("contract levels=%s chain=%s chain_steps=%d/%d chain_roots=%d/%d fix_target=%s fix_targets_offered=%d fix_named=%s",
		counts(levels), counts(chain), b.ChainMatched, b.ChainKeyed, b.ChainRoots, b.Chain[ChainMeasured], counts(target), b.FixTargetsOffered, counts(named))
}

type HypothesisTally struct {
	Right   int `json:"right"`
	Offered int `json:"offered"`
}

func (h *HypothesisTally) String() string {
	if h == nil {
		return "n/a"
	}
	return fmt.Sprintf("%d/%d", h.Right, h.Offered)
}

func (t *KeyedTally) measuredUnder(ruler Ruler) {
	if rulesFrom(ruler.Rules, hypothesesFrom) {
		t.Hypotheses = &HypothesisTally{}
	}
	if rulesFrom(ruler.Rules, fixVerdictsFrom) {
		t.Fix = &FixTally{}
	}
}

func (t KeyedTally) factShare() string { return share(t.Facts[FactResultCorrect], sum(t.Facts)) }

type AxisTally struct {
	Items   int `json:"items"`
	Graded  int `json:"graded"`
	Correct int `json:"correct"`

	CorrectByAlternate int                `json:"correct_by_alternate,omitempty"`
	Commitments        map[Commitment]int `json:"commitments,omitempty"`

	CommittedWrong int `json:"committed_wrong"`
}

func (a AxisTally) committedWrong() (int, bool) {
	return a.CommittedWrong, a.Commitments[CommitmentUnknown] == 0
}

func (a AxisTally) MarshalJSON() ([]byte, error) {
	type plain AxisTally
	out := struct {
		plain
		CommittedWrong *int `json:"committed_wrong"`
	}{plain: plain(a)}
	if n, ok := a.committedWrong(); ok {
		out.CommittedWrong = &n
	}
	return json.Marshal(out)
}

type FactsTally struct {
	Items        int `json:"items"`
	Graded       int `json:"graded"`
	Unverified   int `json:"unverified"`
	NotAsked     int `json:"not_asked"`
	FactsCorrect int `json:"facts_correct"`
	FactsAsked   int `json:"facts_asked"`
}

func (t *KeyedTally) add(axis Axis, it ScoredItem, headline bool, grounding Grounding) {
	sc := it.Score
	if t.Outcomes == nil {
		t.Outcomes, t.Mechanism, t.Locus, t.Facts = map[ItemOutcome]int{}, map[Relation]int{}, map[Relation]int{}, map[FactResult]int{}
		t.Unverified, t.NoAnswers = map[RerunOutcome]int{}, map[string]int{}
	}
	t.Items++
	t.Outcomes[sc.Outcome]++
	if sc.Outcome == OutcomeFailed {
		t.NoAnswers[sc.NoAnswer.String()]++
	}
	graded := CountsTowardCorrectness(sc.Outcome)
	switch {
	case axis == AxisCause && headline:
		t.Cause.add(sc, graded)
		if t.CauseGrounding != nil && graded && sc.Correct {
			t.CauseGrounding[grounding]++
		}
		if t.Fix != nil && graded {
			t.Fix.add(sc, it.Level)
		}
	case axis == AxisCause:
		if t.CauseApart == nil {
			t.CauseApart = map[CauseAgreement]*AxisTally{}
		}
		if t.CauseApart[it.Agreement] == nil {
			t.CauseApart[it.Agreement] = &AxisTally{}
		}
		t.CauseApart[it.Agreement].add(sc, graded)
	case axis == AxisOrigin:
		t.Origin.add(sc, graded)
	case axis == AxisFacts:
		t.FactsItems.add(sc, graded)
	}
	if !graded {
		return
	}
	t.Graded++
	t.Contract.add(sc.Contract)
	t.Mechanism[sc.Mechanism]++
	t.Locus[sc.Locus]++
	for _, f := range sc.Facts {
		if f.Graded() {
			t.Facts[f.Result]++
		} else {
			t.Unverified[f.Rerun]++
		}
	}
	t.RerunRevised += it.RerunRevised
	t.FurtherMatched += sc.FurtherMatched
	t.FurtherOf += sc.FurtherOf
	t.PartsMatched += sc.PartsMatched
	t.Parts += sc.Parts
	t.ExtraFindings += sc.ExtraFindings
	t.Uncited += count(sc.Uncited)
	t.VocabularyGaps += count(sc.VocabularyGap)
	t.KindsNotCarried += count(sc.KindNotCarried)
	if h := sc.Hypothesis; h != nil && t.Hypotheses != nil {
		t.Hypotheses.Offered++
		t.Hypotheses.Right += count(h.Right)
	}
	t.FactsNotAsked += count(sc.FactsNotAsked)
}

func count(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (a *AxisTally) add(sc ItemScore, graded bool) {
	a.Items++
	if !graded {
		return
	}
	if a.Commitments == nil {
		a.Commitments = map[Commitment]int{}
	}
	a.Graded++
	a.Commitments[sc.Commitment]++
	switch {
	case sc.Correct:
		a.Correct++
		if sc.MechanismMatched == MechanismMatchedAlternate {
			a.CorrectByAlternate++
		}
	case sc.Commitment == CommitmentCommitted:
		a.CommittedWrong++
	}
}

func (f *FactsTally) add(sc ItemScore, graded bool) {
	f.Items++
	switch {
	case !graded:
		return
	case sc.FactsNotAsked:
		f.NotAsked++
		return
	case !slices.ContainsFunc(sc.Facts, FactScore.Graded):
		f.Unverified++
		return
	}
	f.Graded++
	for _, fs := range sc.Facts {
		if !fs.Graded() {
			continue
		}
		f.FactsAsked++
		if fs.Result == FactResultCorrect {
			f.FactsCorrect++
		}
	}
}

func rulerOf(items []ScoredItem) (Ruler, error) {
	o := oneRuler{keySet: true}
	for _, it := range items {
		sr, what := it.Score.Ruler, fmt.Sprintf("item %q", clip(it.Score.ItemID, 80))
		if !KnownRules(sr.Rules) {
			return Ruler{}, fmt.Errorf("%s was scored under rules %q, which no version up to %s names", what, clip(sr.Rules, 64), ScoringRules)
		}
		if err := o.add(what, sr); err != nil {
			return Ruler{}, fmt.Errorf("%w; score every item under one ruler", err)
		}
	}
	return o.first, nil
}

type SurfaceCard struct {
	Surface Surface `json:"surface,omitempty"`

	Kind    ItemKind  `json:"kind,omitempty"`
	Members []Surface `json:"members,omitempty"`

	KeyedTally

	Tiers    []TierTally             `json:"tiers,omitempty"`
	Verdicts map[ClaimVerdict]int    `json:"verdicts,omitempty"`
	Classes  map[ClaimErrorClass]int `json:"classes,omitempty"`

	Inherited map[ClaimErrorClass]int `json:"inherited,omitempty"`
	Reports   int                     `json:"reports"`

	Absences AbsenceTally `json:"absences"`
	GridTally

	ClaimTiers []ClaimTierTally `json:"claim_tiers,omitempty"`
	Agreement  Agreement        `json:"agreement"`

	Flagged bool `json:"flagged"`
}

type ScoredItem struct {
	Surface      Surface
	Kind         ItemKind
	Members      []Surface
	Source       KeySource
	Score        ItemScore
	RerunRevised int

	Agreement CauseAgreement

	Report string

	Question, QuestionByRef string

	KeyMechanism Mechanism

	Set string

	Generation *Generation

	Level DifficultyLevel
}

func (it ScoredItem) keySet() string {
	if it.Set != "" {
		return it.Set
	}
	return it.Score.Ruler.KeySet
}

func (it ScoredItem) key() [2]string { return [2]string{it.keySet(), it.Score.ItemID} }

func (it ScoredItem) onHeadline(derived bool) bool {
	return !derived || it.Agreement.headlines(it.Score.Ruler.Rules)
}

func ScoredItemFor(k Key, sc ItemScore) ScoredItem {
	if !k.Shape().IsBundle() {
		return ScoredItem{Surface: k.Surface, Kind: k.Kind, Source: k.Source, Score: sc, KeyMechanism: k.Mechanism, Level: k.DifficultyLevel}
	}
	members := make([]Surface, len(k.Members))
	for i, m := range k.Members {
		members[i] = m.Surface
	}
	slices.Sort(members)
	return ScoredItem{Kind: k.Kind, Members: members, Source: k.Source, Score: sc, KeyMechanism: k.Mechanism, Level: k.DifficultyLevel}
}

func rowID(s Surface, kind ItemKind, members []Surface) string {
	if len(members) == 0 {
		return string(s)
	}
	return string(kind) + ":" + joinSurfaces(members)
}

func rowOf(s Surface, kind ItemKind, members []Surface) (Surface, ItemKind, []Surface) {
	if len(members) == 0 {
		return s, "", nil
	}
	return "", kind, slices.Clone(members)
}

func joinSurfaces(members []Surface) string {
	parts := make([]string, len(members))
	for i, m := range members {
		parts[i] = string(m)
	}
	return strings.Join(parts, "+")
}

type GradedReport struct {
	Adjudicated   GradeSet
	First, Second GradeSet
}

func ValidateGradedReports(reports []GradedReport) error {
	seen := map[string]bool{}
	for _, r := range reports {
		for _, s := range []GradeSet{r.Adjudicated, r.First, r.Second} {
			if err := ValidateGradeSet(s); err != nil {
				return fmt.Errorf("%s: %w", clip(s.Grader, 64), err)
			}
		}
		if err := ValidateComparedGrades(r.First, r.Second); err != nil {
			return err
		}
		if r.First.Report != r.Adjudicated.Report || r.First.Surface != r.Adjudicated.Surface {
			return errors.New("the adjudicated set grades another report")
		}
		if err := adjudicationFollows(r); err != nil {
			return fmt.Errorf("report %q: %w", clip(r.Adjudicated.Report, 64), err)
		}
		if seen[r.Adjudicated.Report] {
			return fmt.Errorf("report %q is counted twice", clip(r.Adjudicated.Report, 64))
		}
		seen[r.Adjudicated.Report] = true
	}
	return nil
}

func adjudicationFollows(r GradedReport) error {
	first, second, adj := gradesByClaim(r.First), gradesByClaim(r.Second), gradesByClaim(r.Adjudicated)
	for _, a := range r.First.Grades {
		if _, both := second[a.ClaimID]; both {
			if _, ok := adj[a.ClaimID]; !ok {
				return fmt.Errorf("claim %q: both graders graded it and the adjudicated set leaves it out", clip(a.ClaimID, 64))
			}
		}
	}
	for _, g := range r.Adjudicated.Grades {
		a, okA := first[g.ClaimID]
		b, okB := second[g.ClaimID]
		switch {
		case !okA && !okB:
			return fmt.Errorf("claim %q: neither grader graded it, so there is nothing to adjudicate", clip(g.ClaimID, 64))
		case !okA || !okB:
			continue
		case g.Verdict == a.Verdict || g.Verdict == b.Verdict:
		case a.Verdict == b.Verdict:
			return fmt.Errorf("claim %q: both graders said %s, the adjudicated set says %s", clip(g.ClaimID, 64), a.Verdict, g.Verdict)
		case blank(g.Note):
			return fmt.Errorf("claim %q: the graders said %s and %s; an adjudicated %s needs a note saying why neither", clip(g.ClaimID, 64), a.Verdict, b.Verdict, g.Verdict)
		}
		if !blank(g.Note) {
			continue
		}
		for _, f := range []struct {
			name      string
			a, b, adj any
		}{
			{"class", a.Class, b.Class, g.Class},
			{"inherits_from", a.InheritsFrom, b.InheritsFrom, g.InheritsFrom},
			{"self_contradiction", a.SelfContradiction, b.SelfContradiction, g.SelfContradiction},
			{"confidence_mismatch", a.ConfidenceMismatch, b.ConfidenceMismatch, g.ConfidenceMismatch},
		} {
			if f.a == f.b && f.adj != f.a {
				return fmt.Errorf("claim %q: both graders gave %s %v, the adjudicated set gives %v with no note saying why", clip(g.ClaimID, 64), f.name, f.a, f.adj)
			}
		}
	}
	return nil
}

func gradesByClaim(s GradeSet) map[string]ClaimGrade {
	m := make(map[string]ClaimGrade, len(s.Grades))
	for _, g := range s.Grades {
		m[g.ClaimID] = g
	}
	return m
}

func BuildCard(items []ScoredItem, reports []GradedReport) (ReportCard, error) {
	ruler, err := rulerOf(items)
	if err != nil {
		return ReportCard{}, err
	}
	return buildCard(ruler, items, reports)
}

func buildCard(ruler Ruler, items []ScoredItem, reports []GradedReport) (ReportCard, error) {

	type row struct {
		*SurfaceCard
		tiers  map[KeySource]*KeyedTally
		claims claimTiers
	}

	grades := map[string]map[string]ClaimGrade{}
	for _, r := range reports {
		byID := map[string]ClaimGrade{}
		for _, g := range r.Adjudicated.Grades {
			byID[g.ClaimID] = g
		}
		grades[r.Adjudicated.Report] = byID
	}
	measure := func(t *KeyedTally) {
		t.measuredUnder(ruler)
		if len(reports) > 0 {
			t.CauseGrounding = GroundingTally{}
		}
	}
	byRow := map[string]*row{}
	card := func(s Surface, kind ItemKind, members []Surface) *row {
		id := rowID(s, kind, members)
		if c, ok := byRow[id]; ok {
			return c
		}
		c := &SurfaceCard{Verdicts: map[ClaimVerdict]int{}, Classes: map[ClaimErrorClass]int{}, Inherited: map[ClaimErrorClass]int{}}
		measure(&c.KeyedTally)
		c.Surface, c.Kind, c.Members = rowOf(s, kind, members)
		byRow[id] = &row{c, map[KeySource]*KeyedTally{}, claimTiers{}}
		return byRow[id]
	}
	derived, err := checkAgreements(items)
	if err != nil {
		return ReportCard{}, err
	}
	grounding, err := sourceGroundingOf(items)
	if err != nil {
		return ReportCard{}, err
	}

	out := ReportCard{CatalogVersion: ClaimCatalogVersion, Ruler: ruler, Concurrency: concurrencies(items), SourceGrounding: grounding,
		CauseAgreementDerived: derived, Consistency: NotMeasuredConsistency()}
	measure(&out.Totals)
	totalTiers := map[KeySource]*KeyedTally{}
	tier := func(m map[KeySource]*KeyedTally, s KeySource) *KeyedTally {
		if m[s] == nil {
			m[s] = &KeyedTally{}
			measure(m[s])
		}
		return m[s]
	}
	for _, it := range items {
		axis := it.Kind.Axis()
		if axis == AxisUnknown {
			return ReportCard{}, fmt.Errorf("item %q is of kind %q, which grades no axis the card counts", clip(it.Score.ItemID, 80), clip(string(it.Kind), 64))
		}
		if err := it.Score.Check(it.Kind); err != nil {
			return ReportCard{}, fmt.Errorf("item %q: %w", clip(it.Score.ItemID, 80), err)
		}
		for _, f := range it.Score.Facts {
			if err := checkFactScore(f, it.Score); err != nil {
				return ReportCard{}, fmt.Errorf("item %q: %w", clip(it.Score.ItemID, 80), err)
			}
		}
		r := card(it.Surface, it.Kind, it.Members)
		headline := it.onHeadline(derived)
		grounding := groundingOf(it.Score, it.KeyMechanism, grades[it.Report])
		r.add(axis, it, headline, grounding)
		out.Totals.add(axis, it, headline, grounding)
		tier(r.tiers, it.Source).add(axis, it, headline, grounding)
		tier(totalTiers, it.Source).add(axis, it, headline, grounding)
	}
	out.TierTotals = tiersOf(totalTiers)
	grids := gridsOf(items)

	reportTier := map[string]KeySource{}
	for _, it := range items {
		if it.Report != "" {
			reportTier[it.Report] = it.Source
		}
	}
	totalClaims := claimTiers{}
	for _, r := range reports {
		c := card(r.Adjudicated.Surface, "", nil)
		c.Reports++
		var absences []string
		grid := grids[r.Adjudicated.Report]
		if grid != nil {
			absences = grid.Absences
		}
		c.Absences.add(r.Adjudicated.Grades, absences)
		out.Absences.add(r.Adjudicated.Grades, absences)
		read, err := readGrid(r, grid)
		if err != nil {
			return ReportCard{}, err
		}
		c.GridTally.count(read)
		out.GridTally.count(read)
		tier := unmappedTier
		if s, ok := reportTier[r.Adjudicated.Report]; ok {
			tier = string(s)
		}
		c.claims.add(tier, r, read)
		totalClaims.add(tier, r, read)
		for _, g := range r.Adjudicated.Grades {
			c.Verdicts[g.Verdict]++
			switch {
			case g.Class == ClaimErrorUnknown:
			case g.InheritsFrom != "":
				c.Inherited[g.Class]++
			default:
				c.Classes[g.Class]++
			}
		}
		ag := CompareGrades(r.First, r.Second)
		c.Agreement.add(ag)
		c.Flagged = c.Flagged || !ag.WithinBand()
	}
	out.GridTally.measured()
	out.ClaimTiers = totalClaims.sorted()
	for _, id := range slices.Sorted(maps.Keys(byRow)) {
		r := byRow[id]
		r.Tiers = tiersOf(r.tiers)
		r.ClaimTiers = r.claims.sorted()
		r.GridTally.measured()
		out.Surfaces = append(out.Surfaces, *r.SurfaceCard)
	}
	out.settleFixLevels()
	return out, nil
}

func (rc ReportCard) Lines() []string {
	var out []string
	if rc.Totals.Items > 0 {
		out = append(out, rc.Ruler.Line(), concurrencyLine(rc.Concurrency))
		if l := groundingLine(rc.SourceGrounding); l != "" {
			out = append(out, l)
		}
		switch {
		case rc.CauseAgreementDerived && rulesFrom(rc.Ruler.Rules, reviewedKeysFrom):
			out = append(out, "headline cause counts only items whose independent key authors agree (at the key's place or a place all of them state), "+
				"one blind author keyed (single_author, uncontested but unconfirmed), a construction made, or whose key the operator reviewed "+
				"(operator_reviewed, whatever its authors read); contested items apart; facts only facts their re-run reproduced")
		case rc.CauseAgreementDerived && GradesAtSharedPlace(rc.Ruler.Rules):
			out = append(out, "headline cause counts only items whose independent key authors agree (at the key's place or a place all of them state), "+
				"one blind author keyed (single_author, uncontested but unconfirmed), or a construction made; contested items apart; "+
				"facts only facts their re-run reproduced")
		case rc.CauseAgreementDerived:
			out = append(out, "headline cause counts only items whose independent key authors agree at the key's place, "+
				"or one blind author keyed (single_author, uncontested but unconfirmed); contested, shared-place and constructed items apart "+
				"(those two are headline policies of rules v9); facts only facts their re-run reproduced")
		}
	}
	for _, c := range rc.Surfaces {
		row := "surface=" + string(c.Surface)
		if len(c.Members) > 0 {
			row = fmt.Sprintf("kind=%s members=%s", c.Kind, joinSurfaces(c.Members))
		}
		if c.Items > 0 {
			out = append(out, keyedLines(row, c.KeyedTally)...)
			out = append(out, tierLines(row, c.Tiers)...)
		}
		if c.Reports > 0 {
			out = append(out, fmt.Sprintf("%s reports=%d claims=%s %s classes=%s inherited=%s %s flagged=%t",
				row, c.Reports, counts(c.Verdicts), c.claimShares(), counts(c.Classes), counts(c.Inherited), c.Agreement.Line(), c.Flagged))
			out = append(out, claimTierLines(row, c.ClaimTiers)...)
		}
	}
	if rc.Totals.Items > 0 {
		out = append(out, keyedLines("totals", rc.Totals)...)
		out = append(out, tierLines("totals", rc.TierTotals)...)
	}
	if rc.Absences.Read+rc.Absences.Unread > 0 {
		out = append(out, "totals "+rc.Absences.line())
	}
	if l := rc.GridTally.line(); l != "" {
		out = append(out, "totals"+l)
	}
	if v := rc.Verifiable; v.Read+v.Unread > 0 {
		out = append(out, "totals "+v.line()+" (a claim citing the capture may still be wrong)")
	}
	out = append(out, claimTierLines("totals", rc.ClaimTiers)...)
	if rc.Consistency != nil {
		out = append(out, rc.Consistency.Lines()...)
	}
	for _, b := range rc.Beside {
		for _, l := range b.Lines() {
			out = append(out, "beside "+l)
		}
	}
	return out
}

func (t KeyedTally) apartLine() string {
	var parts []string
	for _, a := range AllCauseAgreements() {
		if x := t.CauseApart[a]; x != nil {
			parts = append(parts, fmt.Sprintf("%s=%s %s_of_items=%s", a, share(x.Correct, x.Graded), a, share(x.Correct, x.Items)))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "cause_outside_headline " + strings.Join(parts, " ")
}

func tierLines(row string, tiers []TierTally) []string {
	var out []string
	for _, t := range tiers {
		out = append(out, keyedLines(row+" tier="+string(t.Source), t.KeyedTally)...)
	}
	return out
}

func keyedLines(row string, t KeyedTally) []string {
	out := []string{row + " " + t.Line(), row + " " + t.unverifiedLine()}

	if t.Fix != nil && t.Fix.Graded > 0 {
		out = append(out, row+" "+t.Fix.Line())
		for _, l := range t.Fix.levelLines() {
			out = append(out, row+" "+l)
		}
	}
	if apart := t.apartLine(); apart != "" {
		out = append(out, row+" "+apart)
	}
	if t.Contract.Levels != nil {
		out = append(out, row+" "+t.Contract.Line())
	}
	return out
}

func (t KeyedTally) unverifiedLine() string {
	items := ""
	if t.FactsItems.Items > 0 {
		items = fmt.Sprintf(" facts_items_unverified=%d", t.FactsItems.Unverified)
	}
	return fmt.Sprintf("unverified_facts=%d unverified_by_outcome=%s%s rerun_revised_facts=%d", sum(t.Unverified), counts(t.Unverified), items, t.RerunRevised)
}

func (c SurfaceCard) claimShares() string {
	return fmt.Sprintf("%s %s%s %s", verdictShares(c.Verdicts), c.Absences.line(), c.GridTally.line(), c.Verifiable.line())
}

func verdictShares(v map[ClaimVerdict]int) string {
	return fmt.Sprintf("%s claims_no_assertion=%d", assertingShares(v, ""), v[ClaimVerdictNoAssertion])
}

func assertingShares(v map[ClaimVerdict]int, suffix string) string {
	n := sum(v) - v[ClaimVerdictNoAssertion]
	return fmt.Sprintf("claims_correct%[4]s=%[1]s claims_partly%[4]s=%[2]s claims_wrong%[4]s=%[3]s",
		share(v[ClaimVerdictCorrect], n), share(v[ClaimVerdictPartly], n), share(v[ClaimVerdictWrong], n), suffix)
}

func claimTierLines(row string, tiers []ClaimTierTally) []string {
	var out []string
	for _, t := range tiers {
		out = append(out, row+" "+t.line())
	}
	return out
}

func (t KeyedTally) Line() string {
	return fmt.Sprintf("items=%d graded=%d%s mechanism=%s locus=%s facts=%s facts_correct=%s graded_items_facts_not_asked=%d further=%d/%d%s",
		t.Items, t.Graded, t.axes(), counts(t.Mechanism), counts(t.Locus), counts(t.Facts),
		t.factShare(), t.FactsNotAsked, t.FurtherMatched, t.FurtherOf, t.recorded())
}

func (t KeyedTally) recorded() string {
	kinds := ""
	if t.KindsNotCarried > 0 {
		kinds = fmt.Sprintf(" kinds_not_carried=%d", t.KindsNotCarried)
	}
	return fmt.Sprintf(" parts=%d/%d extra_findings=%d uncited=%d vocabulary_gaps=%d%s hypotheses=%s no_answer=%s",
		t.PartsMatched, t.Parts, t.ExtraFindings, t.Uncited, t.VocabularyGaps, kinds, t.Hypotheses, counts(t.NoAnswers))
}

func (t KeyedTally) axes() string {
	var b strings.Builder
	for _, a := range []struct {
		name Axis
		t    AxisTally
	}{{AxisCause, t.Cause}, {AxisOrigin, t.Origin}} {
		if a.t.Items > 0 {
			wrong := "n/a"
			if n, ok := a.t.committedWrong(); ok {
				wrong = fmt.Sprint(n)
			}
			fmt.Fprintf(&b, " %s=%s %s_of_items=%s %s_commitments=%s %s_committed_wrong=%s",
				a.name, share(a.t.Correct, a.t.Graded), a.name, share(a.t.Correct, a.t.Items), a.name, counts(a.t.Commitments), a.name, wrong)
			if a.name == AxisCause {
				b.WriteString(t.groundedLine())
			}
		}
	}
	if f := t.FactsItems; f.Items > 0 {
		fmt.Fprintf(&b, " facts_items=%d facts_items_graded=%d facts_items_correct=%s facts_items_not_asked=%d",
			f.Items, f.Graded, share(f.FactsCorrect, f.FactsAsked), f.NotAsked)
	}
	return b.String()
}

func (t KeyedTally) groundedLine() string {
	g := t.CauseGrounding
	if g == nil {
		return " cause_grounded=n/a"
	}
	return fmt.Sprintf(" cause_grounded=%s cause_grounded_of_items=%s cause_right_ungrounded=%d cause_right_grounding_undetermined=%d cause_right_no_committed_fault=%d",
		share(g[GroundingGrounded], t.Cause.Graded), share(g[GroundingGrounded], t.Cause.Items), g[GroundingUngrounded], g[GroundingUndetermined],
		g[GroundingNoCommittedFault])
}

func (r Ruler) Line() string {
	line := fmt.Sprintf("ruler rules=%q key_set=%q key_set_sha256=%q rules_pin=%s read_from=contract", r.Rules, r.KeySet, r.KeySetSHA256, shortDigest(r.RulesPin))
	if ReadsReviewedKeys(r.Rules) {
		line += " review_ledger=" + reviewLedgerWord(r.ReviewLedgerSHA256)
	}
	if r.Composition != "" {
		line += " composition=" + r.Composition
	}
	return line
}

func reviewLedgerWord(d string) string {
	if d == "" {
		return "unrecorded"
	}
	return clip(d, 12)
}

func concurrencies(items []ScoredItem) []int {
	var out []int
	for _, it := range items {
		if c := max(it.Score.Concurrency, 1); !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return out
}

func sourceGroundingOf(items []ScoredItem) (SourceGrounding, error) {
	var mode one[SourceGrounding]
	for _, it := range items {
		if first, from, mixed := mode.add(clip(it.Score.ItemID, 80), it.Score.SourceGrounding); mixed {
			return GroundingOff, fmt.Errorf("item %s's run was made with source grounding %s and item %s's with it %s; one column states one mode",
				clip(it.Score.ItemID, 80), it.Score.SourceGrounding, from, first)
		}
	}
	return mode.value, nil
}

func groundingLine(g SourceGrounding) string {
	if g == GroundingOff {
		return ""
	}
	return "source_grounding=" + g.String()
}

func concurrencyLine(cs []int) string {
	parts := make([]string, len(cs))
	for i, c := range cs {
		parts[i] = fmt.Sprint(c)
	}
	return "concurrency=" + strings.Join(parts, ",")
}

type one[T comparable] struct {
	value T
	from  string
	seen  bool
}

func (o *one[T]) add(what string, v T) (first T, from string, mixed bool) {
	switch {
	case !o.seen:
		o.value, o.from, o.seen = v, what, true
	case v != o.value:
		return o.value, o.from, true
	}
	return o.value, o.from, false
}

func shortDigest(d string) string {
	if d == "" {
		return "unpinned"
	}
	return clip(d, 12)
}

func (a Agreement) Line() string {
	show := func(r float64, ok bool) string {
		if !ok {
			return "n/a"
		}
		return fmt.Sprintf("%.2f", r)
	}
	v, vok := a.VerdictRate()
	c, cok := a.ClassRate()
	cov, covok := a.Coverage()
	return fmt.Sprintf("verdict_agreement=%s(%d) class_agreement=%s(%d) coverage=%s only_first=%d only_second=%d both_no_assertion=%d one_sided_no_assertion=%d",
		show(v, vok), a.Compared, show(c, cok), a.ClassCompared, show(cov, covok), a.OnlyFirst, a.OnlySecond, a.BothNoAssertion, a.OneSidedNoAssertion)
}

func share(n, of int) string {
	r, ok := rate(n, of)
	if !ok {
		return fmt.Sprintf("%d/0(n/a)", n)
	}
	return fmt.Sprintf("%d/%d(%.0f%%)", n, of, 100*r)
}

func sum[K comparable](m map[K]int) int {
	n := 0
	for _, v := range m {
		n += v
	}
	return n
}

func counts[K ~string](m map[K]int) string {
	keys := make([]K, 0, len(m))
	for k, n := range m {
		if n > 0 {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		name := string(k)
		if name == "" {
			name = "unknown"
		}
		parts = append(parts, fmt.Sprintf("%s:%d", name, m[k]))
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, ",")
}
