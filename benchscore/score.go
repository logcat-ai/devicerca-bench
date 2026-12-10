// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const ScoringRules = RulesPrefix + string(rune('0'+currentRules/10)) + string(rune('0'+currentRules%10))

const RulesPrefix = "devicerca-rules/v"

const (
	currentRules             = 33
	rerunsFrom               = 4
	hypothesesFrom           = 5
	formsFrom                = 7
	equivalencesFrom         = 9
	placeTrimsFrom           = 10
	explainedWithinFrom      = 11
	pidNamesFrom             = 12
	finerPlacesFrom          = 12
	logTokensFrom            = 12
	relevelsFrom             = 13
	namesAlikeFrom           = 13
	installPathsFrom         = 13
	noVerdictFrom            = 13
	dedupPartsFrom           = 14
	standInsFrom             = 15
	causePlacesFrom          = 16
	readingGuardsFrom        = 16
	besidePlacesFrom         = 16
	configPlacesFrom         = 17
	fileLevelsFrom           = 18
	sharedSpellingsFrom      = 18
	reviewedKeysFrom         = 18
	mustNamesFrom            = 19
	fixVerdictsFrom          = 20
	victimsEarnNothingFrom   = 21
	reportedEarnsNothingFrom = 21
	workaroundsFrom          = 21
	unmarkedAdjacentHalfFrom = 21
	fileAnyLevelFrom         = 22
	settingIdentityFrom      = 22
	deepestLevelFrom         = 22
	kindGapsFrom             = 22
	qualifiedNamesFrom       = 22
	ownElementsFrom          = 23
	coCausesAnyKindFrom      = 24
	outsidePlacesFrom        = 25
	unnamedOutsideFrom       = 26
	valueFormsFrom           = 27
	entriesFrom              = 27
	deviceClearedFrom        = 28
	resourceNamesFrom        = 29
	repairedDocumentsFrom    = 29
	codebaseLevelsFrom       = 29
	pathPlacesFrom           = 30
	askedUnitsFrom           = 30
	causeRivalsFrom          = 30
	segmentRunsFrom          = 30
	repairedFileFirstFrom    = 30
	alternateNamesFrom       = 31
	captureOutsideFrom       = 32
	pastMemberMatchFrom      = 33
	namedMemberNetworkFrom   = 33
	addressGroupsFrom        = 33
	fieldPrefixesFrom        = 33

	oldestScored = 6
)

var withdrawnRules = map[int]string{
	8: "rules v8 were withdrawn: they changed in place while being built, so a score stamped v8 is not reproducible; rescore under " + RulesPrefix + "9",
}

const (
	_ uint = 99 - currentRules
	_ uint = currentRules - 10
)

func rulesNamed(v int) string { return RulesPrefix + strconv.Itoa(v) }

func ScoredRulesVersions() []string {
	var out []string
	for v := oldestScored; v <= currentRules; v++ {
		if withdrawnRules[v] == "" {
			out = append(out, rulesNamed(v))
		}
	}
	return out
}

func withdrawn(rules string) string {
	if v, ok := rulesVersion(rules); ok {
		return withdrawnRules[v]
	}
	return ""
}

func ResolveRules(named string) (string, error) {
	full := named
	if !strings.HasPrefix(named, RulesPrefix) {
		full = strings.TrimSuffix(RulesPrefix, "v") + named
	}
	if _, err := scoredVersion(full); err != nil {
		return "", err
	}
	return full, nil
}

func scoredVersion(rules string) (int, error) {
	v, ok := rulesVersion(rules)
	if why := withdrawnRules[v]; ok && why != "" {
		return 0, errors.New(why)
	}
	if !ok || v < oldestScored {
		return 0, fmt.Errorf("%q names no scoring rules this scorer reproduces; one of %s", clip(rules, 64), strings.Join(ScoredRulesVersions(), ", "))
	}
	return v, nil
}

func rulesVersion(rules string) (v int, ok bool) {
	if rules == "" {
		return 0, true
	}
	n, ok := versionNumber(RulesPrefix, rules)
	if !ok || n > currentRules {
		return 0, false
	}
	return n, true
}

func versionNumber(prefix, v string) (int, bool) {
	digits, ok := strings.CutPrefix(v, prefix)
	n, err := strconv.Atoi(digits)
	return n, ok && err == nil && n > 0 && strconv.Itoa(n) == digits
}

func KnownRules(rules string) bool {
	_, ok := rulesVersion(rules)
	return ok
}

func rulesFrom(rules string, v int) bool {
	n, ok := rulesVersion(rules)
	return ok && n >= v
}

