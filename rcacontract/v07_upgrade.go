package rcacontract

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// The reasons Upgrade writes where a 0.x document stated none: each says what the 0.x word meant.
const (
	upgradedEliminatedReason = "The observed value violates this candidate's condition."
	upgradedRefutedReason    = "An observation is inconsistent with this candidate."
)

// UpgradeRecord is what Upgrade did beyond renaming: the outcome record of one upgrade. Every
// count is of a thing the 0.x document did not state in a form 0.7.0 can carry.
type UpgradeRecord struct {
	From string // the 0.x spec_version read

	LocatorsDerived      int // a positional locator not stating its position, made derived
	LocatorsUnknownKind  int // a locator of no known kind, made derived
	LocatorFieldsKept    int // a converted locator stating fields its kind does not hold, kept beside it
	ArtifactsFilled      int // a locator's omitted member, filled in a one-member document
	ArtifactsAdded       int // a coverage entry naming no member, made an artifact
	CoverageDropped      int // a coverage entry of unknown state
	CoverageMerged       int // a second coverage entry for one member
	TestsAdded           int // a refuted or ruled-out candidate with no test to carry it
	TestsDropped         int // a test evaluating no candidate
	OutcomesAdded        int // a ruled-out candidate its named test had no result for
	ResultsFilled        int // a test result of unknown word, made inconclusive
	ReasonsFilled        int // an eliminated result with no reason stated
	RefutedReasonsFilled int // an added test's candidate with no reason stated
	StandingsDiffering   int // a stated standing whose status, derived from the tests, is another
	TestedByDropped      int // an id in a candidate's tested_by, which the tests now record
	BasesWithoutOutcome  int // a test-decided or contradicted basis no outcome of the leading candidate grounds
	LooksConverted       int // a test's or absence's look that was not a query, made one
	LookResultsKept      int // a query locator's result, which only an absence holds, kept beside it
	ScopesFilled         int // a look stating no scope, made read
	ProvenanceFilled     int // a locus step with no provenance, made asserted
	LocusStepsDropped    int // a locus step of unknown level
	AnswerBasesFilled    int // a stated answer with no basis, made unverified
	AnswersDropped       int // an answer of unknown state
	AnswerBasesDropped   int // a basis on an answer that states no value
	HypothesesDropped    int // an artifact hypothesis of unknown result
	UpstreamDropped      int // an upstream change of unknown kind or misfitting ref
	FixKindsFilled       int // a fix of unknown kind, made directional
	ChangeKindsFilled    int // a fix target of unknown kind, made other
	ChainsRepaired       int // a chain whose orders or root were out of place
	ConclusionsDropped   int // a conclusion of unknown state, kept under the root's upgrade extension
	ReportedAtDropped    int // a reported-at list on a conclusion that states no cause
	ExtensionKeysDropped int // an extension key not a reverse domain name, the reserved upgrade key, or lost to a coverage merge
	DisclosureFilled     int // a document of unknown disclosure
	QuoteStatesFilled    int // an evidence item of unknown quote state
	ClaimEvidenceFilled  int // a claim stating no evidence list, made an empty one
}

// LocatorsNotHeld is how many locators reached the upgrade in a form 0.7.0 cannot hold as written:
// made derived, or kept beside under UpgradeExtensionKey. ArtifactsFilled is not one: an omitted
// artifact is a form 0.7.0 holds, and the fill names the only artifact there is.
func (r UpgradeRecord) LocatorsNotHeld() int {
	return r.LocatorsDerived + r.LocatorsUnknownKind + r.LocatorFieldsKept + r.LooksConverted + r.LookResultsKept
}

// TestsRewritten says the upgrade added, dropped or filled a test, an outcome, a result or a
// reason, to carry the 0.x document's eliminations as 0.7.0 records them: its tests then are not
// the ones it stated.
func (r UpgradeRecord) TestsRewritten() bool {
	return r.TestsAdded+r.TestsDropped+r.OutcomesAdded+r.ResultsFilled+r.ReasonsFilled+r.RefutedReasonsFilled > 0
}

// Upgrade carries any decoded 0.x document to the 0.7.0 shape, model-free and total: for every
// input the result, encoded, passes DecodeStrict07 within that reader's bounds. An encoding can be
// several times its input, so a document well under MaxDocumentBytes or MaxDocumentValues can
// exceed them. It does not change its input. What 0.7.0 cannot state is left absent or made the
// weakest word that states no more than the 0.x document stated, and counted in the record.
func Upgrade(d Document) (Document07, UpgradeRecord) {
	u := &upgrader{rec: UpgradeRecord{From: d.SpecVersion}}
	if len(d.Members) == 1 {
		u.sole = d.Members[0].ID
	}
	out := Document07{
		Schema:          SchemaID,
		SpecVersion:     SpecVersion07,
		Producer:        Producer{Name: d.Producer.Name, Version: d.Producer.Version, Extensions: u.ext(d.Producer.Extensions)},
		Disclosure:      d.Disclosure,
		Question:        u.question(d.Question),
		Framing:         d.Framing,
		ComparisonShape: d.ComparisonShape,
		Artifacts:       u.artifacts(d),
		Conclusion:      u.conclusion(d.Conclusion),
		Findings:        each(d.Findings, u.finding),
		Claims:          each(d.Claims, u.claim),
		Evidence:        each(d.Evidence, u.evidence),
		Absences:        each(d.Absences, u.absence),
		NextSteps:       each(d.NextSteps, u.nextStep),
		Figures:         each(d.Figures, u.figure),
		Fixes:           each(d.Fixes, u.fix),
		Extensions:      u.ext(d.Extensions),
	}
	if out.Disclosure == DisclosureUnknown {
		out.Disclosure = DisclosureFull
		u.rec.DisclosureFilled++
	}
	out.ArtifactHypotheses = kept(d.MemberResults, u.hypothesis)
	out.Answers = kept(d.Answers, u.answer)
	out.Candidates = each(d.Candidates, u.candidate)
	out.Tests = u.tests(d)
	if d.Conclusion != nil && out.Conclusion == nil {
		out.Extensions = withConclusion(out.Extensions, *d.Conclusion)
	}
	out.carried = u.erasedLacks(d, out)
	u.countDerived(d, out)
	return out, u.rec
}

