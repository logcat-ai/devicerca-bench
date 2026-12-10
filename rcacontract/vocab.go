package rcacontract

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// term is one enum word and its meaning.
type term struct{ word, meaning string }

// vocab is one enum's terms, indexed by value; index 0 is unknown.
// writesUnknown marks the one enum a producer may write unknown on; since is
// the version that added a word (versionAt), for each word a later version added;
// reworded is the meaning a published version's schema states before from;
// rewordedFrom is a schema-only rewording starting at from (leaving Describe() untouched for 0.x).
type vocab struct {
	kind          string
	terms         []term
	writesUnknown bool
	since         map[string]int64
	reworded      map[string]rewording
	rewordedFrom  map[string]rewording
}

// rewording is a word's meaning relative to version from (versionAtMajor).
type rewording struct {
	from    int64
	meaning string
}

// meaningAt is t's meaning in a document stating version at (versionAtMajor).
func (v *vocab) meaningAt(t term, at int64) string {
	if r, ok := v.rewordedFrom[t.word]; ok && at >= r.from {
		return r.meaning
	}
	if r, ok := v.reworded[t.word]; ok && at >= 0 && at < r.from {
		return r.meaning
	}
	return t.meaning
}

// vocabularied is every enum type; the schema and the strict decoder read
// its wire words through it (wireTerms).
type vocabularied interface{ vocabulary() *vocab }

func (v *vocab) word(n uint8) string {
	if int(n) < len(v.terms) {
		return v.terms[n].word
	}
	return fmt.Sprintf("%s(%d)", v.kind, n)
}

func (v *vocab) describe(n uint8) string {
	if int(n) < len(v.terms) {
		return v.terms[n].meaning
	}
	return v.terms[0].meaning
}

func (v *vocab) marshal(n uint8) ([]byte, error) {
	switch {
	case int(n) >= len(v.terms):
		return nil, fmt.Errorf("%s: no word for %d", v.kind, n)
	case n == 0 && !v.writesUnknown:
		return nil, errors.New(v.kind + ": unknown is read, never written")
	}
	return []byte(v.terms[n].word), nil
}

// parse reads a word exactly; an unrecognised one is unknown, never an error.
func (v *vocab) parse(b []byte) uint8 {
	for i := 1; i < len(v.terms); i++ {
		if v.terms[i].word == string(b) {
			return uint8(i)
		}
	}
	return 0
}

// wireTerms are the terms a document may carry for this enum.
func (v *vocab) wireTerms() []term {
	if v.writesUnknown {
		return append(slices.Clone(v.terms[1:]), v.terms[0])
	}
	return slices.Clone(v.terms[1:])
}

// words is the words a document may write for this enum, in wireTerms order.
func (v *vocab) words() []string {
	out := make([]string, 0, len(v.terms))
	for _, t := range v.wireTerms() {
		out = append(out, t.word)
	}
	return out
}

// has reports whether a document may write word for this enum.
func (v *vocab) has(word string) bool {
	for i, t := range v.terms {
		if t.word == word && (i > 0 || v.writesUnknown) {
			return true
		}
	}
	return false
}

// OneOf is how a refusal offers the words a field takes: one of "a", "b".
func OneOf(words []string) string {
	q := make([]string, len(words))
	for i, w := range words {
		q[i] = strconv.Quote(w)
	}
	return "one of " + strings.Join(q, ", ")
}

// Roster is enum E's values a producer may write other than unknown, in
// declaration order.
func Roster[E interface {
	~uint8
	vocabulary() *vocab
}]() []E {
	var e E
	return rosterOf[E](e.vocabulary())
}

// rosterOf is v's values other than unknown, in declaration order.
func rosterOf[E ~uint8](v *vocab) []E {
	out := make([]E, 0, len(v.terms)-1)
	for i := 1; i < len(v.terms); i++ {
		out = append(out, E(i))
	}
	return out
}

// Words is enum E's words a producer may write other than unknown, in
// declaration order: Roster's values as the wire spells them.
func Words[E interface {
	~uint8
	vocabulary() *vocab
}]() []string {
	var e E
	v := e.vocabulary()
	out := make([]string, 0, len(v.terms)-1)
	for _, t := range v.terms[1:] {
		out = append(out, t.word)
	}
	return out
}

// Disclosure is what a document carries of its report. There is one value: a
// document carries everything its report states, and whoever passes it on
// passes it on whole. The field stays required so a reader of an earlier
// 0.x document finds it where it was.
type Disclosure uint8

const (
	DisclosureUnknown Disclosure = iota
	DisclosureFull
)

var disclosures = vocab{kind: "disclosure", terms: []term{
	{"unknown", "What the document carries is not stated in a form this reader knows."},
	{"full", "Everything the report states, quotes and file names included."},
}}

func (d Disclosure) String() string                { return disclosures.word(uint8(d)) }
func (d Disclosure) Describe() string              { return disclosures.describe(uint8(d)) }
func (d Disclosure) MarshalText() ([]byte, error)  { return disclosures.marshal(uint8(d)) }
func (d *Disclosure) UnmarshalText(b []byte) error { *d = Disclosure(disclosures.parse(b)); return nil }
func (Disclosure) vocabulary() *vocab              { return &disclosures }

// QuoteState says what became of an evidence item's quote.
type QuoteState uint8

const (
	QuoteUnknown QuoteState = iota
	QuoteIncluded
	QuoteNotHeld
	QuoteTruncated
)

var quoteStates = vocab{kind: "quote_state", terms: []term{
	{"unknown", "Whether a quote exists is not stated in a form this reader knows."},
	{"included", "The quote is included in full."},
	{"not_held", "No quote was held for this evidence."},
	{"truncated", "The quote is included in part."},
}}

