package rcacontract

import "reflect"

// SpecVersion07 is the 0.7 shape's version, its latest patch, beside SpecVersion until every reader
// has moved. 0.7.1 adds the locus level path (LocusLevel's since).
const SpecVersion07 = "0.7.1"

// SpecVersion070 is the 0.7 line's first version, 0.7.0: the version the product's RCAfile
// states, and the earliest a strict 0.7 reader reads.
const SpecVersion070 = "0.7.0"

// minor07 is SpecVersion07's minor: the first minor the 0.7.0 shape reads directly.
const minor07 = 7

// suffix07 marks a 0.7.0 type whose name a 0.x type already holds; the schema's $defs drop it.
const suffix07 = "07"

// Document07 is one root-cause report at 0.7.0. Absent means not stated; an empty array states
// none. next_steps, fixes and figures are product blocks outside every conformance level, as is
// the conclusion's chain.
type Document07 struct {
	Schema      string      `json:"$schema,omitzero" doc:"The schema this document follows."`
	SpecVersion string      `json:"spec_version"`
	Producer    Producer    `json:"producer" doc:"The system that wrote the document."`
	Disclosure  Disclosure  `json:"disclosure" doc:"What the document carries of its report."`
	Question    *Question07 `json:"question,omitzero" doc:"What the report was asked."`

	Framing            Framing              `json:"framing,omitzero" doc:"Whether the investigation covered one capture or compared several."`
	ComparisonShape    ComparisonShape      `json:"comparison_shape,omitzero" doc:"How the compared captures relate. Stated on a comparison."`
	Artifacts          []Artifact           `json:"artifacts,omitzero" doc:"Every input the report read, and how much of each."`
	ArtifactHypotheses []ArtifactHypothesis `json:"artifact_hypotheses,omitzero" doc:"How each compared artifact weighed each hypothesis."`

	Conclusion *Conclusion07 `json:"conclusion,omitzero" doc:"How the investigation ended. A reader treats an absent conclusion as one of unknown state."`
	Candidates []Candidate07 `json:"candidates,omitzero" doc:"Every cause the investigation weighed. A candidate's status is derived from the tests' outcomes and is not stored."`
	Tests      []Test07      `json:"tests,omitzero" doc:"The observations that evaluated the candidates. The tests are the only record of a candidate being falsified."`
	Findings   []Finding07   `json:"findings,omitzero" doc:"The structured assertions the report makes about the artifacts."`
	Answers    []Answer07    `json:"answers,omitzero" doc:"The report's answer to each subquestion."`
	Claims     []Claim       `json:"claims,omitzero" doc:"Every asserting sentence of the report's text, with the evidence each cites."`
	Evidence   []Evidence07  `json:"evidence,omitzero" doc:"Every cited item and its locator."`
	Absences   []Absence07   `json:"absences,omitzero" doc:"Each query the report ran that returned nothing or could not run."`

	NextSteps []NextStep07 `json:"next_steps,omitzero" doc:"Recommended actions."`
	Fixes     []Fix07      `json:"fixes,omitzero" doc:"Proposed changes, and what checking each found."`
	Figures   []Figure07   `json:"figures,omitzero" doc:"Headline measurements."`

	Extensions Extensions `json:"extensions,omitzero"`

	carried []miss // what Upgrade's own work would hide from a level; never encoded
}

// Question07 is what was asked.
type Question07 struct {
	Text              string        `json:"text,omitzero" doc:"The question as the requester asked it."`
	SubquestionsCause *bool         `json:"subquestions_cause,omitzero" doc:"Whether a cause is requested: false states it is not, and absent states nothing."`
	Subquestions      []Subquestion `json:"subquestions,omitzero" doc:"The requester's further questions, each answered at most once in answers."`
	Extensions        Extensions    `json:"extensions,omitzero"`
}

// Subquestion is one further question the requester asked. Its id is the requester's own, unique
// in the list, and is never renamed.
type Subquestion struct {
	ID   string       `json:"id" doc:"The requester's id for this subquestion, unique in the list."`
	Text string       `json:"text" doc:"The subquestion as asked."`
	Kind AnswerKind07 `json:"kind,omitzero" doc:"The form its answer takes."`
}

