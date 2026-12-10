package rcacontract

import "encoding/json"

// Extensions holds what a producer adds beyond this version, one object per
// node, keyed by reverse domain name.
type Extensions map[string]json.RawMessage

// LogcatExtensionKey is the prefix the specification reserves: no other
// producer's extensions may use it.
const LogcatExtensionKey = "ai.logcat"

// Document is one root-cause report. Absent means not stated; an empty array
// states none. Answers answer the question's asks. next_steps, fixes and
// figures are product blocks outside every conformance level, as is the
// conclusion's chain.
type Document struct {
	Schema      string     `json:"$schema,omitzero"`
	SpecVersion string     `json:"spec_version"`
	Producer    Producer   `json:"producer"`
	Disclosure  Disclosure `json:"disclosure"`
	Question    *Question  `json:"question,omitzero"`

	Framing         Framing            `json:"framing,omitzero"`
	ComparisonShape ComparisonShape    `json:"comparison_shape,omitzero"`
	Members         []Member           `json:"members,omitzero"`
	MemberResults   []MemberHypothesis `json:"member_hypotheses,omitzero"`

	Conclusion *Conclusion `json:"conclusion,omitzero"`
	Candidates []Candidate `json:"candidates,omitzero"`
	Tests      []Test      `json:"tests,omitzero"`
	Findings   []Finding   `json:"findings,omitzero"`
	Answers    []Answer    `json:"answers,omitzero"`
	Claims     []Claim     `json:"claims,omitzero"`
	Evidence   []Evidence  `json:"evidence,omitzero"`
	Absences   []Absence   `json:"absences,omitzero"`
	Coverage   []Coverage  `json:"coverage,omitzero"`

	NextSteps []NextStep `json:"next_steps,omitzero"`
	Fixes     []Fix      `json:"fixes,omitzero"`
	Figures   []Figure   `json:"figures,omitzero"`

	Extensions Extensions `json:"extensions,omitzero"`
}

// ExampleProducer is the producer the specification's examples use.
const ExampleProducer = "example-producer"

// Producer names the system that wrote the document.
type Producer struct {
	Name       string     `json:"name"`
	Version    string     `json:"version,omitzero"`
	Extensions Extensions `json:"extensions,omitzero"`
}

// Question is what was asked. AsksCause false says the question asks for no
// cause; absent says nobody stated it. Asks are the requester's further
// questions, each answered at most once in the document's answers.
type Question struct {
	Text       string     `json:"text,omitzero"`
	AsksCause  *bool      `json:"asks_cause,omitzero"`
	Asks       []Ask      `json:"asks,omitzero"`
	Extensions Extensions `json:"extensions,omitzero"`
}

// Ask is one further question the requester asked. Its id is the requester's
// own, unique in the list, and is never renamed.
type Ask struct {
	ID   string     `json:"id"`
	Text string     `json:"text"`
	Kind AnswerKind `json:"kind,omitzero"`
}

// Answer is what the report says of one ask: a value stated, or that the
// files did not tell, or that the ask does not apply. Value is stated with a
// stated answer alone, as the files print it, under its ask's kind.
type Answer struct {
	Ask        string      `json:"ask" names:"asks"`
	State      AnswerState `json:"state"`
	Value      string      `json:"value,omitzero" doc:"The answer as the files print it, under its ask's kind: a count an integer, a time HH:MM:SS with any fraction and Z or UTC where it is UTC, a value a number and its unit. Stated with a stated answer alone. A value is stated only where the files print it, or where it is computed from values the files print; any other answer is not determined."`
	Basis      AnswerBasis `json:"basis,omitzero" doc:"How the value is known. From 0.3.0, stated with a stated answer alone, and required there."`
	Evidence   []string    `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions  `json:"extensions,omitzero"`
}

// Member is one file the report read; ids are document-local (m1, m2, ...).
type Member struct {
	ID         string      `json:"id"`
	Label      string      `json:"label"`
	Name       string      `json:"name,omitzero"`
	Digest     string      `json:"digest,omitzero"`
	State      MemberState `json:"state,omitzero"`
	Extensions Extensions  `json:"extensions,omitzero"`
}

// MemberHypothesis is how one capture of a comparison weighed a hypothesis.
type MemberHypothesis struct {
	Hypothesis string                 `json:"hypothesis"`
	Member     string                 `json:"member" names:"members"`
	Result     MemberHypothesisResult `json:"result"`
	Evidence   []string               `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions             `json:"extensions,omitzero"`
}