// erasedLacks are the lacks 0.x reads and the upgrade's own work would hide from a level: an answer
// it left out, a locator of no known kind it made derived, and tests a document stating none gains
// to carry its eliminations.
func (u *upgrader) erasedLacks(d Document, out Document07) []miss {
	var m missList
	if u.rec.AnswersDropped > 0 {
		// The slot form, so it reads as a lack of the answers (Lack.OfAnswers) as the answer's own did.
		m = append(m, miss{at: LevelAnswer, path: fmt.Sprintf("%s[%d].state", answersList, len(out.Answers)), more: u.rec.AnswersDropped - 1, note: "the upgrade left out an answer of no known state"})
	}
	m.lackEach(LevelEvidenced, len(d.Evidence), func(i int) bool { return d.Evidence[i].At.Kind == LocatorUnknown }, "evidence", "at.kind")
	m.lack(LevelInvestigated, d.Tests == nil && out.Tests != nil, "tests")
	return m
}

type upgrader struct {
	rec  UpgradeRecord
	sole string // the only member's id, in a one-member document
}

// carried is an enum whose words did not change, read through the target's vocabulary.
func carried[B interface {
	~uint8
	vocabularied
}](a fmt.Stringer) B {
	var b B
	return B(b.vocabulary().parse([]byte(a.String())))
}

// each is f over in, keeping a nil list nil and an empty one empty.
func each[A, B any](in []A, f func(A) B) []B {
	if in == nil {
		return nil
	}
	out := make([]B, len(in))
	for i, a := range in {
		out[i] = f(a)
	}
	return out
}

// kept is f over in, leaving out what f drops; nil stays nil and a list f empties stays stated.
func kept[A, B any](in []A, f func(A) (B, bool)) []B {
	if in == nil {
		return nil
	}
	out := make([]B, 0, len(in))
	for _, a := range in {
		if b, ok := f(a); ok {
			out = append(out, b)
		}
	}
	return out
}

// ext carries a producer's extensions. UpgradeExtensionKey is Upgrade's alone: a producer's value
// under it would read as something Upgrade kept.
func (u *upgrader) ext(e Extensions) Extensions {
	if e == nil {
		return nil
	}
	out := maps.Clone(e)
	for k := range e {
		if k == UpgradeExtensionKey || !reverseDNS.MatchString(k) {
			delete(out, k)
			u.rec.ExtensionKeysDropped++
		}
	}
	return out
}

func (u *upgrader) question(q *Question) *Question07 {
	if q == nil {
		return nil
	}
	return &Question07{Text: q.Text, SubquestionsCause: q.AsksCause, Extensions: u.ext(q.Extensions),
		Subquestions: each(q.Asks, func(a Ask) Subquestion {
			return Subquestion{ID: a.ID, Text: a.Text, Kind: AnswerKind07(a.Kind)}
		})}
}

func (u *upgrader) answer(a Answer) (Answer07, bool) {
	state := carried[AnswerState07](a.State)
	if state == AnswerState07Unknown {
		u.rec.AnswersDropped++
		return Answer07{}, false
	}
	out := Answer07{Subquestion: a.Ask, State: state, Value: a.Value, Evidence: a.Evidence, Extensions: u.ext(a.Extensions)}
	switch {
	case !out.State.IsStated():
		if a.Basis != AnswerBasisUnknown {
			u.rec.AnswerBasesDropped++
		}
	case a.Basis == AnswerBasisPrinted:
		out.Basis = AnswerBasisMatched
	case a.Basis == AnswerBasisComputed:
		out.Basis = AnswerBasis07Computed
	case a.Basis == AnswerBasisUnverified:
		out.Basis = AnswerBasis07Unverified
	default:
		out.Basis = AnswerBasis07Unverified
		u.rec.AnswerBasesFilled++
	}
	return out, true
}

