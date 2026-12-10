package rcacontract

// CandidateStatus is what the tests left of a candidate. It is derived from the tests' outcomes
// and never stored, so it has no vocabulary method and no schema definition. Its zero value is
// unknown: a candidate the document does not list has no status.
type CandidateStatus uint8

const (
	CandidateStatusUnknown CandidateStatus = iota
	CandidateStatusUntested
	CandidateStatusConsistent
	CandidateStatusFalsified
)

var candidateStatuses = vocab{kind: "candidate_status", terms: []term{
	{"unknown", "The document lists no such candidate."},
	{"untested", "No test outcome is consistent with the candidate or falsifies it."},
	{"consistent", "At least one test outcome is consistent with the candidate and none falsifies it."},
	{"falsified", "At least one test outcome falsifies the candidate."},
}}

func (s CandidateStatus) String() string   { return candidateStatuses.word(uint8(s)) }
func (s CandidateStatus) Describe() string { return candidateStatuses.describe(uint8(s)) }

// CandidateStatusRoster is every status a listed candidate can be derived to other than unknown,
// in declaration order. Roster's counterpart: CandidateStatus has no vocabulary method.
func CandidateStatusRoster() []CandidateStatus {
	return rosterOf[CandidateStatus](&candidateStatuses)
}

// Falsification is the outcome that falsified a candidate: its test's id, the reason it states
// and the evidence it cites.
type Falsification struct {
	Test     string   `json:"test,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Evidence []string `json:"-"`
}

// CandidateStatuses is every listed candidate's status by id: falsified if any outcome falsifies
// it, else consistent if any outcome is consistent, else untested; an outcome whose verdict this
// reader does not recognise decides nothing (section 5.2). An id the document does not list reads
// unknown.
func (d Document07) CandidateStatuses() map[string]CandidateStatus {
	statuses, _ := d.DerivedStatuses()
	return statuses
}

// FalsifiedBy is, for every listed candidate an outcome falsifies, the first such outcome, tests in
// order and then outcomes in order.
func (d Document07) FalsifiedBy() map[string]Falsification {
	_, by := d.DerivedStatuses()
	return by
}

// DerivedStatuses is CandidateStatuses and FalsifiedBy, read in one pass, so a candidate has a
// falsification exactly where its status is falsified.
func (d Document07) DerivedStatuses() (map[string]CandidateStatus, map[string]Falsification) {
	out := make(map[string]CandidateStatus, len(d.Candidates))
	by := map[string]Falsification{}
	for _, c := range d.Candidates {
		out[c.ID] = CandidateStatusUntested
	}
	for _, t := range d.Tests {
		for _, o := range t.Outcomes {
			if _, listed := out[o.Candidate]; !listed {
				continue
			}
			switch o.Verdict {
			case VerdictFalsified:
				out[o.Candidate] = CandidateStatusFalsified
				if _, held := by[o.Candidate]; !held {
					by[o.Candidate] = Falsification{Test: t.ID, Reason: o.Reason, Evidence: o.Evidence}
				}
			case VerdictConsistent:
				if out[o.Candidate] == CandidateStatusUntested {
					out[o.Candidate] = CandidateStatusConsistent
				}
			case VerdictInconclusive, VerdictUnknown:
			default:
				if out[o.Candidate] != CandidateStatusFalsified {
					out[o.Candidate] = CandidateStatusUnknown
				}
			}
		}
	}
	return out, by
}
