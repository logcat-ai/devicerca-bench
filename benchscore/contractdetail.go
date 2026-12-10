// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type ContractDetail struct {
	Level             string         `json:"level"`
	Basis             Basis          `json:"basis,omitempty"`
	Confidence        Confidence     `json:"confidence,omitempty"`
	Candidates        int            `json:"candidates"`
	WrongCandidates   int            `json:"wrong_candidates"`
	RightRank         int            `json:"right_rank,omitempty"`
	NotCarried        bool           `json:"not_carried,omitempty"`
	Citations         CitationTally  `json:"citations"`
	Chain             ChainDepth     `json:"chain,omitzero"`
	FixTarget         FixTargetMatch `json:"fix_target,omitempty"`
	FixTargetsOffered int            `json:"fix_targets_offered,omitempty"`
	FixNamed          FixNamed       `json:"fix_named,omitempty"`
}

const CitationCheckVersion = "classes/v1"

const (
	CitationNearLines = 3
	MaxCitationOffBy  = 10
)

type CitationClass string

const (
	CitationUnknown CitationClass = ""

	CitationOnLines CitationClass = "on_lines"

	CitationNear CitationClass = "near"

	CitationElsewhere CitationClass = "elsewhere_in_file"

	CitationReshaped CitationClass = "reshaped"

	CitationValueMismatch CitationClass = "value_mismatch"

	CitationParaphrase CitationClass = "paraphrase"

	CitationAbsent CitationClass = "absent"

	CitationUnquoted CitationClass = "unquoted"

	CitationUnlined CitationClass = "unlined"

	CitationNotLineSpan CitationClass = "not_line_span"

	CitationNotChecked CitationClass = "not_checked"

	CitationDecoded CitationClass = "decoded"
)

func AllCitationClasses() []CitationClass {
	return []CitationClass{CitationUnknown, CitationOnLines, CitationNear, CitationElsewhere, CitationReshaped,
		CitationValueMismatch, CitationParaphrase, CitationAbsent, CitationUnquoted, CitationUnlined, CitationNotLineSpan, CitationNotChecked,
		CitationDecoded}
}

func (c CitationClass) String() string {
	if c == CitationUnknown {
		return "unknown"
	}
	return string(c)
}

func (c CitationClass) Describe() string {
	switch c {
	case CitationOnLines:
		return "the quote is on the lines cited"
	case CitationNear:
		return fmt.Sprintf("the quote is within %d lines of the lines cited", CitationNearLines)
	case CitationElsewhere:
		return "the quote is in the file cited, away from the lines cited"
	case CitationReshaped:
		return "the quote is in the file cited only once reshaped: cut, rejoined or under another log prefix"
	case CitationValueMismatch:
		return "the quote is in the file cited with one value differing"
	case CitationParaphrase:
		return "the quote's words are around the lines cited, not as a quote"
	case CitationAbsent:
		return "the quote is in no line of the file cited, whole, reshaped or paraphrased"
	case CitationUnquoted:
		return "the citation names lines and quotes nothing"
	case CitationUnlined:
		return "the citation quotes the file and names no lines"
	case CitationNotLineSpan:
		return "the citation names a record, not lines"
	case CitationNotChecked:
		return "the citation could not be looked for"
	case CitationDecoded:
		return "the quote is in the decoded output the run read, not in the capture's text; not checked against the capture"
	case CitationUnknown:
		return "not determined"
	default:
		return "not determined"
	}
}

type CitationCheck struct {
	Class CitationClass
	Why   string
	OffBy int
}