// Answer07 is what the report says of one subquestion.
type Answer07 struct {
	Subquestion string        `json:"subquestion" names:"subquestions"`
	State       AnswerState07 `json:"state" doc:"What the report says of the subquestion."`
	Value       string        `json:"value,omitzero" doc:"The answer, under its subquestion's kind: a count an integer, a time HH:MM:SS with any fraction and Z or UTC where it is UTC, a value a number and its unit. Stated with a stated answer alone. A value is stated only where the artifacts contain it, or where it is computed from values the artifacts contain; any other answer is not determined."`
	Basis       AnswerBasis07 `json:"basis,omitzero" doc:"How the value is known. Required with a stated answer, and written with no other."`
	Evidence    []string      `json:"evidence,omitzero" names:"evidence"`
	Extensions  Extensions    `json:"extensions,omitzero"`
}

// whenKey is the schema condition that key holds word.
func whenKey(key, word string) map[string]any {
	return map[string]any{"properties": map[string]any{key: map[string]any{"const": word}}, "required": []string{key}}
}

// notStating is the schema refusing key.
func notStating(key string) map[string]any {
	return map[string]any{"not": map[string]any{"required": []string{key}}}
}

// schemaDef states that a stated answer carries a basis and no other answer does.
func (Answer07) schemaDef(g *schemaGen) map[string]any {
	obj := g.object(reflect.TypeFor[Answer07]())
	obj["if"] = whenKey("state", AnswerState07Stated.String())
	obj["then"] = map[string]any{"required": []string{"basis"}}
	obj["else"] = notStating("basis")
	return obj
}

// Artifact is one input the report read; ids are document-local.
type Artifact struct {
	ID         string            `json:"id" doc:"The artifact's id, unique in the list. Other fields name an artifact by this id."`
	Label      string            `json:"label" doc:"A short name for display."`
	Name       string            `json:"name,omitzero" doc:"The artifact's file name, where the report states it."`
	Digest     string            `json:"digest,omitzero" doc:"A digest of the artifact's bytes, so a reader can confirm it holds the same file."`
	Response   ArtifactResponse  `json:"response,omitzero" doc:"Whether the artifact returned what a comparison requested of it. Stated on comparisons."`
	Coverage   *ArtifactCoverage `json:"coverage,omitzero" doc:"How much of the artifact the report read. Absent states nothing about what was read."`
	Extensions Extensions        `json:"extensions,omitzero"`
}

// ArtifactCoverage is how much of one artifact was read, and where the reading ended.
type ArtifactCoverage struct {
	State      CoverageState07 `json:"state" doc:"How much was read. It describes the reading, never what the artifact holds."`
	Unexamined []string        `json:"unexamined,omitzero" doc:"Short descriptions of what was not examined, or of what the artifact does not reach."`
	Extensions Extensions      `json:"extensions,omitzero"`
}