func (q QuoteState) String() string                { return quoteStates.word(uint8(q)) }
func (q QuoteState) Describe() string              { return quoteStates.describe(uint8(q)) }
func (q QuoteState) MarshalText() ([]byte, error)  { return quoteStates.marshal(uint8(q)) }
func (q *QuoteState) UnmarshalText(b []byte) error { *q = QuoteState(quoteStates.parse(b)); return nil }
func (QuoteState) vocabulary() *vocab              { return &quoteStates }

// ConclusionState is what the report concludes.
type ConclusionState uint8

const (
	ConclusionUnknown ConclusionState = iota
	ConclusionCause
	ConclusionCandidates
	ConclusionUndetermined
	ConclusionNoFault
	ConclusionNone
)

var conclusionStates = vocab{kind: "conclusion_state", terms: []term{
	{"unknown", "The conclusion is not stated in a form this reader knows. It is not a cause."},
	{"cause", "One cause the report commits to; the basis says whether it was told apart from its rivals."},
	{"candidates", "Ranked causes; the report commits to none."},
	{"undetermined", "The files do not record the cause."},
	{"no_fault", "Nothing failed in the files."},
	{"none", "No conclusion was reached or asked for."},
}}

func (s ConclusionState) String() string               { return conclusionStates.word(uint8(s)) }
func (s ConclusionState) Describe() string             { return conclusionStates.describe(uint8(s)) }
func (s ConclusionState) MarshalText() ([]byte, error) { return conclusionStates.marshal(uint8(s)) }
func (s *ConclusionState) UnmarshalText(b []byte) error {
	*s = ConclusionState(conclusionStates.parse(b))
	return nil
}
func (ConclusionState) vocabulary() *vocab { return &conclusionStates }

// IsCause reports a conclusion stating one cause; unknown never is.
func (s ConclusionState) IsCause() bool { return s == ConclusionCause }

// Basis is why the conclusion stands as it does: whether the rival causes
// were told apart by a test, or why not. Stated with a cause or candidates.
type Basis uint8

const (
	BasisUnknown Basis = iota
	BasisDecidedByTest
	BasisRivalsRemain
	BasisUnconfirmed
	BasisContradicted
)

var bases = vocab{kind: "basis", terms: []term{
	{"unknown", "The basis is not stated in a form this reader knows. It is not a decided test."},
	{"decided_by_test", "A value read meets the leading cause's condition, none fails it, and every rival was told apart from it or ruled out."},
	{"rivals_remain", "At least one rival cause was neither told apart from the leading cause nor ruled out."},
	{"unconfirmed", "No rival cause remains, and no value read confirms the leading cause."},
	{"contradicted", "A value read fails the leading cause's condition, or an observation read is inconsistent with it."},
}}

func (b Basis) String() string                { return bases.word(uint8(b)) }
func (b Basis) Describe() string              { return bases.describe(uint8(b)) }
func (b Basis) MarshalText() ([]byte, error)  { return bases.marshal(uint8(b)) }
func (b *Basis) UnmarshalText(t []byte) error { *b = Basis(bases.parse(t)); return nil }
func (Basis) vocabulary() *vocab              { return &bases }

// Mechanism is the kind of fault a cause names.
type Mechanism uint8

var mechanisms = vocab{kind: "mechanism", terms: []term{
	{"unknown", "The kind is not stated in a form this reader knows."},
	{"use_after_free", "Memory used after it was released."},
	{"double_free", "The same memory released twice."},
	{"out_of_bounds_access", "A read or write past the bounds of a buffer or allocation."},
	{"null_dereference", "Use of a pointer or reference that was never set."},
	{"uninitialized_read", "A value read before anything wrote it."},
	{"reference_count_error", "A reference count that no longer matches its real holders."},
	{"pointer_provenance_violation", "Live memory freed or used through a pointer other than the one its allocation returned."},
	{"data_race", "The same data used by two threads without synchronization, at least one of them writing."},
	{"deadlock", "Two or more parties each waiting for something another one holds."},
	{"lock_discipline_violation", "Locks each taken legally on their own but wrongly together."},
	{"execution_context_violation", "An operation run in a context that does not allow it."},
	{"lock_contention", "Many parties queued on one lock, so work stalls without any cycle."},
	{"resource_exhaustion", "Demand for a limited resource exceeded the supply."},
	{"resource_leak", "A resource taken and never given back."},
	{"unbounded_wait", "A wait with no limit, ended only by a watchdog if at all."},
	{"scheduling_starvation", "Work ready to run kept off the processor, priority inversion included."},
	{"expensive_work_on_critical_path", "Costly work run synchronously on a path whose latency is the requirement, so the path is slow though nothing fails."},
	{"input_validation_failure", "Input from outside accepted without the check it needed."},
	{"arithmetic_error", "A calculation that overflowed, truncated or divided by zero."},
	{"state_machine_violation", "A change of state the design does not allow."},
	{"type_mismatch", "Within one build, code or data used as a type other than the one it is declared as (a function's signature, a structure, a cast)."},
	{"error_handling_omission", "An error returned and not handled, or a cleanup skipped."},
	{"missed_notification", "Work waiting for an event or signal that never reaches it."},
	{"hardware_fault", "Hardware that failed or reported an error it could not correct."},
	{"configuration_error", "Correct behavior for a configuration that was wrong."},
	{"binary_interface_mismatch", "A prebuilt binary compiled against a different version of a library's interface (layout, size, calling convention) than the one it runs against."},
	{"permission_violation", "An access refused, or allowed where it should not have been."},
	{"timing_violation", "A deadline or timeout missed where meeting it is the requirement."},
	{"external_condition", "A condition outside the system, which the system met rather than caused."},
	{"false_detection", "A sensor or detector that reported something that did not happen."},
	{"unclassified", "A cause no kind on this list fits."},
}, since: map[string]int64{"pointer_provenance_violation": versionAt(5, 0), "binary_interface_mismatch": versionAt(5, 0),
	"expensive_work_on_critical_path": versionAt(6, 0), "type_mismatch": versionAt(6, 0)},
	rewordedFrom: map[string]rewording{
		"use_after_free":   {versionAtMajor(1, 0, 0), "Use of freed memory through a non-null dangling pointer."},
		"null_dereference": {versionAtMajor(1, 0, 0), "Dereference of a null pointer or reference, whether never set, returned null, or cleared to null."},
	}}