// artifacts joins members and coverage on the member id. A coverage entry naming no member becomes
// an artifact of its own, so no coverage is lost. No members and no coverage stated is no artifacts
// stated: an empty list would answer the coverage a level asks for.
func (u *upgrader) artifacts(d Document) []Artifact {
	if len(d.Members) == 0 && d.Coverage == nil {
		return nil
	}
	out := make([]Artifact, 0, len(d.Members))
	at := make(map[string]int, len(d.Members))
	for _, m := range d.Members {
		if _, dup := at[m.ID]; !dup {
			at[m.ID] = len(out)
		}
		out = append(out, Artifact{ID: m.ID, Label: m.Label, Name: m.Name, Digest: m.Digest, Response: artifactResponse(m.State), Extensions: u.ext(m.Extensions)})
	}
	for _, c := range d.Coverage {
		state := carried[CoverageState07](c.State)
		if state == CoverageState07Unknown {
			u.rec.CoverageDropped++
			continue
		}
		i, listed := at[c.Member]
		if !listed {
			i = len(out)
			at[c.Member] = i
			out = append(out, Artifact{ID: c.Member, Label: c.Member})
			u.rec.ArtifactsAdded++
		}
		prior := out[i].Coverage
		if prior == nil {
			out[i].Coverage = &ArtifactCoverage{State: state, Unexamined: slices.Clone(c.Stops), Extensions: u.ext(c.Extensions)}
			continue
		}
		u.rec.CoverageMerged++
		if prior.State != state {
			prior.State = CoverageState07Partial
		}
		prior.Unexamined = append(prior.Unexamined, c.Stops...)
		u.mergeExt(prior, c.Extensions)
	}
	return out
}

// mergeExt adds a merged coverage entry's extensions to prior's; the first entry's value of a key
// stands.
func (u *upgrader) mergeExt(prior *ArtifactCoverage, e Extensions) {
	for k, v := range u.ext(e) {
		if _, held := prior.Extensions[k]; held {
			u.rec.ExtensionKeysDropped++
			continue
		}
		if prior.Extensions == nil {
			prior.Extensions = Extensions{}
		}
		prior.Extensions[k] = v
	}
}

func artifactResponse(s MemberState) ArtifactResponse {
	switch s {
	case MemberAnswered:
		return ArtifactResponseComplete
	case MemberAnsweredInPart:
		return ArtifactResponsePartial
	case MemberCouldNotAsk:
		return ArtifactResponseUnavailable
	default:
		return ArtifactResponseUnknown
	}
}

func (u *upgrader) hypothesis(h MemberHypothesis) (ArtifactHypothesis, bool) {
	result := carried[ArtifactHypothesisResult](h.Result)
	if result == ArtifactHypothesisUnknown {
		u.rec.HypothesesDropped++
		return ArtifactHypothesis{}, false
	}
	return ArtifactHypothesis{Hypothesis: h.Hypothesis, Artifact: h.Member, Result: result, Evidence: h.Evidence, Extensions: u.ext(h.Extensions)}, true
}

// locus carries a step list: a step of unknown level names nothing and is left out, and a step
// with no provenance is asserted, which states no more than the 0.x document did.
func (u *upgrader) locus(in []LocusStep) []LocusStep07 {
	return kept(in, func(s LocusStep) (LocusStep07, bool) {
		if s.Level == 0 {
			u.rec.LocusStepsDropped++
			return LocusStep07{}, false
		}
		out := LocusStep07{Level: LocusLevel07(s.Level), Value: s.Value}
		switch s.Provenance {
		case ProvenancePrinted:
			out.Provenance = ProvenanceMatched
		case ProvenanceStated:
			out.Provenance = ProvenanceAsserted
		default:
			out.Provenance = ProvenanceAsserted
			u.rec.ProvenanceFilled++
		}
		return out, true
	})
}

// conclusion carries a conclusion of known state; one of unknown state has no place in 0.7.0, and
// Upgrade keeps it as written (withConclusion).
func (u *upgrader) conclusion(c *Conclusion) *Conclusion07 {
	if c == nil {
		return nil
	}
	state := carried[ConclusionState07](c.State)
	if state == ConclusionState07Unknown {
		u.rec.ConclusionsDropped++
		return nil
	}
	out := &Conclusion07{State: state, Statement: c.Statement, Mechanism: c.Mechanism, Locus: u.locus(c.Locus), Onset: c.Onset, Confidence: c.Confidence,
		Candidate: c.Candidate, RestsOn: c.RestsOn, Claims: c.Claims, Chain: u.chain(c.Chain), Extensions: u.ext(c.Extensions)}
	switch c.Basis {
	case BasisDecidedByTest:
		out.Basis = BasisTestDecided
	case BasisRivalsRemain:
		out.Basis = BasisCompetingHypotheses
	case BasisUnconfirmed:
		out.Basis = Basis07Unconfirmed
	case BasisContradicted:
		out.Basis = Basis07Contradicted
	}
	switch c.Verified {
	case VerificationChecked:
		out.Verification = Verification07Checked
	case VerificationNotChecked:
		out.Verification = Verification07Unchecked
	}
	if c.ReportedAt != nil {
		if state.IsCause() {
			out.ReportedAt = u.locus(c.ReportedAt)
		} else {
			u.rec.ReportedAtDropped++
		}
	}
	return out
}