type Ruler struct {
	Rules  string `json:"rules"`
	KeySet string `json:"key_set"`

	KeySetSHA256 string `json:"key_set_sha256,omitempty"`

	RulesPin string `json:"rules_pin,omitempty"`

	ReviewLedgerSHA256 string `json:"review_ledger_sha256,omitempty"`

	Composition string `json:"composition,omitempty"`
}

func (r Ruler) sameRules(o Ruler) bool {
	return r.Rules == o.Rules && r.RulesPin == o.RulesPin && r.Composition == o.Composition
}

func (r Ruler) sameKeySet(o Ruler) bool {
	return r.KeySet == o.KeySet && r.KeySetSHA256 == o.KeySetSHA256 && r.ReviewLedgerSHA256 == o.ReviewLedgerSHA256
}

func pooledKeySet(sets map[string]Ruler) Ruler {
	if len(sets) == 1 {
		for name, r := range sets {
			return Ruler{KeySet: name, KeySetSHA256: r.KeySetSHA256, ReviewLedgerSHA256: r.ReviewLedgerSHA256}
		}
	}
	freezes, reviews := make(map[string]string, len(sets)), make(map[string]string, len(sets))
	for name, r := range sets {
		freezes[name] = r.KeySetSHA256
		if r.ReviewLedgerSHA256 != "" {
			reviews[name] = r.ReviewLedgerSHA256
		}
	}
	out := Ruler{KeySet: "pool:" + strings.Join(slices.Sorted(maps.Keys(sets)), "+"), KeySetSHA256: ManifestSHA256(freezes)}
	if len(reviews) > 0 {
		out.ReviewLedgerSHA256 = ManifestSHA256(reviews)
	}
	return out
}

func (r Ruler) checkPin() error {
	if r.RulesPin == "" {
		return nil
	}
	if v, ok := rulesVersion(r.Rules); !ok || rulesPinOf(v) != r.RulesPin {
		return fmt.Errorf("rules %q carry pin %s, which is not that version's (%s): it was scored by another rule set under the same name; rescore it",
			clip(r.Rules, 64), shortDigest(r.RulesPin), shortDigest(rulesPinOf(v)))
	}
	return nil
}

func rulerMix(a string, ra Ruler, b string, rb Ruler, keySet bool) error {
	agree := ra.sameRules(rb) && (!keySet || ra.sameKeySet(rb))
	var differ []string
	if ra.Rules != rb.Rules {
		differ = append(differ, fmt.Sprintf("rules %q against %q", clip(ra.Rules, 64), clip(rb.Rules, 64)))
	}
	if ra.RulesPin != rb.RulesPin {
		differ = append(differ, fmt.Sprintf("rules pinned %s against pinned %s (rescore the unpinned or other one so both name one rule set)",
			shortDigest(ra.RulesPin), shortDigest(rb.RulesPin)))
	}
	if keySet && ra.ReviewLedgerSHA256 != rb.ReviewLedgerSHA256 {
		differ = append(differ, fmt.Sprintf("review ledger %s against %s", reviewLedgerWord(ra.ReviewLedgerSHA256), reviewLedgerWord(rb.ReviewLedgerSHA256)))
	}
	if ra.Composition != rb.Composition {
		differ = append(differ, fmt.Sprintf("composition %q against %q", clip(ra.Composition, 64), clip(rb.Composition, 64)))
	}
	if keySet && ra.KeySet != rb.KeySet {
		differ = append(differ, fmt.Sprintf("key set %q against %q", clip(ra.KeySet, 64), clip(rb.KeySet, 64)))
	}
	if keySet && ra.KeySetSHA256 != rb.KeySetSHA256 {
		differ = append(differ, fmt.Sprintf("key set freeze %s against %s", shortDigest(ra.KeySetSHA256), shortDigest(rb.KeySetSHA256)))
	}
	switch {
	case agree && len(differ) == 0:
		return nil
	case len(differ) == 0:
		differ = append(differ, "a ruler field this message does not name")
	}
	return fmt.Errorf("%s and %s were measured with different rulers: %s", a, b, strings.Join(differ, "; "))
}

type oneRuler struct {
	keySet bool
	first  Ruler
	from   string
	seen   bool
}

func (o *oneRuler) add(what string, r Ruler) error {
	if !o.seen {
		o.first, o.from, o.seen = r, what, true
		return nil
	}
	return rulerMix(o.from, o.first, what, r, o.keySet)
}

func newScore(itemID string, v int) ItemScore {
	return ItemScore{ItemID: itemID, Ruler: Ruler{Rules: rulesNamed(v), RulesPin: rulesPinOf(v)}}
}