// carriedAt reports whether a document stating version at (versionAtMajor) may carry word: a word a
// later version added is not (since), every other is, and a version this reader does not read (-1)
// asserts no gap. The one rule the strict decoder refuses by and CarriesMechanism answers by.
func (v *vocab) carriedAt(word string, at int64) bool {
	return at < 0 || v.since[word] <= at
}

// CarriesMechanism reports whether a document stating spec version spec can carry mechanism word
// w (carriedAt). A version this reader does not read, or a word that is no mechanism, asserts no
// gap: true.
func CarriesMechanism(spec, w string) bool { return carries(&mechanisms, spec, w) }

// CarriesLocusLevel is CarriesMechanism for locus level word w.
func CarriesLocusLevel(spec, w string) bool { return carries(&locusLevels, spec, w) }

// carries is whether a document stating spec version spec can carry word w of v (carriedAt); a
// version this reader does not read asserts no gap.
func carries(v *vocab, spec, w string) bool {
	at, ok := versionOrderAny(spec)
	return !ok || v.carriedAt(w, at)
}

func (m Mechanism) String() string                { return mechanisms.word(uint8(m)) }
func (m Mechanism) Describe() string              { return mechanisms.describe(uint8(m)) }
func (m Mechanism) MarshalText() ([]byte, error)  { return mechanisms.marshal(uint8(m)) }
func (m *Mechanism) UnmarshalText(b []byte) error { *m = Mechanism(mechanisms.parse(b)); return nil }
func (Mechanism) vocabulary() *vocab              { return &mechanisms }

// Confidence is how strongly the evidence supports a statement.
type Confidence uint8

const (
	ConfidenceUnknown Confidence = iota
	ConfidenceHigh
	ConfidenceMedium
	ConfidenceLow
)

var confidences = vocab{kind: "confidence", terms: []term{
	{"unknown", "The confidence is not stated in a form this reader knows."},
	{"high", "The evidence supports it strongly."},
	{"medium", "The evidence supports it with gaps."},
	{"low", "The evidence supports it weakly."},
}}

func (c Confidence) String() string                { return confidences.word(uint8(c)) }
func (c Confidence) Describe() string              { return confidences.describe(uint8(c)) }
func (c Confidence) MarshalText() ([]byte, error)  { return confidences.marshal(uint8(c)) }
func (c *Confidence) UnmarshalText(b []byte) error { *c = Confidence(confidences.parse(b)); return nil }
func (Confidence) vocabulary() *vocab              { return &confidences }

// Verification is whether the report was checked against its evidence.
type Verification uint8

const (
	VerificationUnknown Verification = iota
	VerificationChecked
	VerificationNotChecked
)

var verifications = vocab{kind: "verification", terms: []term{
	{"unknown", "Whether the report was checked is not stated in a form this reader knows. It is not checked."},
	{"checked", "The report was checked against the evidence it cites."},
	{"not_checked", "The report was not checked against the evidence it cites."},
}}

func (v Verification) String() string               { return verifications.word(uint8(v)) }
func (v Verification) Describe() string             { return verifications.describe(uint8(v)) }
func (v Verification) MarshalText() ([]byte, error) { return verifications.marshal(uint8(v)) }
func (v *Verification) UnmarshalText(b []byte) error {
	*v = Verification(verifications.parse(b))
	return nil
}
func (Verification) vocabulary() *vocab { return &verifications }

// LocusLevel names what one step of a locus names: the generic four, then
// each surface's own coordinate names. path is defined from 0.7.1 (since), so
// no 0.6.x schema lists it and a strict 0.6.x reader refuses it; the enum holds
// it so a 0.7.1 or 1.x path step reads cleanly.
type LocusLevel uint8

var locusLevels = vocab{kind: "locus_level", terms: []term{
	{"unknown", "The level is not stated in a form this reader knows."},
	{"member", "A file of the report."},
	{"process", "A process."},
	{"component", "A component within a process or system."},
	{"function", "A function."},
	{"subsystem", "A kernel subsystem."},
	{"file", "A source file."},
	{"package", "An application package."},
	{"thread", "A thread."},
	{"behaviour", "A behaviour of a process or thread."},
	{"endpoint", "A network endpoint."},
	{"protocol", "A network protocol."},
	{"flow", "A network flow."},
	{"protocol_layer", "A radio protocol layer."},
	{"procedure", "A radio procedure."},
	{"cause_code", "A cause code a protocol states."},
	{"bus", "A vehicle bus."},
	{"node", "A node on a vehicle bus."},
	{"signal", "A signal on a vehicle bus."},
	{"source", "A source of log records."},
	{"event", "An event a source records."},
	{"document", "A configuration document."},
	{"section", "A section of a configuration document."},
	{"setting", "A setting in a configuration document."},
	{"message", "A message a node sends on a vehicle bus."},
	{"database", "A database file as captured."},
	{"table", "A table in a database."},
	{"row", "A row of a database table."},
	{"ecu", "An electronic control unit a DLT trace names."},
	{"application", "An application on an electronic control unit."},
	{"context", "A logging context of an application."},
	{"path", "A routed path through a network, or a router or hop on it, where the cause lies on the route between the capture point and a destination rather than at either end."},
}, since: map[string]int64{"path": versionAt(7, 1)}}