// chain carries the steps in the order they state where those orders are a ranking (each at least
// 1, none repeated), else in list order. A step then out of place is renumbered and a root that is
// not the last step made proximate, as a strict reader holds a chain.
func (u *upgrader) chain(in []ChainStep) []ChainStep07 {
	repaired := false
	out := each(in, func(s ChainStep) ChainStep07 {
		return ChainStep07{ID: s.ID, Order: s.Order, Role: s.Role, Claim: s.Claim, Mechanism: s.Mechanism, Locus: u.locus(s.Locus), Evidence: s.Evidence, Extensions: u.ext(s.Extensions)}
	})
	byOrder := func(a, b ChainStep07) int { return cmp.Compare(a.Order, b.Order) }
	if ordersRank(out) && !slices.IsSortedFunc(out, byOrder) {
		slices.SortStableFunc(out, byOrder)
		repaired = true
	}
	for i := range out {
		if out[i].Order != i+1 {
			out[i].Order, repaired = i+1, true
		}
		if out[i].Role.IsRoot() && i != len(out)-1 {
			out[i].Role, repaired = ChainProximate, true
		}
	}
	if repaired {
		u.rec.ChainsRepaired++
	}
	return out
}

// ordersRank says every step states an order of its own.
func ordersRank(steps []ChainStep07) bool {
	seen := make(map[int]bool, len(steps))
	for _, s := range steps {
		if s.Order < 1 || seen[s.Order] {
			return false
		}
		seen[s.Order] = true
	}
	return true
}

func (u *upgrader) candidate(c Candidate) Candidate07 {
	u.rec.TestedByDropped += len(c.TestedBy)
	return Candidate07{ID: c.ID, Rank: c.Rank, Hypothesis: c.Claim, Tied: c.Tied, Mechanism: c.Mechanism, Locus: u.locus(c.Locus), Evidence: c.Evidence, Claims: c.Claims, Extensions: u.ext(c.Extensions)}
}

// Eliminated says a 0.x candidate no longer stands: its standing says so, or it states a
// ruled_out, empty or not. The one rule a reader of a 0.x document and the upgrade both apply.
func (c Candidate) Eliminated() bool {
	return c.RuledOut != nil || c.Standing == StandingRuledOutByTest || c.Standing == StandingRefuted
}

// tests carries each test, then makes the tests the only record of elimination: a candidate the
// 0.x document ruled out or refuted ends with a falsified outcome, in the test it named where that
// test can carry one, else in a test of its own. A test evaluating nothing survives until the
// eliminations only if a candidate names it, and goes after them if it is still empty.
func (u *upgrader) tests(d Document) []Test07 {
	named := map[string]bool{}
	for _, c := range d.Candidates {
		if c.RuledOut != nil && c.RuledOut.By != "" {
			named[c.RuledOut.By] = true
		}
	}
	e := newEliminations(u, kept(d.Tests, func(t Test) (Test07, bool) { return u.test(t, named) }))
	for _, c := range d.Candidates {
		if !c.Eliminated() {
			continue
		}
		var ro RuledOut
		if c.RuledOut != nil {
			ro = *c.RuledOut
		}
		e.eliminate(c.ID, ro)
	}
	out := slices.DeleteFunc(e.tests, func(t Test07) bool {
		if len(t.Evaluates) > 0 {
			return false
		}
		u.rec.TestsDropped++
		return true
	})
	for ti := range out {
		for oi := range out[ti].Outcomes {
			if o := &out[ti].Outcomes[oi]; o.Verdict == VerdictFalsified && strings.TrimSpace(o.Reason) == "" {
				o.Reason = upgradedEliminatedReason
				u.rec.ReasonsFilled++
			}
		}
	}
	return out
}

// eliminations writes a document's eliminations into its tests. Each lookup is indexed once, so
// the cost is linear in the document however its ids are chosen.
type eliminations struct {
	u         *upgrader
	tests     []Test07
	first     map[string]int    // a test id's first index; its keys are the ids held
	stated    int               // how many tests the document stated; the rest are added here
	next      int               // the next T<n> to try
	falsified map[string][2]int // a candidate's first falsified outcome, as test and outcome index
	held      map[testCandidate]int
}

// testCandidate keys what one stated test holds of one candidate: its first outcome's index, or
// noOutcome where the test evaluates the candidate and gave it none.
type testCandidate struct {
	test      int
	candidate string
}

const noOutcome = -1

func newEliminations(u *upgrader, tests []Test07) *eliminations {
	e := &eliminations{u: u, tests: tests, first: make(map[string]int, len(tests)), stated: len(tests), next: len(tests) + 1, falsified: map[string][2]int{}, held: map[testCandidate]int{}}
	for ti, t := range tests {
		if _, held := e.first[t.ID]; !held {
			e.first[t.ID] = ti
		}
		for _, c := range t.Evaluates {
			e.held[testCandidate{ti, c}] = noOutcome
		}
		for oi, o := range t.Outcomes {
			k := testCandidate{ti, o.Candidate}
			if first, held := e.held[k]; !held || first == noOutcome {
				e.held[k] = oi
			}
			if o.Verdict == VerdictFalsified {
				e.noteFalsified(o.Candidate, ti, oi)
			}
		}
	}
	return e
}