// MaxLocusValueBytes bounds one locus step's value: a producer writes none
// longer, and a consumer may refuse a document holding one. A value too long
// to fit is left unstated, never cut.
const MaxLocusValueBytes = 256

// LocusStep is one labelled level of where a cause sits, outermost first. A
// process level's value is written by FormatProcess and read by ParseProcess.
type LocusStep struct {
	Level      LocusLevel      `json:"level"`
	Value      string          `json:"value" doc:"The level's value. On a finding it is as the finding's cited records print it; on the conclusion it is the level the investigation concluded, which the cited records may not print. At the process level it is the process name followed by (pid N), the name read from the cited records or, where they print only the number, from the same capture's other lines. At the member level it names one entry of members by its member id, name or label."`
	Provenance LocusProvenance `json:"provenance,omitzero" since:"0.3.0"`
}

// Conclusion is what the report concludes. Basis is stated with a cause or
// candidates; Candidate names the candidate the conclusion states, and on an
// undetermined conclusion the one the report leads with while committing to
// none (absent: it leads with none); RestsOn names the findings it depends on,
// Claims the claims that state or support the cause, and Chain the steps from
// the symptom back to the cause.
type Conclusion struct {
	State      ConclusionState `json:"state"`
	Basis      Basis           `json:"basis,omitzero"`
	Statement  string          `json:"statement,omitzero"`
	Mechanism  Mechanism       `json:"mechanism,omitzero"`
	Locus      []LocusStep     `json:"locus,omitzero"`
	ReportedAt []LocusStep     `json:"reported_at,omitzero" doc:"Where the failure was reported, never where the cause sits: code the cause was placed at whose only basis is that it printed a record the files show, outermost first. A step here is not in locus. From 0.4.0, stated with a cause alone; absent is not stated, and an empty list states none."`
	Onset      string          `json:"onset,omitzero"`
	Confidence Confidence      `json:"confidence,omitzero"`
	Verified   Verification    `json:"verified,omitzero"`
	Candidate  string          `json:"candidate,omitzero" names:"candidates"`
	RestsOn    []string        `json:"rests_on,omitzero" names:"findings"`
	Claims     []string        `json:"claims,omitzero" names:"claims"`
	Chain      []ChainStep     `json:"chain,omitzero" doc:"The causal chain, listed in order: the step of order 1, at the symptom, first, and each next order after it; the root, at most one, last."`
	Extensions Extensions      `json:"extensions,omitzero"`
}