func (l LocusLevel) String() string                { return locusLevels.word(uint8(l)) }
func (l LocusLevel) Describe() string              { return locusLevels.describe(uint8(l)) }
func (l LocusLevel) MarshalText() ([]byte, error)  { return locusLevels.marshal(uint8(l)) }
func (l *LocusLevel) UnmarshalText(b []byte) error { *l = LocusLevel(locusLevels.parse(b)); return nil }
func (LocusLevel) vocabulary() *vocab              { return &locusLevels }

// LocusProvenance is whether the files print a locus step's name, or the
// report placed the cause at that level without the files printing it.
type LocusProvenance uint8

const (
	ProvenanceUnknown LocusProvenance = iota
	ProvenancePrinted
	ProvenanceStated
)

var locusProvenances = vocab{kind: "locus_provenance", terms: []term{
	{"unknown", "Whether the files print the name is not stated in a form this reader knows. It is not printed."},
	{"printed", "The files print the name at this level: the records the step's evidence cites, or, for a process named from its number, the same capture's other lines."},
	{"stated", "The report placed the cause at this level; the files the report read do not print the name."},
}}

func (p LocusProvenance) String() string               { return locusProvenances.word(uint8(p)) }
func (p LocusProvenance) Describe() string             { return locusProvenances.describe(uint8(p)) }
func (p LocusProvenance) MarshalText() ([]byte, error) { return locusProvenances.marshal(uint8(p)) }
func (p *LocusProvenance) UnmarshalText(b []byte) error {
	*p = LocusProvenance(locusProvenances.parse(b))
	return nil
}
func (LocusProvenance) vocabulary() *vocab { return &locusProvenances }

// Standing is what the tests left of a candidate cause.
type Standing uint8

const (
	StandingUnknown Standing = iota
	StandingConsistentWithTests
	StandingUntested
	StandingRuledOutByTest
	StandingRefuted
)

var standings = vocab{kind: "standing", terms: []term{
	{"unknown", "The standing is not stated in a form this reader knows. It is not consistent with the tests."},
	{"consistent_with_tests", "Every test that judged it on a value read is consistent with it."},
	{"untested", "No test judged it on a value read."},
	{"ruled_out_by_test", "A test's value read failed its condition."},
	{"refuted", "An observation read is inconsistent with it."},
}}

func (s Standing) String() string                { return standings.word(uint8(s)) }
func (s Standing) Describe() string              { return standings.describe(uint8(s)) }
func (s Standing) MarshalText() ([]byte, error)  { return standings.marshal(uint8(s)) }
func (s *Standing) UnmarshalText(b []byte) error { *s = Standing(standings.parse(b)); return nil }
func (Standing) vocabulary() *vocab              { return &standings }

// IsConsistentWithTests reports the one standing the tests left intact;
// unknown never is.
func (s Standing) IsConsistentWithTests() bool { return s == StandingConsistentWithTests }

// SettledByTest reports a standing a test or an observation decided: consistent
// with the tests, ruled out by a test, or refuted. Untested and unknown never are.
func (s Standing) SettledByTest() bool {
	switch s {
	case StandingConsistentWithTests, StandingRuledOutByTest, StandingRefuted:
		return true
	default:
		return false
	}
}

// CandidateResult is what one test's value read did to one candidate.
type CandidateResult uint8

const (
	CandidateResultUnknown CandidateResult = iota
	CandidateSupported
	CandidateEliminated
	CandidateUntested
)

var candidateResults = vocab{kind: "candidate_result", terms: []term{
	{"unknown", "The result is not stated in a form this reader knows."},
	{"supported", "The value read meets the candidate's condition."},
	{"eliminated", "The value read fails the candidate's condition."},
	{"untested", "No value was read for the candidate's condition."},
}}

func (r CandidateResult) String() string               { return candidateResults.word(uint8(r)) }
func (r CandidateResult) Describe() string             { return candidateResults.describe(uint8(r)) }
func (r CandidateResult) MarshalText() ([]byte, error) { return candidateResults.marshal(uint8(r)) }
func (r *CandidateResult) UnmarshalText(b []byte) error {
	*r = CandidateResult(candidateResults.parse(b))
	return nil
}
func (CandidateResult) vocabulary() *vocab { return &candidateResults }

// LookResult is what one look at the files found: the four answers. Only
// none asserts absence, and unknown is the one word a producer may write
// on any enum.
type LookResult uint8

const (
	LookUnknown LookResult = iota
	LookFound
	LookNone
	LookCouldNotLook
)

var lookResults = vocab{kind: "look_result", writesUnknown: true, terms: []term{
	{"unknown", "What the look found is not known. It never means nothing was found."},
	{"found", "The look found what it looked for."},
	{"none", "The look searched its whole scope and found nothing."},
	{"could_not_look", "The look could not be made."},
}}

func (r LookResult) String() string                { return lookResults.word(uint8(r)) }
func (r LookResult) Describe() string              { return lookResults.describe(uint8(r)) }
func (r LookResult) MarshalText() ([]byte, error)  { return lookResults.marshal(uint8(r)) }
func (r *LookResult) UnmarshalText(b []byte) error { *r = LookResult(lookResults.parse(b)); return nil }
func (LookResult) vocabulary() *vocab              { return &lookResults }