// noteFalsified records an outcome if it comes before the one held for the candidate.
func (e *eliminations) noteFalsified(id string, ti, oi int) {
	if at, held := e.falsified[id]; !held || ti < at[0] || (ti == at[0] && oi < at[1]) {
		e.falsified[id] = [2]int{ti, oi}
	}
}

// inNamed is the outcome test ti holds for candidate id, added if it holds none; nil if the test
// gave the candidate another verdict, which stands as recorded.
func (e *eliminations) inNamed(ti int, id string) *Outcome {
	t, k := &e.tests[ti], testCandidate{ti, id}
	oi, evaluated := e.held[k]
	if !evaluated || oi == noOutcome {
		oi = len(t.Outcomes)
		t.Outcomes = append(t.Outcomes, Outcome{Candidate: id, Verdict: VerdictFalsified})
		e.held[k] = oi
		e.noteFalsified(id, ti, oi)
		e.u.rec.OutcomesAdded++
		if !evaluated {
			t.Evaluates = append(t.Evaluates, id)
		}
	}
	if t.Outcomes[oi].Verdict != VerdictFalsified {
		return nil
	}
	return &t.Outcomes[oi]
}

// eliminate leaves candidate id with a falsified outcome carrying ro. The test ro names holds it,
// unless that test gave the candidate another verdict or ro names none; then an existing falsified
// outcome holds it; failing both it gets a test of its own. A name reaches only a test the
// document stated: one added here for another candidate may hold the same id by chance.
func (e *eliminations) eliminate(id string, ro RuledOut) {
	var at *Outcome
	ti, named := e.first[ro.By]
	if ro.By != "" && named && ti < e.stated {
		at = e.inNamed(ti, id)
	}
	if at == nil {
		if pos, held := e.falsified[id]; held {
			at = &e.tests[pos[0]].Outcomes[pos[1]]
		}
	}
	if at != nil {
		if strings.TrimSpace(ro.Reason) != "" {
			at.Reason = ro.Reason
		}
		if at.Evidence == nil {
			at.Evidence = ro.Evidence
		}
		return
	}
	reason := ro.Reason
	if strings.TrimSpace(reason) == "" {
		reason = upgradedRefutedReason
		e.u.rec.RefutedReasonsFilled++
	}
	e.u.rec.TestsAdded++
	testID := e.freshID()
	ti = len(e.tests)
	e.first[testID] = ti
	e.tests = append(e.tests, Test07{ID: testID, Evaluates: []string{id}, Observation: reason,
		Outcomes: []Outcome{{Candidate: id, Verdict: VerdictFalsified, Reason: reason, Evidence: ro.Evidence}}})
	e.noteFalsified(id, ti, 0)
}

// freshID is the first T<n> no test holds, from the count of tests at the start.
func (e *eliminations) freshID() string {
	for ; ; e.next++ {
		id := fmt.Sprintf("T%d", e.next)
		if _, held := e.first[id]; !held {
			e.next++
			return id
		}
	}
}

// Evaluates is the candidates t evaluates, as a 0.7.0 test's evaluates lists them: those it is
// between, then each its results name that those do not, once.
func (t Test) Evaluates() []string {
	out := slices.Clone(t.Between)
	seen := make(map[string]bool, len(t.Between))
	for _, c := range t.Between {
		seen[c] = true
	}
	for _, r := range t.Results {
		if !seen[r.Candidate] {
			seen[r.Candidate] = true
			out = append(out, r.Candidate)
		}
	}
	return out
}

// test carries one test; one evaluating no candidate states nothing a 0.7.0 test can hold, unless
// a candidate names it, whose elimination may give it something to evaluate.
func (u *upgrader) test(t Test, named map[string]bool) (Test07, bool) {
	out := Test07{ID: t.ID, Observation: t.Observation, Evaluates: t.Evaluates(), Evidence: t.Evidence}
	out.Outcomes = make([]Outcome, 0, len(t.Results))
	for _, r := range t.Results {
		o := Outcome{Candidate: r.Candidate, Value: r.Value}
		switch r.Result {
		case CandidateSupported:
			o.Verdict = VerdictConsistent
		case CandidateEliminated:
			o.Verdict = VerdictFalsified
		case CandidateUntested:
			o.Verdict = VerdictInconclusive
		default:
			o.Verdict = VerdictInconclusive
			u.rec.ResultsFilled++
		}
		out.Outcomes = append(out.Outcomes, o)
	}
	if len(out.Evaluates) == 0 && !named[t.ID] {
		u.rec.TestsDropped++
		return Test07{}, false
	}
	out.Extensions = u.ext(t.Extensions)
	if t.Look != nil {
		q := u.look(*t.Look)
		out.Query = &q
	}
	return out, true
}

func (u *upgrader) finding(f Finding) Finding07 {
	return Finding07{ID: f.ID, Claim: f.Claim, Severity: f.Severity, Confidence: f.Confidence, Artifacts: f.Members, Mechanism: f.Mechanism, Locus: u.locus(f.Locus), Evidence: f.Evidence, Extensions: u.ext(f.Extensions)}
}

func (u *upgrader) claim(c Claim) Claim {
	c.Extensions = u.ext(c.Extensions)
	if c.Evidence == nil {
		c.Evidence = []string{}
		u.rec.ClaimEvidenceFilled++
	}
	return c
}