type CitationTally struct {
	Check        string         `json:"check,omitempty"`
	NearLines    int            `json:"near_lines,omitempty"`
	OnLines      int            `json:"on_lines,omitempty"`
	Near         int            `json:"near,omitempty"`
	Elsewhere    int            `json:"elsewhere_in_file,omitempty"`
	Reshaped     int            `json:"reshaped,omitempty"`
	Mismatch     int            `json:"value_mismatch,omitempty"`
	Paraphrase   int            `json:"paraphrase,omitempty"`
	Absent       int            `json:"absent,omitempty"`
	Unquoted     int            `json:"unquoted,omitempty"`
	Unlined      int            `json:"unlined,omitempty"`
	NotLineSpan  int            `json:"not_line_span,omitempty"`
	NotChecked   int            `json:"not_checked"`
	NotCheckedBy map[string]int `json:"not_checked_by,omitempty"`
	Decoded      int            `json:"decoded,omitempty"`
	OffBy        map[int]int    `json:"off_by,omitempty"`
	Resolved     int            `json:"resolved,omitempty"`
	Unresolved   int            `json:"unresolved,omitempty"`
}

func NewCitationTally() CitationTally {
	return CitationTally{Check: CitationCheckVersion, NearLines: CitationNearLines}
}

func (t *CitationTally) Count(c CitationCheck) error {
	if (c.Why != "") != (c.Class == CitationNotChecked) {
		return fmt.Errorf("a citation classed %s gives a reason %q", c.Class, c.Why)
	}
	if c.OffBy < 0 || c.OffBy > MaxCitationOffBy || c.OffBy > 0 && c.Class != CitationNear && c.Class != CitationElsewhere ||
		c.Class == CitationNear && (c.OffBy < 1 || c.OffBy > t.NearLines) {
		return fmt.Errorf("a citation classed %s is %d lines off", c.Class, c.OffBy)
	}
	switch c.Class {
	case CitationOnLines:
		t.OnLines++
	case CitationNear:
		t.Near++
	case CitationElsewhere:
		t.Elsewhere++
	case CitationReshaped:
		t.Reshaped++
	case CitationValueMismatch:
		t.Mismatch++
	case CitationParaphrase:
		t.Paraphrase++
	case CitationAbsent:
		t.Absent++
	case CitationUnquoted:
		t.Unquoted++
	case CitationUnlined:
		t.Unlined++
	case CitationNotLineSpan:
		t.NotLineSpan++
	case CitationNotChecked:
		t.NotChecked++
		bump(&t.NotCheckedBy, c.Why, 1)
	case CitationDecoded:
		t.Decoded++
	case CitationUnknown:
		return errors.New("a citation's check classed it as nothing")
	default:
		return fmt.Errorf("a citation classed %q, which no roster names", string(c.Class))
	}
	if c.OffBy > 0 {
		bump(&t.OffBy, c.OffBy, 1)
	}
	return nil
}

func bump[K comparable](m *map[K]int, k K, n int) {
	if *m == nil {
		*m = map[K]int{}
	}
	(*m)[k] += n
}

func (t *CitationTally) Add(o CitationTally) {
	t.Check, t.NearLines = cmp.Or(t.Check, o.Check), max(t.NearLines, o.NearLines)
	t.OnLines, t.Near, t.Elsewhere, t.Absent = t.OnLines+o.OnLines, t.Near+o.Near, t.Elsewhere+o.Elsewhere, t.Absent+o.Absent
	t.Reshaped, t.Mismatch, t.Paraphrase = t.Reshaped+o.Reshaped, t.Mismatch+o.Mismatch, t.Paraphrase+o.Paraphrase
	t.Unquoted, t.Unlined, t.NotLineSpan = t.Unquoted+o.Unquoted, t.Unlined+o.Unlined, t.NotLineSpan+o.NotLineSpan
	t.NotChecked, t.Resolved, t.Unresolved = t.NotChecked+o.NotChecked, t.Resolved+o.Resolved, t.Unresolved+o.Unresolved
	t.Decoded += o.Decoded
	for why, n := range o.NotCheckedBy {
		bump(&t.NotCheckedBy, why, n)
	}
	for d, n := range o.OffBy {
		bump(&t.OffBy, d, n)
	}
}