func UnansweredScoreUnder(rules, itemID string, end NoAnswerEnd, reason string) (ItemScore, error) {
	v, err := scoredVersion(rules)
	if err != nil {
		return ItemScore{}, err
	}
	if !ValidNoAnswerEnd(end) {
		return ItemScore{}, fmt.Errorf("no-answer end %q is none the roster names", clip(string(end), 64))
	}
	sc := newScore(itemID, v)
	sc.Outcome, sc.Reason, sc.NoAnswer = OutcomeFailed, reason, end
	return sc, nil
}

type ItemScore struct {
	ItemID  string      `json:"item_id"`
	Outcome ItemOutcome `json:"outcome"`

	Reason string `json:"reason,omitempty"`

	NoAnswer NoAnswerEnd `json:"no_answer,omitempty"`

	Ruler Ruler `json:"ruler"`

	KeySHA256 string `json:"key_sha256,omitempty"`

	RerunSHA256 string `json:"rerun_sha256,omitempty"`

	Concurrency int `json:"concurrency,omitempty"`

	SourceGrounding SourceGrounding `json:"source_grounding,omitempty"`

	Commitment Commitment `json:"commitment,omitempty"`

	Uncited          bool `json:"uncited,omitempty"`
	HeadlineConflict bool `json:"headline_conflict,omitempty"`

	VocabularyGap bool `json:"vocabulary_gap,omitempty"`

	KindNotCarried bool `json:"kind_not_carried,omitempty"`

	Grounding *CauseGrounding `json:"grounding,omitempty"`

	ClaimGrid *ClaimGrid `json:"claim_grid,omitempty"`

	FactsNotAsked bool `json:"facts_not_asked,omitempty"`

	FactsNotPosted []string `json:"facts_not_posted,omitempty"`

	GradedAt  []string `json:"graded_at,omitempty"`
	Mechanism Relation `json:"mechanism"`

	MechanismMatched MechanismMatched `json:"mechanism_matched,omitempty"`
	Locus            Relation         `json:"locus"`
	LocusMatched     LocusMatched     `json:"locus_matched,omitempty"`

	DeviceCleared bool `json:"device_cleared,omitempty"`

	ConfigVerdictsSHA256 string `json:"config_verdicts_sha256,omitempty"`

	LeadingCause int `json:"leading_cause,omitempty"`

	Facts []FactScore `json:"facts,omitempty"`

	FurtherMatched int `json:"further_matched,omitempty"`
	FurtherOf      int `json:"further_of,omitempty"`

	PartsMatched int `json:"parts_matched,omitempty"`
	Parts        int `json:"parts,omitempty"`

	ExtraFindings int `json:"extra_findings,omitempty"`

	Hypothesis *HypothesisScore `json:"hypothesis,omitempty"`

	Correct bool `json:"correct"`

	MustName *MustNameCheck `json:"must_name,omitempty"`

	Fix *FixVerdict `json:"fix,omitempty"`

	NoVerdict bool `json:"no_verdict,omitempty"`

	Stated *StatedHeadline `json:"stated,omitempty"`

	Contract *ContractDetail `json:"contract,omitempty"`
}

type HypothesisScore struct {
	Mechanism    Relation `json:"mechanism"`
	Locus        Relation `json:"locus"`
	PartsMatched int      `json:"parts_matched,omitempty"`
	Parts        int      `json:"parts,omitempty"`
	Right        bool     `json:"right"`
}