// ChainStep is one step of the causal chain under a conclusion that states a
// cause (S1, S2, ...): what happened, where, its kind of fault and its role.
// Order runs from 1 at the symptom to the root last, each step caused by the
// one after it; the root step is the conclusion's own cause, its mechanism and
// locus the conclusion's.
type ChainStep struct {
	ID         string      `json:"id"`
	Order      int         `json:"order" doc:"The step's place in the chain, from 1 at the symptom; each step is caused by the step of the next order, and the root's order is the highest."`
	Role       ChainRole   `json:"role,omitzero"`
	Claim      string      `json:"claim,omitzero"`
	Mechanism  Mechanism   `json:"mechanism,omitzero"`
	Locus      []LocusStep `json:"locus,omitzero"`
	Evidence   []string    `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions  `json:"extensions,omitzero"`
}

// Candidate is one ranked cause (C1, C2, ...). Rank is 1-based; a rank two
// candidates share is a tie, also stated by Tied. A ruled-out candidate has
// no rank and states why.
type Candidate struct {
	ID         string      `json:"id"`
	Claim      string      `json:"claim"`
	Rank       int         `json:"rank,omitzero"`
	Tied       bool        `json:"tied,omitzero"`
	Standing   Standing    `json:"standing,omitzero"`
	Mechanism  Mechanism   `json:"mechanism,omitzero"`
	Locus      []LocusStep `json:"locus,omitzero"`
	TestedBy   []string    `json:"tested_by,omitzero" names:"tests"`
	Evidence   []string    `json:"evidence,omitzero" names:"evidence"`
	Claims     []string    `json:"claims,omitzero" names:"claims"`
	RuledOut   *RuledOut   `json:"ruled_out,omitzero"`
	Extensions Extensions  `json:"extensions,omitzero"`
}

// RuledOut is why a candidate no longer stands: the test that ruled it out,
// or the evidence that refutes it.
type RuledOut struct {
	By       string   `json:"by,omitzero" names:"tests"`
	Reason   string   `json:"reason"`
	Evidence []string `json:"evidence,omitzero" names:"evidence"`
}

// Test is one observation that tells candidates apart (T1, T2, ...): what it
// read of each candidate it was between, and the look that read it.
type Test struct {
	ID          string       `json:"id"`
	Observation string       `json:"observation"`
	Between     []string     `json:"between" names:"candidates"`
	Results     []TestResult `json:"results"`
	Look        *Locator     `json:"look,omitzero"`
	Evidence    []string     `json:"evidence,omitzero" names:"evidence"`
	Extensions  Extensions   `json:"extensions,omitzero"`
}

// TestResult is what a test's value read did to one candidate.
type TestResult struct {
	Candidate string          `json:"candidate" names:"candidates"`
	Result    CandidateResult `json:"result"`
	Value     string          `json:"value,omitzero"`
}

// Finding is one ranked finding (F1, F2, ...); Mechanism is the kind of fault
// it names, absent where it names none.
type Finding struct {
	ID         string      `json:"id"`
	Claim      string      `json:"claim"`
	Severity   Severity    `json:"severity,omitzero"`
	Confidence Confidence  `json:"confidence,omitzero"`
	Members    []string    `json:"members,omitzero" names:"members"`
	Mechanism  Mechanism   `json:"mechanism,omitzero"`
	Locus      []LocusStep `json:"locus,omitzero"`
	Evidence   []string    `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions  `json:"extensions,omitzero"`
}

// Claim is one asserting sentence of the report and the evidence it cites;
// an empty evidence list states it cites none.
type Claim struct {
	ID         string     `json:"id"`
	Text       string     `json:"text"`
	Evidence   []string   `json:"evidence" names:"evidence"`
	Extensions Extensions `json:"extensions,omitzero"`
}

// Evidence is one cited item (E1, E2, ...) and where to read it.
type Evidence struct {
	ID          string     `json:"id"`
	At          Locator    `json:"at"`
	Description string     `json:"description,omitzero"`
	Quote       string     `json:"quote,omitzero"`
	QuoteState  QuoteState `json:"quote_state"`
	Extensions  Extensions `json:"extensions,omitzero"`
}

// Locator says where something is, in the artifact's own numbering. Ref is
// the canonical string; the other fields are the kind's typed parts.
type Locator struct {
	Kind   LocatorKind `json:"kind"`
	Member string      `json:"member,omitzero" names:"members"`
	Ref    string      `json:"ref"`

	// lines and source: Path is the entry inside a container, or the source
	// file; Start and End are 1-based lines.
	Path    string `json:"path,omitzero"`
	Start   int    `json:"start,omitzero"`
	End     int    `json:"end,omitzero"`
	Time    string `json:"time,omitzero"`
	TimeEnd string `json:"time_end,omitzero"`

	// record
	Numbering Numbering         `json:"numbering,omitzero"`
	Record    int64             `json:"record,omitzero"`
	Table     string            `json:"table,omitzero"`
	Topic     string            `json:"topic,omitzero"`
	Key       map[string]string `json:"key,omitzero"`

	// region: Path is the region file.
	Address string       `json:"address,omitzero"`
	Space   AddressSpace `json:"space,omitzero"`
	Offset  *int64       `json:"offset,omitzero"`
	Length  int64        `json:"length,omitzero"`

	// query: what was searched and what the look found.
	Scope       QueryScope `json:"scope,omitzero"`
	Window      *Window    `json:"window,omitzero"`
	Description string     `json:"description,omitzero"`
	Result      LookResult `json:"result,omitzero"`
	Bounded     bool       `json:"bounded,omitzero"`
	Count       *int64     `json:"count,omitzero"`

	// source
	Codebase string `json:"codebase,omitzero"`
	Revision string `json:"revision,omitzero"`
	Function string `json:"function,omitzero"`

	// web
	URL   string `json:"url,omitzero"`
	Title string `json:"title,omitzero"`

	// derived
	Name string `json:"name,omitzero"`

	// computed: Purpose is what the computation measures, Inputs the evidence
	// ids it was computed from, InputsUncited how many inputs no evidence item
	// states. Never its program or its value.
	Purpose       string   `json:"purpose,omitzero"`
	Inputs        []string `json:"inputs,omitzero" names:"evidence"`
	InputsUncited int      `json:"inputs_uncited,omitzero"`

	Extensions Extensions `json:"extensions,omitzero"`
}