// AssertsAbsence reports the one answer that states nothing was there;
// unknown never does.
func (r LookResult) AssertsAbsence() bool { return r == LookNone }

// LocatorKind is how a locator resolves.
type LocatorKind uint8

const (
	LocatorUnknown LocatorKind = iota
	LocatorLines
	LocatorRecord
	LocatorRegion
	LocatorQuery
	LocatorSource
	LocatorWeb
	LocatorDerived
	LocatorComputed
)

var locatorKinds = vocab{kind: "locator_kind", terms: []term{
	{"unknown", "The kind is not stated in a form this reader knows. The locator does not resolve."},
	{"lines", "Lines of the file as uploaded, numbered from 1."},
	{"record", "A record of the file as uploaded, in the file's own numbering."},
	{"region", "A byte region of a memory image."},
	{"query", "A search over a file: its scope and what it found."},
	{"source", "Lines of source code at a stated revision."},
	{"web", "A web page."},
	{"derived", "A position this report cannot state in the file's own numbering. It does not resolve."},
	{"computed", "A value computed from other evidence, never verified: what it measures and the evidence it was computed from. It is no position in a file."},
}}

func (k LocatorKind) String() string               { return locatorKinds.word(uint8(k)) }
func (k LocatorKind) Describe() string             { return locatorKinds.describe(uint8(k)) }
func (k LocatorKind) MarshalText() ([]byte, error) { return locatorKinds.marshal(uint8(k)) }
func (k *LocatorKind) UnmarshalText(b []byte) error {
	*k = LocatorKind(locatorKinds.parse(b))
	return nil
}
func (LocatorKind) vocabulary() *vocab { return &locatorKinds }

// Numbering is the file's own record numbering a record locator uses.
type Numbering uint8

const (
	NumberingUnknown Numbering = iota
	NumberingFrame
	NumberingPacket
	NumberingMessage
	NumberingRowID
	NumberingPrintkSeq
	NumberingTopicIndex
)

var numberings = vocab{kind: "numbering", terms: []term{
	{"unknown", "The numbering is not stated in a form this reader knows. The locator does not resolve."},
	{"frame", "A frame number as packet capture tools show it, from 1."},
	{"packet", "A packet's index in the file."},
	{"message", "A message's index in the file."},
	{"rowid", "A row's id in the named table."},
	{"printk_seq", "A kernel log record's sequence number."},
	{"topic_index", "A message's index within the named topic."},
}}

func (n Numbering) String() string                { return numberings.word(uint8(n)) }
func (n Numbering) Describe() string              { return numberings.describe(uint8(n)) }
func (n Numbering) MarshalText() ([]byte, error)  { return numberings.marshal(uint8(n)) }
func (n *Numbering) UnmarshalText(b []byte) error { *n = Numbering(numberings.parse(b)); return nil }
func (Numbering) vocabulary() *vocab              { return &numberings }

// AddressSpace is the space a region's address is in.
type AddressSpace uint8

const (
	AddressSpaceUnknown AddressSpace = iota
	AddressSpacePhysical
	AddressSpaceVirtual
)

var addressSpaces = vocab{kind: "address_space", terms: []term{
	{"unknown", "The space is not stated in a form this reader knows."},
	{"physical", "A physical memory address."},
	{"virtual", "A virtual memory address."},
}}

func (a AddressSpace) String() string               { return addressSpaces.word(uint8(a)) }
func (a AddressSpace) Describe() string             { return addressSpaces.describe(uint8(a)) }
func (a AddressSpace) MarshalText() ([]byte, error) { return addressSpaces.marshal(uint8(a)) }
func (a *AddressSpace) UnmarshalText(b []byte) error {
	*a = AddressSpace(addressSpaces.parse(b))
	return nil
}
func (AddressSpace) vocabulary() *vocab { return &addressSpaces }

// QueryScope is how much of a file a search covered.
type QueryScope uint8

const (
	QueryScopeUnknown QueryScope = iota
	QueryScopeWholeMember
	QueryScopeSearched
	QueryScopeRead
)

var queryScopes = vocab{kind: "query_scope", terms: []term{
	{"unknown", "The scope is not stated in a form this reader knows. It is not the whole file."},
	{"whole_member", "The whole file."},
	{"searched", "The part, window or bounds the search names."},
	{"read", "Only what was read or sampled."},
}}

func (q QueryScope) String() string                { return queryScopes.word(uint8(q)) }
func (q QueryScope) Describe() string              { return queryScopes.describe(uint8(q)) }
func (q QueryScope) MarshalText() ([]byte, error)  { return queryScopes.marshal(uint8(q)) }
func (q *QueryScope) UnmarshalText(b []byte) error { *q = QueryScope(queryScopes.parse(b)); return nil }
func (QueryScope) vocabulary() *vocab              { return &queryScopes }

// Severity is a finding's weight.
type Severity uint8

const (
	SeverityUnknown Severity = iota
	SeverityCritical
	SeverityWarning
	SeverityInfo
	SeverityOK
)

var severities = vocab{kind: "severity", terms: []term{
	{"unknown", "The weight is not stated in a form this reader knows."},
	{"critical", "A failure that breaks the device or the user's task."},
	{"warning", "A problem that degrades behavior."},
	{"info", "Context worth knowing."},
	{"ok", "Working as expected."},
}}