func (sc ItemScore) Check(kind ItemKind) error {
	h := sc.Hypothesis
	pinErr := sc.Ruler.checkPin()
	switch {
	case !ValidItemOutcome(sc.Outcome):
		return fmt.Errorf("outcome %q is none the contract names", clip(string(sc.Outcome), 64))
	case sc.Outcome == OutcomeKeyDefect:
		return errors.New("its key is defective: a key defect is reported, never counted")
	case sc.Ruler.Composition != "":
		return errors.New("it names a composition, which only a composed headline states")
	case !ValidNoAnswerEnd(sc.NoAnswer):
		return fmt.Errorf("no-answer end %q is none the roster names", clip(string(sc.NoAnswer), 64))
	case sc.NoAnswer != NoAnswerEndUnknown && sc.Outcome != OutcomeFailed:
		return fmt.Errorf("it records how a run ended with no answer on an item %s", sc.Outcome)
	case withdrawn(sc.Ruler.Rules) != "":
		return errors.New(withdrawn(sc.Ruler.Rules))
	case pinErr != nil:
		return pinErr
	case sc.Grounding != nil && kind.Axis() != AxisCause:
		return fmt.Errorf("it grounds a cause on a %s item, which grades none", kind)
	case sc.Grounding != nil && sc.Grounding.check() != nil:
		return sc.Grounding.check()
	case sc.ClaimGrid != nil && sc.ClaimGrid.check() != nil:
		return sc.ClaimGrid.check()
	case len(sc.GradedAt) > 0 && (!GradesAtSharedPlace(sc.Ruler.Rules) || kind.Axis() != AxisCause):
		return fmt.Errorf("it was graded at a shared place under rules %q on a %s item, which read none", clip(sc.Ruler.Rules, 64), kind)

	case len(sc.GradedAt) > 4 || slices.ContainsFunc(sc.GradedAt, func(c string) bool { return blank(c) || len(c) > MaxLocusCoordinateBytes }):
		return errors.New("the shared place it was graded at holds a level that is empty or too long, or too many levels")
	case !ValidRelation(sc.Mechanism) || !ValidRelation(sc.Locus):
		return errors.New("its headline holds a relation outside the contract")
	case sc.PartsMatched < 0 || sc.PartsMatched > sc.Parts:
		return fmt.Errorf("its headline names %d of %d parts", sc.PartsMatched, sc.Parts)
	case sc.LocusMatched == LocusMatchedConfiguration && !rulesFrom(sc.Ruler.Rules, configPlacesFrom):
		return fmt.Errorf("it matched a configuration place under rules %q, which grade none", clip(sc.Ruler.Rules, 64))
	case sc.LocusMatched == LocusMatchedPath && (!rulesFrom(sc.Ruler.Rules, pathPlacesFrom) || sc.Locus != RelationExact):
		return fmt.Errorf("it matched a path place under rules %q at %s: only rules v30 or later read one, and only as the key's own place", clip(sc.Ruler.Rules, 64), sc.Locus)
	case sc.ConfigVerdictsSHA256 != "" && (sc.LocusMatched != LocusMatchedConfiguration || !IsSHA256Hex(sc.ConfigVerdictsSHA256)):
		return errors.New("it names an equivalence verdict file beside no configuration match, or not by its digest")
	case sc.LeadingCause < 0 || sc.LeadingCause > MaxLeadingCauses || sc.LeadingCause > 0 && !rulesFrom(sc.Ruler.Rules, equivalencesFrom):
		return fmt.Errorf("it grades its headline against leading cause %d under rules %q", sc.LeadingCause, clip(sc.Ruler.Rules, 64))
	case sc.NoVerdict && (kind.Axis() != AxisFacts || sc.Correct || sc.Outcome != OutcomeGraded || !rulesFrom(sc.Ruler.Rules, noVerdictFrom)):
		return fmt.Errorf("it records no verdict on a %s item scored %s under rules %q: only a graded facts item's score under rules v13 or later does, never beside a correct verdict",
			kind, sc.Outcome, clip(sc.Ruler.Rules, 64))
	case sc.KindNotCarried && (!kind.GradesMechanism() || sc.Mechanism != RelationNotApplicable || sc.Outcome != OutcomeGraded || !rulesFrom(sc.Ruler.Rules, kindGapsFrom)):
		return fmt.Errorf("it leaves a kind ungraded on a %s item under rules %q beside mechanism %s: only a graded cause under rules v22 or later does, its mechanism not applicable",
			kind, clip(sc.Ruler.Rules, 64), sc.Mechanism)
	case sc.DeviceCleared && deviceClearedRefused(kind, sc) != nil:
		return deviceClearedRefused(kind, sc)
	case sc.MustName.check(kind, sc) != nil:
		return sc.MustName.check(kind, sc)
	case sc.Fix.check(kind, sc.Ruler.Rules, sc) != nil:
		return sc.Fix.check(kind, sc.Ruler.Rules, sc)
	case sc.Stated.check(kind, sc.Outcome == OutcomeGraded) != nil:
		return sc.Stated.check(kind, sc.Outcome == OutcomeGraded)
	case sc.FactsNotAsked && (len(sc.Facts) > 0 || len(sc.FactsNotPosted) == 0 || sc.Outcome != OutcomeGraded):
		return errors.New("it records a run posted no fact beside graded facts, beside no fact left unposted, or on an item it did not grade")
	case len(sc.FactsNotPosted) > MaxFacts || len(sc.FactsNotPosted) > 0 && sc.Outcome != OutcomeGraded:
		return errors.New("it records facts its run was not posted on an item it did not grade, or more than an item asks")
	case sc.Contract.check() != nil:
		return sc.Contract.check()
	case h == nil:
		return nil
	case !ValidRelation(h.Mechanism) || !ValidRelation(h.Locus):
		return errors.New("its hypothesis holds a relation outside the contract")
	case sc.Commitment != CommitmentAbstained:
		return fmt.Errorf("it sets a hypothesis aside beside a headline that is %s, not abstained", clip(string(sc.Commitment), 64))
	case !kind.GradesMechanism():
		return fmt.Errorf("it sets a hypothesis aside on a %s item, which grades no cause", kind)
	case !rulesFrom(sc.Ruler.Rules, hypothesesFrom):
		return fmt.Errorf("it sets a hypothesis aside under rules %q, which set none aside", clip(sc.Ruler.Rules, 64))
	case h.PartsMatched < 0 || h.PartsMatched > h.Parts:
		return fmt.Errorf("its hypothesis names %d of %d parts", h.PartsMatched, h.Parts)
	}
	return nil
}