func (t CitationTally) StrictPrecision() (onLines, classed int) {
	return t.OnLines, t.OnLines + t.Near + t.Elsewhere + t.Reshaped + t.Mismatch + t.Paraphrase + t.Absent + t.Unquoted + t.Unlined
}

func (t CitationTally) Line() string {
	on, of := t.StrictPrecision()
	return fmt.Sprintf("citations_on_lines=%d citations_near=%d citations_near_k=%d citations_elsewhere=%d citations_reshaped=%d "+
		"citations_value_mismatch=%d citations_paraphrase=%d citations_absent=%d "+
		"citations_unquoted=%d citations_unlined=%d citations_not_line_span=%d citations_strict_precision=%d/%d "+
		"citations_not_checked=%d citations_not_checked_by=%s citations_decoded=%d",
		t.OnLines, t.Near, t.NearLines, t.Elsewhere, t.Reshaped, t.Mismatch, t.Paraphrase, t.Absent, t.Unquoted, t.Unlined, t.NotLineSpan,
		on, of, t.NotChecked, t.FloorsLine(), t.Decoded)
}

func (t CitationTally) check() error {
	counts := []int{t.OnLines, t.Near, t.Elsewhere, t.Reshaped, t.Mismatch, t.Paraphrase, t.Absent, t.Unquoted, t.Unlined, t.NotLineSpan,
		t.NotChecked, t.Resolved, t.Unresolved, t.Decoded}
	near, off := 0, 0
	for d, n := range t.OffBy {
		if d < 1 || d > MaxCitationOffBy || n < 1 {
			return fmt.Errorf("its contract detail counts %d citations %d lines off", n, d)
		}
		off += n
		if d <= t.NearLines {
			near += n
		}
	}
	legacy := t.Resolved+t.Unresolved > 0
	switch {
	case slices.ContainsFunc(counts, func(n int) bool { return n < 0 }):
		return errors.New("its contract detail counts a citation below zero")
	case slices.ContainsFunc(slices.Collect(maps.Values(t.NotCheckedBy)), func(n int) bool { return n < 1 }) ||
		sum(t.NotCheckedBy) > t.NotChecked || len(t.NotCheckedBy) > 32:
		return errors.New("its contract detail gives reasons for more citations than it did not check")
	case legacy && t.Check != "":
		return errors.New("its contract detail counts citations both before and by class")
	case t.Check != "" && (t.Check != CitationCheckVersion || t.NearLines < 0 || t.NearLines > MaxCitationOffBy):
		return fmt.Errorf("its contract detail counts citations by check %q at k=%d, which this grader does not read", t.Check, t.NearLines)
	case near != t.Near || off > t.Near+t.Elsewhere:
		return errors.New("its contract detail counts citations off their lines that its near and elsewhere counts do not hold")
	}
	return nil
}

func (t CitationTally) FloorsLine() string {
	if len(t.NotCheckedBy) == 0 {
		return "-"
	}
	var out []string
	for _, why := range slices.Sorted(maps.Keys(t.NotCheckedBy)) {
		out = append(out, fmt.Sprintf("%s:>=%d", why, t.NotCheckedBy[why]))
	}
	return strings.Join(out, ",")
}

