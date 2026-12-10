package rcacontract

import "slices"

// The 0.7.0 word lists. An enum whose words and meanings did not change is shared with 0.x; one
// whose word or meaning changed is a type of its own here, because a 0.x schema's digest pins its
// meanings. LocatorKind is shared for its words only: the 0.7.0 meanings are the kind structs' doc
// tags (Locator07.DescribeKind).

// replacingTerm is terms with the term spelled word replaced; a word the list lacks stops every
// binary at start.
func replacingTerm(terms []term, word string, with term) []term {
	i := slices.IndexFunc(terms, func(t term) bool { return t.word == word })
	if i < 0 {
		panic("rcacontract: no term " + word)
	}
	out := slices.Clone(terms)
	out[i] = with
	return out
}

// QuoteState07 says how much of the cited text an evidence item's quote holds.
type QuoteState07 uint8

const (
	QuoteState07Unknown QuoteState07 = iota
	QuoteVerbatim
	QuoteOmitted
	QuoteState07Truncated
)

var quoteStates07 = vocab{kind: "quote_state", terms: []term{
	{"unknown", "How much of the text the quote holds is not stated in a form this reader recognises."},
	{"verbatim", "The quote holds the cited text in full, character for character."},
	{"omitted", "The document holds no quote for this evidence. The text may exist at the locator."},
	{"truncated", "The quote holds part of the cited text."},
}}

func (q QuoteState07) String() string               { return quoteStates07.word(uint8(q)) }
func (q QuoteState07) Describe() string             { return quoteStates07.describe(uint8(q)) }
func (q QuoteState07) MarshalText() ([]byte, error) { return quoteStates07.marshal(uint8(q)) }
func (q *QuoteState07) UnmarshalText(b []byte) error {
	*q = QuoteState07(quoteStates07.parse(b))
	return nil
}
func (QuoteState07) vocabulary() *vocab { return &quoteStates07 }

// ConclusionState07 is how the investigation ended.
type ConclusionState07 uint8

const (
	ConclusionState07Unknown ConclusionState07 = iota
	ConclusionState07Cause
	ConclusionState07Candidates
	ConclusionState07Undetermined
	ConclusionState07NoFault
	ConclusionState07None
)

var conclusionStates07 = vocab{kind: "conclusion_state", terms: []term{
	{"unknown", "The conclusion is not stated in a form this reader recognises. A reader must not treat it as a cause."},
	{"cause", "The report commits to one cause. The basis states how the other candidates were resolved."},
	{"candidates", "The report ranks candidate causes and commits to none."},
	{"undetermined", "The artifacts do not record the cause."},
	{"no_fault", "The artifacts record no failure; the behavior is as designed or configured."},
	{"none", "No conclusion was reached or requested."},
}, reworded: map[string]rewording{"no_fault": {versionAtMajor(1, 0, 0), "The artifacts show nothing failing."}}}

func (s ConclusionState07) String() string               { return conclusionStates07.word(uint8(s)) }
func (s ConclusionState07) Describe() string             { return conclusionStates07.describe(uint8(s)) }
func (s ConclusionState07) MarshalText() ([]byte, error) { return conclusionStates07.marshal(uint8(s)) }
func (s *ConclusionState07) UnmarshalText(b []byte) error {
	*s = ConclusionState07(conclusionStates07.parse(b))
	return nil
}
func (ConclusionState07) vocabulary() *vocab { return &conclusionStates07 }

// IsCause reports a conclusion stating one cause; unknown never is.
func (s ConclusionState07) IsCause() bool { return s == ConclusionState07Cause }

// Basis07 is how the candidates under a conclusion were resolved.
type Basis07 uint8

const (
	Basis07Unknown Basis07 = iota
	BasisTestDecided
	BasisCompetingHypotheses
	Basis07Unconfirmed
	Basis07Contradicted
)