type FactScore struct {
	ID     string       `json:"id"`
	Kind   FactKind     `json:"kind"`
	Result FactResult   `json:"result"`
	Rerun  RerunOutcome `json:"rerun,omitempty"`
}

func (f FactScore) Graded() bool { return f.Result != FactResultUnverified }

func Score(k Key, s Submission) ItemScore {
	return score(k, s, commitmentOf(k.Kind, s.Answer, false), FactChecks{every: true, strict: true}, ruling{v: currentRules, drafts: true})
}

type ruling struct {
	v      int
	drafts bool
	report bool
	pids   pidNames
}

func ScoreReadingUnder(rules string, k Key, r Reading, text []byte, asked []string, checks FactChecks) (ItemScore, error) {
	v, err := scoredVersion(rules)
	if err != nil {
		return ItemScore{}, err
	}
	if err := k.missingConfigVerdicts(v, r); err != nil {
		return ItemScore{}, err
	}
	if err := cmp.Or(k.unnamedUnread(v), k.outsideUnread(v)); err != nil {
		return ItemScore{}, err
	}
	pids := pidsUnder(v, text)
	sc := scoreAsked(v, k, r, pids, asked, checks)
	sc.Stated = statedHeadline(v, k, r, pids, sc)
	return sc, nil
}

func pidsUnder(v int, text []byte) pidNames {
	if v < pidNamesFrom {
		return nil
	}
	return pidNamesOf(text)
}

func scoreAsked(v int, k Key, r Reading, pids pidNames, asked []string, checks FactChecks) ItemScore {
	posted := map[string]bool{}
	for _, id := range asked {
		posted[id] = true
	}
	keyed := map[string]bool{}
	for _, f := range k.Facts {
		keyed[f.ID] = true
	}
	r.Answer.Facts = slices.DeleteFunc(slices.Clone(r.Answer.Facts), func(f StatedFact) bool { return !posted[f.ID] || !keyed[f.ID] })
	sc := scoreReading(v, k, r, pids, checks)
	if sc.Outcome != OutcomeGraded || len(k.Facts) == 0 {
		return sc
	}
	for _, f := range k.Facts {
		if !posted[f.ID] {
			sc.FactsNotPosted = append(sc.FactsNotPosted, f.ID)
		}
	}
	sc.Facts = slices.DeleteFunc(sc.Facts, func(f FactScore) bool { return !posted[f.ID] })
	if len(sc.Facts) == 0 {
		sc.Facts, sc.RerunSHA256, sc.FactsNotAsked = nil, "", true
	}
	return sc
}

type StatedHeadline struct {
	Mechanism Mechanism `json:"mechanism,omitempty"`
	Place     []string  `json:"place,omitempty"`

	Candidates *[]StatedCandidate `json:"candidates,omitempty"`
}

type StatedCandidate struct {
	Mechanism Mechanism `json:"mechanism,omitempty"`
	Place     []string  `json:"place,omitempty"`
	Ranked    bool      `json:"ranked,omitempty"`
}

func statedHeadline(v int, k Key, e Reading, pids pidNames, sc ItemScore) *StatedHeadline {
	if sc.Outcome != OutcomeGraded || (k.Kind.Axis() != AxisCause && k.Kind.Axis() != AxisOrigin) {
		return nil
	}
	p := k.placesUnder(ruling{v: v, report: true, pids: pids})
	a, _, _, err := e.headlineUnder(v, k, p)
	if err != nil {
		return nil
	}
	out := &StatedHeadline{Place: p.compared(a.Locus)}
	if k.Kind.GradesMechanism() {
		out.Mechanism = a.Mechanism
	}
	if sc.Commitment == CommitmentCommitted {
		return out
	}

	if rc, locate := e.readUnder(v, k, p); rc.Conclusion != ConclusionUnknown {
		candidates := []StatedCandidate{}
		for _, role := range []CauseRole{CauseRoleFirst, CauseRoleAlternative} {
			for _, c := range rc.Causes {
				if c.Role != role {
					continue
				}
				s := StatedCandidate{Place: p.compared(locate(c)), Ranked: role == CauseRoleFirst}
				if k.Kind.GradesMechanism() {
					s.Mechanism = c.Mechanism
				}
				candidates = append(candidates, s)
			}
		}
		out.Candidates = &candidates
	}
	return out
}