func (s Severity) String() string                { return severities.word(uint8(s)) }
func (s Severity) Describe() string              { return severities.describe(uint8(s)) }
func (s Severity) MarshalText() ([]byte, error)  { return severities.marshal(uint8(s)) }
func (s *Severity) UnmarshalText(b []byte) error { *s = Severity(severities.parse(b)); return nil }
func (Severity) vocabulary() *vocab              { return &severities }

// MemberState is whether a file answered what the report asked of it.
type MemberState uint8

const (
	MemberStateUnknown MemberState = iota
	MemberAnswered
	MemberAnsweredInPart
	MemberCouldNotAsk
)

var memberStates = vocab{kind: "member_state", terms: []term{
	{"unknown", "Whether the file answered is not stated in a form this reader knows. It is not answered."},
	{"answered", "The file answered what was asked of it."},
	{"answered_in_part", "The file answered part of what was asked of it."},
	{"could_not_ask", "The file could not be asked."},
}}

func (s MemberState) String() string               { return memberStates.word(uint8(s)) }
func (s MemberState) Describe() string             { return memberStates.describe(uint8(s)) }
func (s MemberState) MarshalText() ([]byte, error) { return memberStates.marshal(uint8(s)) }
func (s *MemberState) UnmarshalText(b []byte) error {
	*s = MemberState(memberStates.parse(b))
	return nil
}
func (MemberState) vocabulary() *vocab { return &memberStates }

// Framing is what the investigation was over.
type Framing uint8

const (
	FramingUnknown Framing = iota
	FramingCapture
	FramingComparison
)

var framings = vocab{kind: "framing", terms: []term{
	{"unknown", "The framing is not stated in a form this reader knows."},
	{"capture", "One capture, however many files it holds."},
	{"comparison", "Several captures compared."},
}}

func (f Framing) String() string                { return framings.word(uint8(f)) }
func (f Framing) Describe() string              { return framings.describe(uint8(f)) }
func (f Framing) MarshalText() ([]byte, error)  { return framings.marshal(uint8(f)) }
func (f *Framing) UnmarshalText(b []byte) error { *f = Framing(framings.parse(b)); return nil }
func (Framing) vocabulary() *vocab              { return &framings }

// ComparisonShape is how a comparison's captures related.
type ComparisonShape uint8

const (
	ComparisonShapeUnknown ComparisonShape = iota
	ComparisonSingle
	ComparisonRegression
	ComparisonConsistent
	ComparisonDivergent
)

var comparisonShapes = vocab{kind: "comparison_shape", terms: []term{
	{"unknown", "The shape is not stated in a form this reader knows."},
	{"single", "One capture stands alone."},
	{"delta_regression", "A later capture fails where an earlier one did not."},
	{"delta_consistent", "The captures show the same behavior."},
	{"delta_divergent", "The captures differ without one being a regression of the other."},
}}

func (c ComparisonShape) String() string               { return comparisonShapes.word(uint8(c)) }
func (c ComparisonShape) Describe() string             { return comparisonShapes.describe(uint8(c)) }
func (c ComparisonShape) MarshalText() ([]byte, error) { return comparisonShapes.marshal(uint8(c)) }
func (c *ComparisonShape) UnmarshalText(b []byte) error {
	*c = ComparisonShape(comparisonShapes.parse(b))
	return nil
}
func (ComparisonShape) vocabulary() *vocab { return &comparisonShapes }

// CoverageState is how much of a file the report read.
type CoverageState uint8

const (
	CoverageUnknown CoverageState = iota
	CoverageComplete
	CoveragePartial
	CoverageNotRead
)

var coverageStates = vocab{kind: "coverage_state", terms: []term{
	{"unknown", "How much was read is not stated in a form this reader knows. It is not complete."},
	{"complete", "The file was read wherever the question needed it."},
	{"partial", "Part of the file the question needed was not read; the stops say where."},
	{"not_read", "The file was not read."},
}}

func (c CoverageState) String() string               { return coverageStates.word(uint8(c)) }
func (c CoverageState) Describe() string             { return coverageStates.describe(uint8(c)) }
func (c CoverageState) MarshalText() ([]byte, error) { return coverageStates.marshal(uint8(c)) }
func (c *CoverageState) UnmarshalText(b []byte) error {
	*c = CoverageState(coverageStates.parse(b))
	return nil
}
func (CoverageState) vocabulary() *vocab { return &coverageStates }

// MemberHypothesisResult is how one capture weighed a hypothesis stated of it.
type MemberHypothesisResult uint8

const (
	MemberHypothesisUnknown MemberHypothesisResult = iota
	MemberHypothesisSupported
	MemberHypothesisRefuted
	MemberHypothesisNotExamined
)

var memberHypothesisResults = vocab{kind: "member_hypothesis_result", terms: []term{
	{"unknown", "The result is not stated in a form this reader knows."},
	{"supported", "Supported by the evidence read from this capture."},
	{"refuted", "Inconsistent with the evidence read from this capture."},
	{"not_examined", "Not examined in this capture."},
}}

func (r MemberHypothesisResult) String() string   { return memberHypothesisResults.word(uint8(r)) }
func (r MemberHypothesisResult) Describe() string { return memberHypothesisResults.describe(uint8(r)) }
func (r MemberHypothesisResult) MarshalText() ([]byte, error) {
	return memberHypothesisResults.marshal(uint8(r))
}
func (r *MemberHypothesisResult) UnmarshalText(b []byte) error {
	*r = MemberHypothesisResult(memberHypothesisResults.parse(b))
	return nil
}
func (MemberHypothesisResult) vocabulary() *vocab { return &memberHypothesisResults }

// FixKind is how concrete a proposed fix is.
type FixKind uint8

const (
	FixKindUnknown FixKind = iota
	FixDiff
	FixDirectional
)