var bases07 = vocab{kind: "basis", terms: []term{
	{"unknown", "The basis is not stated in a form this reader recognises. A reader must not treat it as decided by a test."},
	{"test_decided", "At least one test outcome is consistent with the leading candidate, none falsifies it, and every other candidate is falsified or received a different verdict from a test that evaluated both."},
	{"competing_hypotheses", "At least one other candidate is not falsified and received the same verdict as the leading candidate from every test that evaluated both."},
	{"unconfirmed", "No other candidate remains, and no test outcome is consistent with the leading candidate."},
	{"contradicted", "A test outcome falsifies the leading candidate."},
}}

func (b Basis07) String() string                { return bases07.word(uint8(b)) }
func (b Basis07) Describe() string              { return bases07.describe(uint8(b)) }
func (b Basis07) MarshalText() ([]byte, error)  { return bases07.marshal(uint8(b)) }
func (b *Basis07) UnmarshalText(t []byte) error { *b = Basis07(bases07.parse(t)); return nil }
func (Basis07) vocabulary() *vocab              { return &bases07 }

// Verification07 is whether a step separate from writing the report checked it.
type Verification07 uint8

const (
	Verification07Unknown Verification07 = iota
	Verification07Checked
	Verification07Unchecked
)

var verifications07 = vocab{kind: "verification", terms: []term{
	{"unknown", "Whether the report was checked is not stated in a form this reader recognises. A reader must not treat it as checked."},
	{"checked", "A step separate from writing the report compared the report with the evidence it cites."},
	{"unchecked", "No separate step compared the report with the evidence it cites."},
}}

func (v Verification07) String() string               { return verifications07.word(uint8(v)) }
func (v Verification07) Describe() string             { return verifications07.describe(uint8(v)) }
func (v Verification07) MarshalText() ([]byte, error) { return verifications07.marshal(uint8(v)) }
func (v *Verification07) UnmarshalText(b []byte) error {
	*v = Verification07(verifications07.parse(b))
	return nil
}
func (Verification07) vocabulary() *vocab { return &verifications07 }

// LocusLevel07 names what one step of a locus names. Its values line up with LocusLevel's; only
// the member level's word and meaning changed. path is defined from 0.7.1, as LocusLevel's since
// states.
type LocusLevel07 uint8

var locusLevels07 = vocab{kind: "locus_level", terms: replacingTerm(locusLevels.terms, "member", term{"artifact", "One entry of artifacts."}),
	since: locusLevels.since}

func (l LocusLevel07) String() string               { return locusLevels07.word(uint8(l)) }
func (l LocusLevel07) Describe() string             { return locusLevels07.describe(uint8(l)) }
func (l LocusLevel07) MarshalText() ([]byte, error) { return locusLevels07.marshal(uint8(l)) }
func (l *LocusLevel07) UnmarshalText(b []byte) error {
	*l = LocusLevel07(locusLevels07.parse(b))
	return nil
}
func (LocusLevel07) vocabulary() *vocab { return &locusLevels07 }

// LocusProvenance07 is how a locus step's value is known.
type LocusProvenance07 uint8

const (
	LocusProvenance07Unknown LocusProvenance07 = iota
	ProvenanceMatched
	ProvenanceAsserted
)

var locusProvenances07 = vocab{kind: "locus_provenance", terms: []term{
	{"unknown", "How the value is known is not stated in a form this reader recognises. A reader must not treat it as matched."},
	{"matched", "The name at this level occurs in the records the step's evidence cites or, for a process identified by its number, in other lines of the same capture."},
	{"asserted", "The report placed the cause at this level. The document does not state that the artifacts contain the name."},
}}

func (p LocusProvenance07) String() string               { return locusProvenances07.word(uint8(p)) }
func (p LocusProvenance07) Describe() string             { return locusProvenances07.describe(uint8(p)) }
func (p LocusProvenance07) MarshalText() ([]byte, error) { return locusProvenances07.marshal(uint8(p)) }
func (p *LocusProvenance07) UnmarshalText(b []byte) error {
	*p = LocusProvenance07(locusProvenances07.parse(b))
	return nil
}
func (LocusProvenance07) vocabulary() *vocab { return &locusProvenances07 }