func (s *StatedHeadline) check(kind ItemKind, graded bool) error {
	switch {
	case s == nil:
		return nil
	case !graded || (kind.Axis() != AxisCause && kind.Axis() != AxisOrigin):
		return fmt.Errorf("it records a stated headline on a %s item it did not grade on a cause or origin", kind)
	case s.Mechanism != "" && (!kind.GradesMechanism() || !ValidMechanism(s.Mechanism)):
		return fmt.Errorf("its stated headline names mechanism %q on a %s item", clip(string(s.Mechanism), 64), kind)
	case badStatedPlace(s.Place):
		return errors.New("its stated headline's place holds a level that is empty or too long, or too many levels")
	case s.Candidates == nil:
		return nil
	case len(*s.Candidates) > MaxCauses:
		return fmt.Errorf("its stated headline offers %d candidates, limit %d", len(*s.Candidates), MaxCauses)
	}
	for i, c := range *s.Candidates {
		switch {
		case c.Ranked && i > 0:
			return errors.New("its stated candidates rank one first that does not lead them")
		case c.Mechanism != "" && (!kind.GradesMechanism() || !ValidMechanism(c.Mechanism)):
			return fmt.Errorf("its stated candidate names mechanism %q on a %s item", clip(string(c.Mechanism), 64), kind)
		case badStatedPlace(c.Place):
			return errors.New("a stated candidate's place holds a level that is empty or too long, or too many levels")
		}
	}
	return nil
}

func badStatedPlace(p []string) bool {
	return len(p) > 4 || slices.ContainsFunc(p, func(l string) bool { return blank(l) || len(l) > MaxLocusCoordinateBytes })
}

type headlineRuling struct {
	k      Key
	r      ruling
	checks FactChecks
	p      places
}

func headlineRulingOf(v int, k Key, pids pidNames, checks FactChecks) headlineRuling {
	checks.strict = checks.strict || v < formsFrom
	r := ruling{v: v, report: true, pids: pids}
	return headlineRuling{k: k, r: r, checks: checks, p: k.placesUnder(r)}
}

func (h headlineRuling) committed(a Answer) ItemScore {
	return score(h.k, submissionOf(h.k, a), CommitmentCommitted, h.checks, h.r)
}

func (h headlineRuling) locate() func(StatedCause) []string { return h.k.locateUnder(h.r.v, h.p) }

func scoreReading(v int, k Key, e Reading, pids pidNames, checks FactChecks) ItemScore {
	sc := newScore(k.ItemID, v)
	h := headlineRulingOf(v, k, pids, checks)
	if a, c, hypothesis, err := e.headlineUnder(v, k, h.p); err != nil {
		sc.Outcome, sc.Reason = OutcomeMalformed, err.Error()
	} else {
		sc = withHypothesis(h, score(k, submissionOf(k, a), c, h.checks, h.r), hypothesis)
	}
	if sc.Outcome == OutcomeGraded && sc.Commitment != CommitmentNotApplicable {
		first, _ := e.Commitment.First()
		sc.Uncited, sc.HeadlineConflict, sc.VocabularyGap = first.Uncited, e.Commitment.Conflict != nil, first.Fit == MechanismFitNone
	}
	return sc
}

func submissionOf(k Key, a Answer) Submission {
	return Submission{SchemaVersion: SchemaVersion, ItemID: k.ItemID, Answer: a}
}

func (sc ItemScore) right() bool { return sc.Outcome == OutcomeGraded && sc.Correct }

func withHypothesis(hr headlineRuling, sc ItemScore, hypothesis *Answer) ItemScore {
	if hypothesis == nil || sc.Outcome != OutcomeGraded {
		return sc
	}
	h := hr.committed(*hypothesis)
	if h.Outcome != OutcomeGraded {
		return h
	}
	sc.Hypothesis = &HypothesisScore{Mechanism: h.Mechanism, Locus: h.Locus, PartsMatched: h.PartsMatched, Parts: h.Parts, Right: h.Correct}
	return sc
}