func (d *ContractDetail) check() error {
	switch {
	case d == nil:
		return nil
	case blank(d.Level) || len(d.Level) > 32:
		return errors.New("its contract detail names no conformance level")
	case !slices.Contains(AllBases(), d.Basis) || !ValidConfidence(d.Confidence):
		return errors.New("its contract detail declares a basis or confidence outside the contract")
	case d.Candidates < 0 || d.WrongCandidates < 0 || d.WrongCandidates > d.Candidates:
		return fmt.Errorf("its contract detail offers %d candidates, %d wrong", d.Candidates, d.WrongCandidates)
	case d.RightRank < 0 || d.RightRank > MaxStructuredCandidates || (d.RightRank > 0) == (d.WrongCandidates == d.Candidates):
		return fmt.Errorf("its contract detail ranks a right candidate at %d among %d, %d wrong", d.RightRank, d.Candidates, d.WrongCandidates)
	case d.NotCarried && (d.Candidates > 0 || d.Basis != BasisUnstated):
		return errors.New("its contract detail carries no structured block, yet reads candidates or a basis from one")
	case d.Citations.check() != nil:
		return d.Citations.check()
	case !slices.Contains(AllFixTargetMatches(), d.FixTarget) || !slices.Contains(AllFixNamed(), d.FixNamed):
		return errors.New("its contract detail reads a fix by an outcome no roster names")
	case d.NotCarried && (d.Chain != ChainDepth{} || d.FixTarget != FixTargetUnknown || d.FixNamed != FixNamedUnknown):
		return errors.New("its contract detail carries no structured block, yet reads a chain or a fix from one")
	case d.FixTargetsOffered < 0 || d.FixTargetsOffered > MaxStructuredFixes:
		return fmt.Errorf("its contract detail offers %d fix targets", d.FixTargetsOffered)
	}
	return d.Chain.check()
}

func WithContractDetail(sc ItemScore, k Key, r Reading, text []byte, level string, checks FactChecks, citations CitationTally) (ItemScore, error) {
	if sc.Outcome != OutcomeGraded {
		return sc, nil
	}
	v, err := scoredVersion(sc.Ruler.Rules)
	if err != nil {
		return sc, err
	}
	d := &ContractDetail{Level: level, Confidence: r.Answer.Confidence, Citations: citations}
	sc.Contract = d
	s := r.Answer.Structured
	if s == nil {
		d.NotCarried = true
		return sc, nil
	}
	d.Basis = s.Basis
	pids := pidsUnder(v, text)
	switch {
	case s.BesideNotCarried:

	case !k.Kind.GradesMechanism():
		d.Chain, d.FixTarget, d.FixNamed = ChainDepth{Outcome: ChainNotApplicable}, FixTargetNotApplicable, fixNamed(k, s)
	default:
		if d.Chain, err = chainDepth(v, k, s, pids, checks); err != nil {
			return sc, err
		}
		if d.FixTarget, err = fixTargetMatch(v, k, s, pids, checks); err != nil {
			return sc, err
		}
		d.FixTargetsOffered, d.FixNamed = fixTargetsOffered(s), fixNamed(k, s)
	}
	if !k.Kind.GradesMechanism() {
		return sc, nil
	}
	ranked := slices.DeleteFunc(slices.Clone(s.Candidates), func(c Candidate) bool { return c.Rank == 0 || !c.Standing.Stands() })
	slices.SortStableFunc(ranked, func(x, y Candidate) int { return x.Rank - y.Rank })
	h := headlineRulingOf(v, k, pids, checks)
	locate := h.locate()

	sh := k.Shape()
	rc, _ := r.readUnder(v, k, h.p)
	clears := v >= deviceClearedFrom && clearsDevice(v, sh, rc)
	for _, c := range ranked {
		d.Candidates++
		m := c.Mechanism
		if m == "" {
			m = MechUndetermined
		}
		stated := besideCause(v, c.Place, c.ReportPlace)
		ans := Answer{Verdict: "candidate " + c.ID, Mechanism: m, Locus: locate(stated),
			config: configOf(c.Place, c.ReportPlace), path: pathOf(c.Place, c.ReportPlace), verdicts: r.configVerdicts, kindsCarried: r.kindsCarried,
			cleared: clears && sh.outsideCauseUnder(v, m, stated.labelledPlace())}
		if h.committed(ans).right() {
			if d.RightRank == 0 {
				d.RightRank = c.Rank
			}
			continue
		}
		d.WrongCandidates++
	}
	return sc, nil
}