// Verdict is what one test's observation did to one candidate.
type Verdict uint8

const (
	VerdictUnknown Verdict = iota
	VerdictConsistent
	VerdictFalsified
	VerdictInconclusive
)

var verdicts = vocab{kind: "verdict", terms: []term{
	{"unknown", "The verdict is not stated in a form this reader recognises. A reader must not treat it as consistent."},
	{"consistent", "The observed value satisfies the candidate's condition. The test failed to falsify the candidate; it does not confirm it."},
	{"falsified", "The observed value violates the candidate's condition. The outcome's reason states how."},
	{"inconclusive", "The test does not decide the candidate: no value was observed for it, or the value does not bear on its condition."},
}}

func (v Verdict) String() string                { return verdicts.word(uint8(v)) }
func (v Verdict) Describe() string              { return verdicts.describe(uint8(v)) }
func (v Verdict) MarshalText() ([]byte, error)  { return verdicts.marshal(uint8(v)) }
func (v *Verdict) UnmarshalText(b []byte) error { *v = Verdict(verdicts.parse(b)); return nil }
func (Verdict) vocabulary() *vocab              { return &verdicts }

// QueryResult is what one query over an artifact returned. Only no_match states an absence, and
// unknown is the one word a producer may write on any 0.7.0 enum.
type QueryResult uint8

const (
	QueryResultUnknown QueryResult = iota
	QueryMatch
	QueryNoMatch
	QueryNotExecuted
)

var queryResults = vocab{kind: "query_result", writesUnknown: true, terms: []term{
	{"unknown", "The result is not known. A reader must not treat it as no match."},
	{"match", "The query returned at least one match."},
	{"no_match", "The query ran over its whole scope and returned no match. Only this result states an absence."},
	{"not_executed", "The query could not be run, so it states nothing about the artifact."},
}}

func (r QueryResult) String() string               { return queryResults.word(uint8(r)) }
func (r QueryResult) Describe() string             { return queryResults.describe(uint8(r)) }
func (r QueryResult) MarshalText() ([]byte, error) { return queryResults.marshal(uint8(r)) }
func (r *QueryResult) UnmarshalText(b []byte) error {
	*r = QueryResult(queryResults.parse(b))
	return nil
}
func (QueryResult) vocabulary() *vocab { return &queryResults }

// AssertsAbsence reports the one result that states nothing was there; unknown never does.
func (r QueryResult) AssertsAbsence() bool { return r == QueryNoMatch }

// QueryScope07 is how much of an artifact a query covered.
type QueryScope07 uint8

const (
	QueryScope07Unknown QueryScope07 = iota
	QueryScopeWholeArtifact
	QueryScope07Searched
	QueryScope07Read
)

var queryScopes07 = vocab{kind: "query_scope", terms: []term{
	{"unknown", "The scope is not stated in a form this reader recognises. A reader must not treat it as the whole artifact."},
	{"whole_artifact", "The whole artifact."},
	{"searched", "The part, window or bounds the query names."},
	{"read", "Only what was read or sampled."},
}}

func (q QueryScope07) String() string               { return queryScopes07.word(uint8(q)) }
func (q QueryScope07) Describe() string             { return queryScopes07.describe(uint8(q)) }
func (q QueryScope07) MarshalText() ([]byte, error) { return queryScopes07.marshal(uint8(q)) }
func (q *QueryScope07) UnmarshalText(b []byte) error {
	*q = QueryScope07(queryScopes07.parse(b))
	return nil
}
func (QueryScope07) vocabulary() *vocab { return &queryScopes07 }

// ArtifactResponse is whether a compared artifact returned what the comparison requested of it.
type ArtifactResponse uint8

const (
	ArtifactResponseUnknown ArtifactResponse = iota
	ArtifactResponseComplete
	ArtifactResponsePartial
	ArtifactResponseUnavailable
)