func score(k Key, s Submission, c Commitment, checks FactChecks, r ruling) ItemScore {
	sc := newScore(k.ItemID, r.v)
	if err := ValidateKey(k); err != nil {

		sc.Outcome, sc.Reason = OutcomeNoKey, "the key does not validate"
		return sc
	}
	if err := keyDefectUnder(r.v, k); err != nil {
		sc.Outcome, sc.Reason = OutcomeKeyDefect, err.Error()
		return sc
	}
	if err := ValidateSubmission(s, k.Shape()); err != nil {
		sc.Outcome, sc.Reason = OutcomeMalformed, err.Error()
		return sc
	}
	if s.ItemID != k.ItemID {
		sc.Outcome, sc.Reason = OutcomeMalformed, fmt.Sprintf("the submission answers item %q", clip(s.ItemID, 64))
		return sc
	}
	a := s.Answer
	asked := map[string]bool{}
	for _, f := range k.Facts {
		asked[f.ID] = true
	}
	stated := map[string]*StatedFact{}
	for i := range a.Facts {
		if !asked[a.Facts[i].ID] {
			sc.Outcome, sc.Reason = OutcomeMalformed, fmt.Sprintf("the answer states fact %q, which the item does not ask", clip(a.Facts[i].ID, 64))
			return sc
		}
		stated[a.Facts[i].ID] = &a.Facts[i]
	}
	facts := make([]FactScore, 0, len(k.Facts))
	for _, f := range k.Facts {
		answer := stated[f.ID]
		if r.report {

			answer = f.inAskedUnit(r.v, answer)
		}
		fs, err := checks.grade(f, answer)
		if err != nil {
			sc.Outcome, sc.Reason = OutcomeNoKey, err.Error()
			return sc
		}
		facts = append(facts, fs)
	}

	sc.Outcome = OutcomeGraded
	sc.Commitment = c
	p := k.placesUnder(r)
	causes := k.acceptedCauses(r.v)
	if len(causes) > 1 {
		sc.LeadingCause = closestCause(causes, p, a.Mechanism, a.Locus)
	}
	cause := causes[sc.LeadingCause]
	matched := func(m Mechanism) bool {
		mm, ok := cause.mechanismMatch(m)
		if ok {
			sc.MechanismMatched = mm
		}
		return ok
	}
	switch {
	case !k.Kind.GradesMechanism():
		sc.Mechanism = RelationNotApplicable
	case sc.Commitment == CommitmentOpenChoice:
		sc.Mechanism = RelationAbstained
	case sc.Commitment == CommitmentAbstained:
		sc.Mechanism = RelationAbstained
		if matched(a.Mechanism) {
			sc.Mechanism = RelationExact
		}
	case r.report && r.v >= kindGapsFrom && !k.MultiPart && sc.Commitment == CommitmentCommitted && a.Mechanism == MechUndetermined &&
		cause.notCarried(a.kindsCarried):
		sc.Mechanism, sc.KindNotCarried = RelationNotApplicable, true
	case sc.Commitment == CommitmentCommitted && k.explainedAt(p, r, a.Mechanism, a.Locus):
		sc.Mechanism, sc.MechanismMatched = RelationExact, MechanismMatchedAlternate
	case a.Mechanism == MechUndetermined:
		sc.Mechanism = RelationWrong
	case matched(a.Mechanism):
		sc.Mechanism = RelationExact
	default:
		sc.Mechanism = RelationWrong
	}
	sc.Locus, sc.LocusMatched = cause.matchLocus(p, a.Locus)

	placeOf, placedAt := cause, a.Locus

	if r.v >= configPlacesFrom && sc.LeadingCause == 0 && sc.Locus != RelationNotApplicable {
		if rel, judged := k.configMatch(r.v, a.config, a.verdicts); rank(rel) > rank(sc.Locus) {
			sc.Locus, sc.LocusMatched = rel, LocusMatchedConfiguration
			if judged {
				sc.ConfigVerdictsSHA256 = a.verdicts.SHA256()
			}
		}
	}

	if r.report && sc.LeadingCause == 0 && sc.Locus != RelationNotApplicable {
		if rel := k.pathMatch(r.v, a.path); rank(rel) > rank(sc.Locus) {
			sc.Locus, sc.LocusMatched = rel, LocusMatchedPath
		}
	}
	if sc.Locus != RelationNotApplicable && sc.Commitment.hedged() && (len(a.Locus) == 0 || !k.Kind.GradesMechanism()) {
		sc.Locus, sc.LocusMatched = RelationAbstained, LocusMatchedUnknown
	}
	m := matchFindings(k, causes, p, a)
	sc.ExtraFindings = m.extra(k.MultiPart)
	if k.MultiPart {
		sc.PartsMatched, sc.Parts = m.matched, 1+len(k.Further)

		if at := slices.Index(m.owner, 0); at > 0 && sc.Commitment == CommitmentCommitted {
			n := m.named[at]
			sc.MechanismMatched, _ = k.mechanismMatch(n.Mechanism)
			sc.Mechanism = RelationExact
			sc.Locus, sc.LocusMatched = k.matchLocus(p, n.Locus)
			placeOf, placedAt = k.primary(), n.Locus
		}
	} else {
		sc.FurtherMatched, sc.FurtherOf = m.further(), len(k.Further)
	}
	sc.DeviceCleared = deviceCleared(r, k, cause, sc, a)
	if len(facts) > 0 {
		sc.Facts, sc.RerunSHA256 = facts, checks.RerunSHA256
	}

	if r.report && r.v >= mustNamesFrom && k.Kind.Axis() == AxisCause {
		sc.MustName = k.mustNameCheck(r.v, a.Mechanism, sc, a.conclusionText)
	}
	sc.Correct = correct(k, sc)

	if r.report && r.v >= fixVerdictsFrom && k.Kind.Axis() == AxisCause {
		sc.Fix = fixVerdict(r.v, k, sc, headlineCredit(r, k, sc, causes, p, placeOf, placedAt))
	}
	sc.NoVerdict = r.v >= noVerdictFrom && k.Kind.Axis() == AxisFacts
	return sc
}