var fixKinds = vocab{kind: "fix_kind", terms: []term{
	{"unknown", "The kind is not stated in a form this reader knows."},
	{"diff", "A change written out as a patch."},
	{"directional", "A change described in words."},
}}

func (k FixKind) String() string                { return fixKinds.word(uint8(k)) }
func (k FixKind) Describe() string              { return fixKinds.describe(uint8(k)) }
func (k FixKind) MarshalText() ([]byte, error)  { return fixKinds.marshal(uint8(k)) }
func (k *FixKind) UnmarshalText(b []byte) error { *k = FixKind(fixKinds.parse(b)); return nil }
func (FixKind) vocabulary() *vocab              { return &fixKinds }

// AnswerKind is the form an ask's answer takes; a reader reads the answer's
// value under its kind's grammar.
type AnswerKind uint8

const (
	AnswerKindUnknown AnswerKind = iota
	AnswerKindCount
	AnswerKindTime
	AnswerKindIdentifier
	AnswerKindValue
)

var answerKinds = vocab{kind: "answer_kind", terms: []term{
	{"unknown", "The form is not stated in a form this reader knows."},
	{"count", "A whole number of things, written as an integer."},
	{"time", "A time, written HH:MM:SS with any fraction, and Z or UTC where it is UTC."},
	{"identifier", "A name, id, code or other text, written as the files print it."},
	{"value", "A measurement: a number and its unit."},
}}

func (k AnswerKind) String() string                { return answerKinds.word(uint8(k)) }
func (k AnswerKind) Describe() string              { return answerKinds.describe(uint8(k)) }
func (k AnswerKind) MarshalText() ([]byte, error)  { return answerKinds.marshal(uint8(k)) }
func (k *AnswerKind) UnmarshalText(b []byte) error { *k = AnswerKind(answerKinds.parse(b)); return nil }
func (AnswerKind) vocabulary() *vocab              { return &answerKinds }

// The value grammars of the answer kinds that state one (AnswerKind.ValueFits).
var (
	countValue = regexp.MustCompile(`^[0-9]+$`)
	timeValue  = regexp.MustCompile(`^[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z| UTC)?$`)
	// A measurement: a decimal or 0x-prefixed hex number, then at most one unit.
	measureValue = regexp.MustCompile(`^[-+]?([0-9]+(\.[0-9]+)?|0[xX][0-9a-fA-F]+)( ?[^\s0-9][^\s]*)?$`)
)

// ValueFits says a stated answer's value is written in k's grammar: a count
// as its whole number alone, a time as HH:MM:SS with any fraction and Z or
// " UTC", a value as one number and at most one unit; an identifier, or an
// ask of no stated kind, as any non-blank text.
func (k AnswerKind) ValueFits(v string) bool {
	switch k {
	case AnswerKindCount:
		return countValue.MatchString(v)
	case AnswerKindTime:
		return timeValue.MatchString(v)
	case AnswerKindValue:
		return measureValue.MatchString(v)
	case AnswerKindIdentifier, AnswerKindUnknown:
		return strings.TrimSpace(v) != ""
	default:
		return false
	}
}

// AnswerState is what a report says of one ask.
type AnswerState uint8

const (
	AnswerStateUnknown AnswerState = iota
	AnswerStated
	AnswerNotDetermined
	AnswerNotApplicable
)

var answerStates = vocab{kind: "answer_state", terms: []term{
	{"unknown", "What the report says of the ask is not stated in a form this reader knows. It is not an answer."},
	{"stated", "The report states the answer as its value. " + StatedAnswerRule},
	{"not_determined", "The report looked and the files did not tell it the answer."},
	{"not_applicable", "The ask does not apply to these files."},
}}

func (s AnswerState) String() string               { return answerStates.word(uint8(s)) }
func (s AnswerState) Describe() string             { return answerStates.describe(uint8(s)) }
func (s AnswerState) MarshalText() ([]byte, error) { return answerStates.marshal(uint8(s)) }
func (s *AnswerState) UnmarshalText(b []byte) error {
	*s = AnswerState(answerStates.parse(b))
	return nil
}
func (AnswerState) vocabulary() *vocab { return &answerStates }

// IsStated reports an answer that states a value; unknown never does.
func (s AnswerState) IsStated() bool { return s == AnswerStated }

// StatedAnswerRule is the ONE rule for when an answer is stated: the stated
// term and the answer value's description carry it, and every surface that
// asks a producer for answers renders this sentence.
const StatedAnswerRule = "A value is stated only where the files print it, or where it is computed from values the files print; any other answer is not determined."

// AnswerBasis is how a stated answer's value is known.
type AnswerBasis uint8

const (
	AnswerBasisUnknown AnswerBasis = iota
	AnswerBasisPrinted
	AnswerBasisComputed
	AnswerBasisUnverified
)

var answerBases = vocab{kind: "answer_basis", terms: []term{
	{"unknown", "How the value is known is not stated in a form this reader knows. It is not printed."},
	{"printed", "A passage the answer's evidence addresses prints the value."},
	{"computed", "The value was computed from values the files print, and the answer's evidence names that computation."},
	{"unverified", "Neither: no passage the answer's evidence addresses prints the value, and no computation it names gives it."},
}}

func (b AnswerBasis) String() string               { return answerBases.word(uint8(b)) }
func (b AnswerBasis) Describe() string             { return answerBases.describe(uint8(b)) }
func (b AnswerBasis) MarshalText() ([]byte, error) { return answerBases.marshal(uint8(b)) }
func (b *AnswerBasis) UnmarshalText(bs []byte) error {
	*b = AnswerBasis(answerBases.parse(bs))
	return nil
}
func (AnswerBasis) vocabulary() *vocab { return &answerBases }