var artifactResponses = vocab{kind: "artifact_response", terms: []term{
	{"unknown", "The response is not stated in a form this reader recognises. A reader must not treat it as complete."},
	{"complete", "The artifact returned everything the comparison requested of it."},
	{"partial", "The artifact returned part of what the comparison requested of it."},
	{"unavailable", "The artifact could not be queried."},
}}

func (r ArtifactResponse) String() string               { return artifactResponses.word(uint8(r)) }
func (r ArtifactResponse) Describe() string             { return artifactResponses.describe(uint8(r)) }
func (r ArtifactResponse) MarshalText() ([]byte, error) { return artifactResponses.marshal(uint8(r)) }
func (r *ArtifactResponse) UnmarshalText(b []byte) error {
	*r = ArtifactResponse(artifactResponses.parse(b))
	return nil
}
func (ArtifactResponse) vocabulary() *vocab { return &artifactResponses }

// CoverageState07 is how much of an artifact the report read.
type CoverageState07 uint8

const (
	CoverageState07Unknown CoverageState07 = iota
	CoverageState07Complete
	CoverageState07Partial
	CoverageState07NotRead
)

var coverageStates07 = vocab{kind: "coverage_state", terms: []term{
	{"unknown", "How much was read is not stated in a form this reader recognises. A reader must not treat it as complete."},
	{"complete", "The artifact was read wherever the question needed it; unexamined, where present, records boundaries the artifact does not reach."},
	{"partial", "Part of the artifact the question needed was not read; unexamined, where present, lists which part."},
	{"not_read", "The artifact was not read."},
}, reworded: map[string]rewording{
	"complete": {versionAtMajor(1, 0, 0), "The artifact was read wherever the question needed it."},
	"partial":  {versionAt(7, 1), "Part of the artifact the question needed was not read; unexamined lists which part."},
}}

func (c CoverageState07) String() string               { return coverageStates07.word(uint8(c)) }
func (c CoverageState07) Describe() string             { return coverageStates07.describe(uint8(c)) }
func (c CoverageState07) MarshalText() ([]byte, error) { return coverageStates07.marshal(uint8(c)) }
func (c *CoverageState07) UnmarshalText(b []byte) error {
	*c = CoverageState07(coverageStates07.parse(b))
	return nil
}
func (CoverageState07) vocabulary() *vocab { return &coverageStates07 }

// ArtifactHypothesisResult is how one artifact of a comparison weighed a hypothesis.
type ArtifactHypothesisResult uint8

const (
	ArtifactHypothesisUnknown ArtifactHypothesisResult = iota
	ArtifactHypothesisSupported
	ArtifactHypothesisRefuted
	ArtifactHypothesisNotExamined
)

var artifactHypothesisResults = vocab{kind: "artifact_hypothesis_result", terms: []term{
	{"unknown", "The result is not stated in a form this reader recognises."},
	{"supported", "The evidence read from this artifact is consistent with the hypothesis."},
	{"refuted", "The evidence read from this artifact is inconsistent with the hypothesis."},
	{"not_examined", "This artifact was not examined for the hypothesis."},
}}

func (r ArtifactHypothesisResult) String() string { return artifactHypothesisResults.word(uint8(r)) }
func (r ArtifactHypothesisResult) Describe() string {
	return artifactHypothesisResults.describe(uint8(r))
}
func (r ArtifactHypothesisResult) MarshalText() ([]byte, error) {
	return artifactHypothesisResults.marshal(uint8(r))
}
func (r *ArtifactHypothesisResult) UnmarshalText(b []byte) error {
	*r = ArtifactHypothesisResult(artifactHypothesisResults.parse(b))
	return nil
}
func (ArtifactHypothesisResult) vocabulary() *vocab { return &artifactHypothesisResults }

// AnswerKind07 is the form a subquestion's answer takes. Its values line up with AnswerKind's.
type AnswerKind07 uint8