func AxisRight(k Key, sc ItemScore) bool {
	switch k.Kind.Axis() {
	case AxisCause, AxisOrigin:
		return sc.Outcome == OutcomeGraded && sc.Correct
	case AxisFacts:
		return sc.Outcome == OutcomeGraded && slices.ContainsFunc(sc.Facts, FactScore.Graded) && !slices.ContainsFunc(sc.Facts, func(f FactScore) bool {
			return f.Graded() && f.Result != FactResultCorrect
		})
	default:
		return false
	}
}

type findingMatch struct {
	named   []AnswerFinding
	owner   []int
	matched int

	accepted []bool
}

func matchFindings(k Key, causes []acceptedCause, p places, a Answer) findingMatch {
	named := append([]AnswerFinding{{Mechanism: a.Mechanism, Locus: a.Locus}}, a.Further...)
	fits := make([][]int, 1+len(k.Further))
	var accepted []bool
	for j, n := range named {
		if slices.ContainsFunc(causes, func(c acceptedCause) bool { return c.names(p, n) }) {
			fits[0] = append(fits[0], j)
			accepted = append(accepted, len(causes) > 1)
		} else {
			accepted = append(accepted, false)
		}
	}
	for i, f := range k.Further {
		at := []candidate{{p.canonical(f.Repaired.Coordinates), RelationExact, LocusMatchedRepaired, false}}
		for j, n := range named {
			if rel, _ := p.matchCanonical(p.canonical(n.Locus), at); n.Mechanism == f.Mechanism && rel == RelationExact {
				fits[i+1] = append(fits[i+1], j)
			}
		}
	}
	matched, byRight := maxMatching(fits, len(named))
	return findingMatch{named: named, owner: byRight, matched: matched, accepted: accepted}
}

func (m findingMatch) further() int {
	n := 0
	for _, o := range m.owner {
		if o > 0 {
			n++
		}
	}
	return n
}

func (m findingMatch) extra(primaryCounts bool) int {
	n := 0
	for j, f := range m.named {
		if m.owner[j] < 0 && !m.accepted[j] && IsFault(f.Mechanism) && (j > 0 || primaryCounts) {
			n++
		}
	}
	return n
}

func maxMatching(fits [][]int, right int) (int, []int) {
	owner := make([]int, right)
	for j := range owner {
		owner[j] = -1
	}
	var augment func(i int, seen []bool) bool
	augment = func(i int, seen []bool) bool {
		for _, j := range fits[i] {
			if seen[j] {
				continue
			}
			seen[j] = true
			if owner[j] < 0 || augment(owner[j], seen) {
				owner[j] = i
				return true
			}
		}
		return false
	}
	n := 0
	for i := range fits {
		if augment(i, make([]bool, right)) {
			n++
		}
	}
	return n, owner
}

func correct(k Key, sc ItemScore) bool {
	if k.Kind.Axis() == AxisFacts {
		return false
	}
	return verdictRight(k, sc) && sc.MustName.allows()
}

func verdictRight(k Key, sc ItemScore) bool {
	if k.MultiPart {
		return sc.Commitment == CommitmentCommitted && sc.Parts > 0 && sc.PartsMatched == sc.Parts
	}
	mechanismOK := slices.Contains([]Relation{RelationExact, RelationNotApplicable}, sc.Mechanism) || accepted(k, sc.Commitment)
	locusOK := slices.Contains([]Relation{RelationExact, RelationAdjacent, RelationNotApplicable}, sc.Locus) || sc.DeviceCleared
	return mechanismOK && locusOK
}