func (u *upgrader) evidence(e Evidence) Evidence07 {
	out := Evidence07{ID: e.ID, At: u.locator(e.At), Description: e.Description, Quote: e.Quote, Extensions: u.ext(e.Extensions)}
	switch e.QuoteState {
	case QuoteIncluded:
		out.QuoteState = QuoteVerbatim
	case QuoteNotHeld:
		out.QuoteState = QuoteOmitted
	case QuoteTruncated:
		out.QuoteState = QuoteState07Truncated
	default:
		u.rec.QuoteStatesFilled++
		out.QuoteState = QuoteOmitted
		if e.Quote != "" {
			out.QuoteState = QuoteState07Truncated
		}
	}
	return out
}

func (u *upgrader) absence(a Absence) Absence07 {
	out := Absence07{ID: a.ID, Term: a.Term, Claim: a.Claim, Query: u.query(a.Look), Extensions: u.ext(a.Extensions)}
	if a.Look.Description == "" && a.Term != "" {
		out.Query.Expression = a.Term
	}
	switch a.Look.Result {
	case LookFound:
		out.Result = QueryMatch
	case LookNone:
		out.Result = QueryNoMatch
	case LookCouldNotLook:
		out.Result = QueryNotExecuted
	default:
		out.Result = QueryResultUnknown
	}
	return out
}

func (u *upgrader) nextStep(n NextStep) NextStep07 {
	return NextStep07{Text: n.Text, Artifact: n.Member, Extensions: u.ext(n.Extensions)}
}

func (u *upgrader) figure(f Figure) Figure07 {
	return Figure07{Label: f.Label, Value: f.Value, Qualifier: f.Qualifier, Artifact: f.Member, Confidence: f.Confidence, Evidence: f.Evidence, Extensions: u.ext(f.Extensions)}
}

func (u *upgrader) fix(f Fix) Fix07 {
	out := Fix07{Kind: f.Kind, Change: f.Change, Verdict: f.Verdict, Extensions: u.ext(f.Extensions)}
	if out.Kind == FixKindUnknown {
		out.Kind = FixDirectional
		u.rec.FixKindsFilled++
	}
	if f.At != nil {
		at := u.locator(*f.At)
		out.At = &at
	}
	if f.Target != nil {
		out.Target = &FixTarget07{Kind: f.Target.Kind, Locus: u.locus(f.Target.Locus), Before: f.Target.Before, After: f.Target.After}
		if out.Target.Kind == ChangeKindUnknown {
			out.Target.Kind = ChangeOther
			u.rec.ChangeKindsFilled++
		}
	}
	out.Upstream = kept(f.Upstream, func(c UpstreamChange) (UpstreamChange, bool) {
		if !c.Kind.RefFits(c.Ref) {
			u.rec.UpstreamDropped++
			return UpstreamChange{}, false
		}
		return c, true
	})
	return out
}

// countDerived counts where what the tests now derive differs from what the 0.x document stated:
// a stated standing that reads as another status, and a basis no outcome of the leading candidate
// grounds. Both stay as stated, since changing either would move levels and grades.
func (u *upgrader) countDerived(d Document, out Document07) {
	statuses := out.CandidateStatuses()
	for _, c := range d.Candidates {
		if want, stated := standingStatus(c.Standing); stated && statuses[c.ID] != want {
			u.rec.StandingsDiffering++
		}
	}
	if c := out.Conclusion; c != nil {
		status := statuses[c.Candidate]
		if (c.Basis == BasisTestDecided && status != CandidateStatusConsistent) || (c.Basis == Basis07Contradicted && status != CandidateStatusFalsified) {
			u.rec.BasesWithoutOutcome++
		}
	}
}

// standingStatus is the status a 0.x standing states; false for a standing stating none.
func standingStatus(s Standing) (CandidateStatus, bool) {
	switch s {
	case StandingConsistentWithTests:
		return CandidateStatusConsistent, true
	case StandingUntested:
		return CandidateStatusUntested, true
	case StandingRuledOutByTest, StandingRefuted:
		return CandidateStatusFalsified, true
	default:
		return CandidateStatusUnknown, false
	}
}

// Standing is the 0.x standing a derived status states: standingStatus's inverse, refuted read as
// ruled out by a test, since 0.7.0 records every elimination as a test.
func (s CandidateStatus) Standing() Standing {
	switch s {
	case CandidateStatusConsistent:
		return StandingConsistentWithTests
	case CandidateStatusUntested:
		return StandingUntested
	case CandidateStatusFalsified:
		return StandingRuledOutByTest
	default:
		return StandingUnknown
	}
}

// addressFits says a is an address as the strict reader bounds one, by RegionLocator's own tag.
func addressFits(a string) bool {
	fs := fieldsOf(reflect.TypeFor[RegionLocator]())
	return fs.list[fs.index["address"]].pattern.MatchString(a)
}

// artifactOf is a locator's artifact: the stated member, or in a one-member document the only
// member, for the kinds that point into a member. Source code, a web page and a computation do
// not, and a locator of no known kind says nothing of where it points.
func (u *upgrader) artifactOf(l Locator) string {
	if l.Member != "" || u.sole == "" || l.Kind == LocatorSource || l.Kind == LocatorWeb || l.Kind == LocatorComputed || l.Kind == LocatorUnknown {
		return l.Member
	}
	u.rec.ArtifactsFilled++
	return u.sole
}