// Window is a stated time range.
type Window struct {
	Start string `json:"start,omitzero"`
	End   string `json:"end,omitzero"`
}

// Absence is one absence the report states (A1, A2, ...), the term its look
// searched for (absent where not stated) and the look behind it; only a look
// whose result is none asserts the absence.
type Absence struct {
	ID         string     `json:"id"`
	Term       string     `json:"term,omitzero"`
	Claim      string     `json:"claim,omitzero" names:"claims"`
	Look       Locator    `json:"look"`
	Extensions Extensions `json:"extensions,omitzero"`
}

// Coverage is how much of one file was read, and where the evidence stopped.
type Coverage struct {
	Member     string        `json:"member" names:"members"`
	State      CoverageState `json:"state"`
	Stops      []string      `json:"stops,omitzero"`
	Extensions Extensions    `json:"extensions,omitzero"`
}

// NextStep is one recommended action.
type NextStep struct {
	Text       string     `json:"text"`
	Member     string     `json:"member,omitzero" names:"members"`
	Extensions Extensions `json:"extensions,omitzero"`
}

// Fix is one proposed change and what checking it found: Target is what the
// change changes, and Upstream the existing upstream changes the report names
// as the fix (absent: it names none).
type Fix struct {
	At         *Locator         `json:"at,omitzero"`
	Kind       FixKind          `json:"kind"`
	Change     string           `json:"change"`
	Verdict    FixVerdict       `json:"verdict,omitzero"`
	Target     *FixTarget       `json:"target,omitzero"`
	Upstream   []UpstreamChange `json:"upstream,omitzero"`
	Extensions Extensions       `json:"extensions,omitzero"`
}

// FixTarget is what a proposed fix changes: the kind of change and where it
// lands, and for a configuration value the value before and after it.
type FixTarget struct {
	Kind   ChangeKind  `json:"kind"`
	Locus  []LocusStep `json:"locus,omitzero"`
	Before string      `json:"before,omitzero" doc:"The value before the change, as the files print it; stated for a configuration value alone."`
	After  string      `json:"after,omitzero" doc:"The value the change sets; stated for a configuration value alone."`
}

// UpstreamChange is one existing upstream change a report names as the fix,
// by its identifier, never prose.
type UpstreamChange struct {
	Kind     UpstreamKind `json:"kind"`
	Ref      string       `json:"ref" doc:"The identifier as the report names it: the change's web address, a commit hash of 7 to 64 hexadecimal digits, or a change number."`
	Codebase string       `json:"codebase,omitzero" doc:"The repository or project the change is in, as the report names it."`
}

// Figure is one headline measurement.
type Figure struct {
	Label      string     `json:"label"`
	Value      string     `json:"value"`
	Qualifier  string     `json:"qualifier,omitzero"`
	Member     string     `json:"member,omitzero" names:"members"`
	Confidence Confidence `json:"confidence,omitzero"`
	Evidence   []string   `json:"evidence,omitzero" names:"evidence"`
	Extensions Extensions `json:"extensions,omitzero"`
}