// ArtifactHypothesis is how one artifact of a comparison weighed a hypothesis.
type ArtifactHypothesis struct {
	Hypothesis string                   `json:"hypothesis" doc:"The hypothesis weighed."`
	Artifact   string                   `json:"artifact" names:"artifacts"`
	Result     ArtifactHypothesisResult `json:"result" doc:"How this artifact weighed it."`
	Evidence   []string                 `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions               `json:"extensions,omitzero"`
}

// LocusStep07 is one labelled level of where a cause sits, outermost first. A process level's
// value is written by FormatProcess and read by ParseProcess.
type LocusStep07 struct {
	Level      LocusLevel07      `json:"level" doc:"What this step names."`
	Value      string            `json:"value" doc:"The level's value. At the process level it is the process name followed by (pid N). At the artifact level it names one entry of artifacts by its id, name or label."`
	Provenance LocusProvenance07 `json:"provenance" doc:"How the value is known."`
}

// Conclusion07 is what the report concludes.
type Conclusion07 struct {
	State        ConclusionState07 `json:"state" doc:"How the investigation ended."`
	Basis        Basis07           `json:"basis,omitzero" doc:"How the candidates were resolved. Stated with a cause or candidates."`
	Statement    string            `json:"statement,omitzero" doc:"The conclusion in one or two sentences."`
	Mechanism    Mechanism         `json:"mechanism,omitzero" doc:"The kind of fault the cause names."`
	Locus        []LocusStep07     `json:"locus,omitzero" doc:"The location of the cause, outermost level first."`
	ReportedAt   []LocusStep07     `json:"reported_at,omitzero" doc:"Where the failure was reported, as distinct from the location of the cause: code whose only connection to the cause is that it wrote a record the artifacts contain, outermost first. A step here is not in locus. Stated with a cause alone; absent states nothing, and an empty list states none."`
	Onset        string            `json:"onset,omitzero" doc:"When the failure began, where the artifacts state it."`
	Confidence   Confidence        `json:"confidence,omitzero" doc:"How strongly the evidence supports the conclusion."`
	Verification Verification07    `json:"verification,omitzero" doc:"Whether a separate step checked the report against its evidence."`
	Candidate    string            `json:"candidate,omitzero" names:"candidates"`
	RestsOn      []string          `json:"rests_on,omitzero" names:"findings"`
	Claims       []string          `json:"claims,omitzero" names:"claims"`
	Chain        []ChainStep07     `json:"chain,omitzero" doc:"The causal chain in order: the step of order 1, at the symptom, first, and each next order after it; the root, at most one, last."`
	Extensions   Extensions        `json:"extensions,omitzero"`
}

// schemaDef states that a reported-at list sits on a cause alone.
func (Conclusion07) schemaDef(g *schemaGen) map[string]any {
	obj := g.object(reflect.TypeFor[Conclusion07]())
	obj["if"] = whenKey("state", ConclusionState07Cause.String())
	obj["else"] = notStating("reported_at")
	return obj
}

// ChainStep07 is one step of the causal chain under a conclusion that states a cause.
type ChainStep07 struct {
	ID         string        `json:"id" doc:"The step's id, unique in the chain."`
	Order      int           `json:"order" doc:"The step's place in the chain, from 1 at the symptom. Each step is caused by the step of the next order, and the root's order is the highest."`
	Role       ChainRole     `json:"role,omitzero" doc:"What this step is to the failure."`
	Claim      string        `json:"claim,omitzero" doc:"What happened at this step."`
	Mechanism  Mechanism     `json:"mechanism,omitzero" doc:"The kind of fault at this step."`
	Locus      []LocusStep07 `json:"locus,omitzero" doc:"Where this step sits, outermost first."`
	Evidence   []string      `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions    `json:"extensions,omitzero"`
}

// Candidate07 is one ranked hypothesis about the cause. Its status is derived from the tests
// (Document07.CandidateStatuses), never stored. Rank is 1-based; a rank two candidates share is a
// tie, also stated by Tied.
type Candidate07 struct {
	ID         string        `json:"id" doc:"The candidate's id, unique in the list."`
	Rank       int           `json:"rank,omitzero" doc:"The candidate's rank, from 1. A falsified candidate may have none."`
	Hypothesis string        `json:"hypothesis" doc:"The cause this candidate proposes."`
	Tied       bool          `json:"tied,omitzero" doc:"The candidate shares its rank with another."`
	Mechanism  Mechanism     `json:"mechanism,omitzero" doc:"The kind of fault the hypothesis names."`
	Locus      []LocusStep07 `json:"locus,omitzero" doc:"Where the hypothesis places the cause, outermost first."`
	Evidence   []string      `json:"evidence,omitzero" names:"evidence"`
	Claims     []string      `json:"claims,omitzero" names:"claims"`
	Extensions Extensions    `json:"extensions,omitzero"`
}

// Test07 is one observation evaluated against one or more candidates.
type Test07 struct {
	ID          string        `json:"id" doc:"The test's id, unique in the list."`
	Evaluates   []string      `json:"evaluates" minItems:"1" names:"candidates"`
	Observation string        `json:"observation" doc:"What was observed, stated so it can be repeated."`
	Query       *QueryLocator `json:"query,omitzero" doc:"The query that made the observation."`
	Evidence    []string      `json:"evidence,omitzero" names:"evidence"`
	Outcomes    []Outcome     `json:"outcomes" doc:"The verdict for each candidate the test decided or could not decide."`
	Extensions  Extensions    `json:"extensions,omitzero"`
}

// Outcome is what one test's observation did to one candidate.
type Outcome struct {
	Candidate string   `json:"candidate" names:"candidates"`
	Verdict   Verdict  `json:"verdict" doc:"What the observation did to this candidate."`
	Value     string   `json:"value,omitzero" doc:"The value observed for this candidate."`
	Reason    string   `json:"reason,omitzero" doc:"How the observation falsifies the candidate. Required when the verdict is falsified."`
	Evidence  []string `json:"evidence,omitzero" names:"evidence"`
}