var answerKinds07 = vocab{kind: "answer_kind", terms: replacingTerm(replacingTerm(answerKinds.terms,
	"unknown", term{"unknown", "The form is not stated in a form this reader recognises."}),
	"identifier", term{"identifier", "A name, id, code or other text, written as it occurs in the artifacts."})}

func (k AnswerKind07) String() string               { return answerKinds07.word(uint8(k)) }
func (k AnswerKind07) Describe() string             { return answerKinds07.describe(uint8(k)) }
func (k AnswerKind07) MarshalText() ([]byte, error) { return answerKinds07.marshal(uint8(k)) }
func (k *AnswerKind07) UnmarshalText(b []byte) error {
	*k = AnswerKind07(answerKinds07.parse(b))
	return nil
}
func (AnswerKind07) vocabulary() *vocab { return &answerKinds07 }

// ValueFits says a stated answer's value is written in k's grammar (AnswerKind.ValueFits).
func (k AnswerKind07) ValueFits(v string) bool { return AnswerKind(k).ValueFits(v) }

// StatedAnswerRule07 is the one rule for when an answer is stated: the stated term and the value's
// description carry it, and every surface that asks a producer for answers renders this sentence.
const StatedAnswerRule07 = "A value is stated only where the artifacts contain it, or where it is computed from values the artifacts contain; any other answer is not determined."

// AnswerState07 is what a report says of one subquestion.
type AnswerState07 uint8

const (
	AnswerState07Unknown AnswerState07 = iota
	AnswerState07Stated
	AnswerState07NotDetermined
	AnswerState07NotApplicable
)

var answerStates07 = vocab{kind: "answer_state", terms: []term{
	{"unknown", "What the report says of the subquestion is not stated in a form this reader recognises. A reader must not treat it as an answer."},
	{"stated", "The report states the answer as its value. " + StatedAnswerRule07},
	{"not_determined", "The report searched for the answer and the artifacts do not give it."},
	{"not_applicable", "The subquestion does not apply to these artifacts."},
}}

func (s AnswerState07) String() string               { return answerStates07.word(uint8(s)) }
func (s AnswerState07) Describe() string             { return answerStates07.describe(uint8(s)) }
func (s AnswerState07) MarshalText() ([]byte, error) { return answerStates07.marshal(uint8(s)) }
func (s *AnswerState07) UnmarshalText(b []byte) error {
	*s = AnswerState07(answerStates07.parse(b))
	return nil
}
func (AnswerState07) vocabulary() *vocab { return &answerStates07 }

// IsStated reports an answer that states a value; unknown never does.
func (s AnswerState07) IsStated() bool { return s == AnswerState07Stated }

// AnswerBasis07 is how a stated answer's value is known.
type AnswerBasis07 uint8

const (
	AnswerBasis07Unknown AnswerBasis07 = iota
	AnswerBasisMatched
	AnswerBasis07Computed
	AnswerBasis07Unverified
)

var answerBases07 = vocab{kind: "answer_basis", terms: []term{
	{"unknown", "How the value is known is not stated in a form this reader recognises. A reader must not treat it as matched."},
	{"matched", "A passage the answer's evidence addresses contains the value."},
	{"computed", "The value was computed from values the artifacts contain, and the answer's evidence names that computation."},
	{"unverified", "The document shows neither a passage containing the value nor a computation giving it."},
}}

func (b AnswerBasis07) String() string               { return answerBases07.word(uint8(b)) }
func (b AnswerBasis07) Describe() string             { return answerBases07.describe(uint8(b)) }
func (b AnswerBasis07) MarshalText() ([]byte, error) { return answerBases07.marshal(uint8(b)) }
func (b *AnswerBasis07) UnmarshalText(bs []byte) error {
	*b = AnswerBasis07(answerBases07.parse(bs))
	return nil
}
func (AnswerBasis07) vocabulary() *vocab { return &answerBases07 }