// ChainRole is what one step of a causal chain is to the failure.
type ChainRole uint8

const (
	ChainRoleUnknown ChainRole = iota
	ChainSymptom
	ChainProximate
	ChainRoot
)

var chainRoles = vocab{kind: "chain_role", terms: []term{
	{"unknown", "The role is not stated in a form this reader knows. It is not the root."},
	{"symptom", "What was observed to fail."},
	{"proximate", "A step between the symptom and the root: caused by the step of the next order, causing the step of the order before it."},
	{"root", "The cause the chain starts from: the cause the conclusion states."},
}}

func (r ChainRole) String() string                { return chainRoles.word(uint8(r)) }
func (r ChainRole) Describe() string              { return chainRoles.describe(uint8(r)) }
func (r ChainRole) MarshalText() ([]byte, error)  { return chainRoles.marshal(uint8(r)) }
func (r *ChainRole) UnmarshalText(b []byte) error { *r = ChainRole(chainRoles.parse(b)); return nil }
func (ChainRole) vocabulary() *vocab              { return &chainRoles }

// IsRoot reports the root step; unknown never is.
func (r ChainRole) IsRoot() bool { return r == ChainRoot }

// ChangeKind is what kind of change a proposed fix makes.
type ChangeKind uint8

const (
	ChangeKindUnknown ChangeKind = iota
	ChangeCode
	ChangeConfigValue
	ChangeResource
	ChangeDependency
	ChangeOther
)

var changeKinds = vocab{kind: "change_kind", terms: []term{
	{"unknown", "The kind of change is not stated in a form this reader knows."},
	{"code_change", "A change to source code."},
	{"config_value", "A change to a configuration value."},
	{"resource", "A change to a resource's size, limit or allocation."},
	{"dependency", "A change to a dependency: its version, or which one is used."},
	{"other", "A change no kind on this list fits."},
}}

func (k ChangeKind) String() string                { return changeKinds.word(uint8(k)) }
func (k ChangeKind) Describe() string              { return changeKinds.describe(uint8(k)) }
func (k ChangeKind) MarshalText() ([]byte, error)  { return changeKinds.marshal(uint8(k)) }
func (k *ChangeKind) UnmarshalText(b []byte) error { *k = ChangeKind(changeKinds.parse(b)); return nil }
func (ChangeKind) vocabulary() *vocab              { return &changeKinds }

// UpstreamKind is what an upstream change's identifier is.
type UpstreamKind uint8

const (
	UpstreamKindUnknown UpstreamKind = iota
	UpstreamURL
	UpstreamCommit
	UpstreamChangeNumber
)

var upstreamKinds = vocab{kind: "upstream_kind", terms: []term{
	{"unknown", "The kind of identifier is not stated in a form this reader knows. It never matches a change."},
	{"url", "The change's web address, http or https, with no credentials in it."},
	{"commit", "A commit's hash, in hexadecimal digits, 7 to 64 of them."},
	{"change_number", "The number a code review system gives the change, in digits."},
}}

func (k UpstreamKind) String() string               { return upstreamKinds.word(uint8(k)) }
func (k UpstreamKind) Describe() string             { return upstreamKinds.describe(uint8(k)) }
func (k UpstreamKind) MarshalText() ([]byte, error) { return upstreamKinds.marshal(uint8(k)) }
func (k *UpstreamKind) UnmarshalText(b []byte) error {
	*k = UpstreamKind(upstreamKinds.parse(b))
	return nil
}
func (UpstreamKind) vocabulary() *vocab { return &upstreamKinds }

// MaxUpstreamRefBytes bounds an upstream change's ref.
const MaxUpstreamRefBytes = 2048

var (
	commitRef       = regexp.MustCompile(`^[0-9a-fA-F]{7,64}$`)
	changeNumberRef = regexp.MustCompile(`^[0-9]{1,12}$`)
)

// RefFits says ref is written in k's grammar: a commit's 7 to 64 hexadecimal
// digits, a change number's digits, an absolute http or https address with no
// credentials in it. Unknown fits nothing.
func (k UpstreamKind) RefFits(ref string) bool {
	switch k {
	case UpstreamCommit:
		return commitRef.MatchString(ref)
	case UpstreamChangeNumber:
		return changeNumberRef.MatchString(ref)
	case UpstreamURL:
		u, err := url.Parse(ref)
		return err == nil && len(ref) <= MaxUpstreamRefBytes && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil
	default:
		return false
	}
}

// FixVerdict is what checking a proposed fix against its source found.
type FixVerdict uint8

const (
	FixVerdictUnknown FixVerdict = iota
	FixVerified
	FixWithheld
	FixUnverifiable
)

var fixVerdicts = vocab{kind: "fix_verdict", terms: []term{
	{"unknown", "The check is not stated in a form this reader knows. It is not verified."},
	{"verified", "The change applies to the source it names."},
	{"withheld", "The change was checked and is not shown."},
	{"unverifiable", "The source the change names could not be checked."},
}}

func (v FixVerdict) String() string                { return fixVerdicts.word(uint8(v)) }
func (v FixVerdict) Describe() string              { return fixVerdicts.describe(uint8(v)) }
func (v FixVerdict) MarshalText() ([]byte, error)  { return fixVerdicts.marshal(uint8(v)) }
func (v *FixVerdict) UnmarshalText(b []byte) error { *v = FixVerdict(fixVerdicts.parse(b)); return nil }
func (FixVerdict) vocabulary() *vocab              { return &fixVerdicts }