// schemaDef states the reason a falsified verdict requires, which no struct tag can.
func (Outcome) schemaDef(g *schemaGen) map[string]any {
	obj := g.object(reflect.TypeFor[Outcome]())
	obj["if"] = whenKey("verdict", VerdictFalsified.String())
	obj["then"] = map[string]any{"required": []string{"reason"}, "properties": map[string]any{"reason": map[string]any{"pattern": `\S`}}}
	return obj
}

// Finding07 is one structured assertion about the artifacts.
type Finding07 struct {
	ID         string        `json:"id" doc:"The finding's id, unique in the list."`
	Claim      string        `json:"claim" doc:"What the finding asserts."`
	Severity   Severity      `json:"severity,omitzero" doc:"The finding's weight."`
	Confidence Confidence    `json:"confidence,omitzero" doc:"How strongly the evidence supports it."`
	Artifacts  []string      `json:"artifacts,omitzero" names:"artifacts"`
	Mechanism  Mechanism     `json:"mechanism,omitzero" doc:"The kind of fault it names, absent where it names none."`
	Locus      []LocusStep07 `json:"locus,omitzero" doc:"Where it sits, outermost first."`
	Evidence   []string      `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions    `json:"extensions,omitzero"`
}

// Evidence07 is one cited item and where to read it.
type Evidence07 struct {
	ID          string       `json:"id" doc:"The item's id, unique in the list."`
	At          Locator07    `json:"at" doc:"Where the cited text is."`
	Description string       `json:"description,omitzero" doc:"What the item shows."`
	Quote       string       `json:"quote,omitzero" doc:"The cited text. On a lines locator it is the artifact's own text, with one newline between lines; on any other kind it is the text read at that position."`
	QuoteState  QuoteState07 `json:"quote_state" doc:"How much of the cited text the quote holds."`
	Extensions  Extensions   `json:"extensions,omitzero"`
}

// Absence07 is one query the report states returned nothing, or could not run.
type Absence07 struct {
	ID         string       `json:"id" doc:"The absence's id, unique in the list."`
	Term       string       `json:"term,omitzero" doc:"The term searched for, absent where not stated."`
	Claim      string       `json:"claim,omitzero" names:"claims"`
	Query      QueryLocator `json:"query" doc:"The query behind this absence."`
	Result     QueryResult  `json:"result" doc:"What the query returned. Only no_match states the absence."`
	Extensions Extensions   `json:"extensions,omitzero"`
}

// NextStep07 is one recommended action.
type NextStep07 struct {
	Text       string     `json:"text" doc:"The action."`
	Artifact   string     `json:"artifact,omitzero" names:"artifacts"`
	Extensions Extensions `json:"extensions,omitzero"`
}

// Fix07 is one proposed change and what checking it found.
type Fix07 struct {
	At         *Locator07       `json:"at,omitzero" doc:"Where the change applies."`
	Kind       FixKind          `json:"kind" doc:"How concrete the proposal is."`
	Change     string           `json:"change" doc:"The change: a patch or a description, as kind says."`
	Verdict    FixVerdict       `json:"verdict,omitzero" doc:"What checking the change against its source found."`
	Target     *FixTarget07     `json:"target,omitzero" doc:"What the change changes."`
	Upstream   []UpstreamChange `json:"upstream,omitzero" doc:"Existing upstream changes the report names as the fix. Absent names none."`
	Extensions Extensions       `json:"extensions,omitzero"`
}

// FixTarget07 is what a proposed fix changes.
type FixTarget07 struct {
	Kind   ChangeKind    `json:"kind" doc:"The kind of change."`
	Locus  []LocusStep07 `json:"locus,omitzero" doc:"Where the change lands, outermost first."`
	Before string        `json:"before,omitzero" doc:"The value before the change, as the artifacts contain it. Stated for a configuration value alone."`
	After  string        `json:"after,omitzero" doc:"The value the change sets. Stated for a configuration value alone."`
}

// Figure07 is one headline measurement.
type Figure07 struct {
	Label      string     `json:"label" doc:"What is measured."`
	Value      string     `json:"value" doc:"The measurement."`
	Qualifier  string     `json:"qualifier,omitzero" doc:"What limits or scopes the measurement."`
	Artifact   string     `json:"artifact,omitzero" names:"artifacts"`
	Confidence Confidence `json:"confidence,omitzero" doc:"How strongly the evidence supports it."`
	Evidence   []string   `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions `json:"extensions,omitzero"`
}