// derived is a locator stated as derived.
func (u *upgrader) derived(l Locator) Locator07 {
	return Locator07{Derived: &DerivedLocator{Ref: l.Ref, Artifact: u.artifactOf(l), Name: l.Name, Extensions: u.ext(l.Extensions)}}
}

// keptDerived is a locator 0.7.0's kinds cannot hold: derived, with the original kept beside it,
// so nothing it did state is lost.
func (u *upgrader) keptDerived(l Locator) Locator07 {
	out := u.derived(l)
	out.Derived.Extensions = withOriginal(out.Derived.Extensions, l)
	return out
}

// positional is a locator that does not state what its kind requires.
func (u *upgrader) positional(l Locator) Locator07 {
	u.rec.LocatorsDerived++
	return u.keptDerived(l)
}

// UpgradeExtensionKey is the extension Upgrade keeps what 0.7.0 could not hold under: on a locator
// the whole 0.x locator, which UpgradeRecord.OriginalLocator reads, and at the document root a
// conclusion of unknown state, under "conclusion". No level reads it.
const UpgradeExtensionKey = "org.rcafile.upgrade"

// keptConclusion encodes a 0.x conclusion of unknown state, whose word is never written.
type keptConclusion struct {
	Conclusion
	State *string `json:"state,omitempty"`
}

// withConclusion is ext with the 0.x conclusion c kept as written, less the locus steps of unknown
// level, which have no word to write.
func withConclusion(ext Extensions, c Conclusion) Extensions {
	known := func(in []LocusStep) []LocusStep {
		return kept(in, func(s LocusStep) (LocusStep, bool) { return s, s.Level != 0 })
	}
	c.Locus, c.ReportedAt = known(c.Locus), known(c.ReportedAt)
	c.Chain = each(c.Chain, func(s ChainStep) ChainStep {
		s.Locus = known(s.Locus)
		return s
	})
	return withKept(ext, struct {
		Conclusion keptConclusion `json:"conclusion"`
	}{keptConclusion{Conclusion: c}})
}

// keptLocator encodes a 0.x locator: an unknown kind has no word, so Kind is left nil and the key
// is absent, which reads back as unknown.
type keptLocator struct {
	Locator
	Kind *string `json:"kind,omitempty"`
}

// withOriginal is ext with the 0.x locator l kept under UpgradeExtensionKey.
func withOriginal(ext Extensions, l Locator) Extensions {
	l.Extensions = nil
	k := keptLocator{Locator: l}
	if l.Kind != LocatorUnknown {
		word := l.Kind.String()
		k.Kind = &word
	}
	return withKept(ext, k)
}

// withKept is ext with v under UpgradeExtensionKey. Only a value no reader can yield (an enum
// outside its words) has no encoding.
func withKept(ext Extensions, v any) Extensions {
	raw, err := json.Marshal(v)
	if err != nil {
		return ext
	}
	out := maps.Clone(ext)
	if out == nil {
		out = Extensions{}
	}
	out[UpgradeExtensionKey] = raw
	return out
}

// OriginalLocator is the 0.x locator Upgrade kept in ext, and whether it kept one. A nil record is
// a document read directly at 0.7.0, where the key is the producer's own and states nothing
// Upgrade kept.
func (r *UpgradeRecord) OriginalLocator(ext Extensions) (Locator, bool) {
	if r == nil {
		return Locator{}, false
	}
	raw, ok := ext[UpgradeExtensionKey]
	if !ok {
		return Locator{}, false
	}
	var l Locator
	if err := json.Unmarshal(raw, &l); err != nil {
		return Locator{}, false
	}
	return l, true
}

// KeptConclusion is the 0.x conclusion of unknown state Upgrade kept in a root extension ext; nil
// with no record, so a document read directly, whose own key there states nothing kept, reads none.
func (r *UpgradeRecord) KeptConclusion(ext Extensions) *Conclusion {
	raw, ok := ext[UpgradeExtensionKey]
	if r == nil || !ok {
		return nil
	}
	var k struct {
		Conclusion *Conclusion `json:"conclusion"`
	}
	if json.Unmarshal(raw, &k) != nil {
		return nil
	}
	return k.Conclusion
}

// statesBeyond says l states a field neither kind's keys nor also name. Every kind holds the kind
// word, ref and extensions, and member arrives as its artifact.
func statesBeyond(l Locator, kind reflect.Type, also ...string) bool {
	holds, v := fieldsOf(kind), reflect.ValueOf(&l).Elem()
	for _, f := range fieldsOf(reflect.TypeFor[Locator]()).list {
		if _, held := holds.index[f.name]; held || f.name == "member" || slices.Contains(also, f.name) {
			continue
		}
		if !v.Field(f.at).IsZero() {
			return true
		}
	}
	return false
}

// keepBeyond is ext, with the whole locator l kept where it states more than kind holds.
func (u *upgrader) keepBeyond(ext Extensions, l Locator, kind reflect.Type, also ...string) Extensions {
	if !statesBeyond(l, kind, also...) {
		return ext
	}
	u.rec.LocatorFieldsKept++
	return withOriginal(ext, l)
}

// locator carries one locator to its kind. One that does not state the position its kind requires
// is derived, the kind for a position a document cannot state; one stating more than its kind
// holds keeps the whole original beside it.
func (u *upgrader) locator(l Locator) Locator07 {
	switch l.Kind {
	case LocatorLines:
		if l.Start < 1 || l.End < l.Start {
			return u.positional(l)
		}
		return Locator07{Lines: &LinesLocator{Ref: l.Ref, Artifact: u.artifactOf(l), Path: l.Path, Start: l.Start, End: l.End, Time: l.Time, TimeEnd: l.TimeEnd, Extensions: u.keepBeyond(u.ext(l.Extensions), l, reflect.TypeFor[LinesLocator]())}}
	case LocatorRecord:
		// 0.x omits a zero, so a record of 0 is no record stated.
		if l.Record == 0 {
			return u.positional(l)
		}
		return Locator07{Record: &RecordLocator{Ref: l.Ref, Artifact: u.artifactOf(l), Record: l.Record, Numbering: l.Numbering, Table: l.Table, Topic: l.Topic, Key: l.Key, Extensions: u.keepBeyond(u.ext(l.Extensions), l, reflect.TypeFor[RecordLocator]())}}
	case LocatorRegion:
		if l.Space == AddressSpaceUnknown || !addressFits(l.Address) || l.Length < 1 {
			return u.positional(l)
		}
		return Locator07{Region: &RegionLocator{Ref: l.Ref, Artifact: u.artifactOf(l), Space: l.Space, Address: l.Address, Length: l.Length, Offset: l.Offset, Path: l.Path, Extensions: u.keepBeyond(u.ext(l.Extensions), l, reflect.TypeFor[RegionLocator]())}}
	case LocatorSource:
		if l.Codebase == "" || l.Revision == "" || l.Path == "" || l.Start < 1 || l.End < l.Start {
			return u.positional(l)
		}
		return Locator07{Source: &SourceLocator{Ref: l.Ref, Artifact: l.Member, Codebase: l.Codebase, Revision: l.Revision, Path: l.Path, Start: l.Start, End: l.End, Function: l.Function, Extensions: u.keepBeyond(u.ext(l.Extensions), l, reflect.TypeFor[SourceLocator]())}}
	case LocatorQuery:
		q := u.look(l)
		return Locator07{Query: &q}
	case LocatorWeb:
		if l.URL == "" {
			return u.positional(l)
		}
		return Locator07{Web: &WebLocator{Ref: l.Ref, Artifact: l.Member, URL: l.URL, Title: l.Title, Extensions: u.keepBeyond(u.ext(l.Extensions), l, reflect.TypeFor[WebLocator]())}}
	case LocatorComputed:
		return Locator07{Computed: &ComputedLocator{Ref: l.Ref, Artifact: l.Member, Purpose: l.Purpose, Inputs: l.Inputs, InputsUncited: l.InputsUncited, Extensions: u.keepBeyond(u.ext(l.Extensions), l, reflect.TypeFor[ComputedLocator]())}}
	case LocatorDerived:
		out := u.derived(l)
		out.Derived.Extensions = u.keepBeyond(out.Derived.Extensions, l, reflect.TypeFor[DerivedLocator]())
		return out
	default:
		u.rec.LocatorsUnknownKind++
		return u.keptDerived(l)
	}
}

// look is a look carried where no absence holds its result: a stated result is kept beside the
// query, since 0.7.0 states one only on an absence.
func (u *upgrader) look(l Locator) QueryLocator {
	q := u.query(l)
	if l.Kind == LocatorQuery && l.Result != LookUnknown {
		u.rec.LookResultsKept++
		q.Extensions = withOriginal(q.Extensions, l)
	}
	return q
}

// query carries a look to a query. Where the look states no scope it is read, the narrowest; where
// it states no description its ref names it. A look of another kind, which read a position rather
// than searched, keeps that position beside it, as does a query stating more than a query holds.
// Its result is the caller's: an absence states it, and look keeps it elsewhere.
func (u *upgrader) query(l Locator) QueryLocator {
	q := QueryLocator{Ref: l.Ref, Artifact: u.artifactOf(l), Expression: l.Description, Window: l.Window, Bounded: l.Bounded, MatchCount: l.Count, Extensions: u.ext(l.Extensions)}
	if l.Kind != LocatorQuery {
		u.rec.LooksConverted++
		q.Extensions = withOriginal(q.Extensions, l)
	} else {
		q.Extensions = u.keepBeyond(q.Extensions, l, reflect.TypeFor[QueryLocator](), "description", "count", "result")
	}
	if q.Expression == "" {
		q.Expression = l.Ref
	}
	switch l.Scope {
	case QueryScopeWholeMember:
		q.Scope = QueryScopeWholeArtifact
	case QueryScopeSearched:
		q.Scope = QueryScope07Searched
	case QueryScopeRead:
		q.Scope = QueryScope07Read
	default:
		q.Scope = QueryScope07Read
		u.rec.ScopesFilled++
	}
	return q
}
