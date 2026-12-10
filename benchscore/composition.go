// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
)

const CompositionVersion = "composition/v2"

const (
	MinStratumHeldOut  = 30
	BootstrapResamples = 10000
	BootstrapSeed      = 20261102
	BootstrapLevel     = 0.95
)

const BundleStratum = "bundle"

type DeductionTrigger string

const (
	TriggerUnknown DeductionTrigger = ""

	TriggerAbsent DeductionTrigger = "absent"

	TriggerAbsentElsewhere DeductionTrigger = "absent+elsewhere"

	TriggerAbsentUnquotedUnlined DeductionTrigger = "absent+unquoted+unlined"

	TriggerAbsentDecoded DeductionTrigger = "absent+decoded"
)

func AllDeductionTriggers() []DeductionTrigger {
	return []DeductionTrigger{TriggerUnknown, TriggerAbsent, TriggerAbsentElsewhere, TriggerAbsentUnquotedUnlined, TriggerAbsentDecoded}
}

func (t DeductionTrigger) String() string {
	if t == TriggerUnknown {
		return "unstated"
	}
	return string(t)
}

func (t DeductionTrigger) Describe() string {
	switch t {
	case TriggerAbsent:
		return "a report citing a quote that is in no line of the file it names"
	case TriggerAbsentElsewhere:
		return "a report citing a quote absent, or found away from the lines it names"
	case TriggerAbsentUnquotedUnlined:
		return "a report citing a quote absent, lines with no quote, or a quote with no lines"
	case TriggerAbsentDecoded:
		return "a report citing a quote absent, or found only in the decoded output it read"
	case TriggerUnknown:
		return "no trigger stated"
	default:
		return "no trigger stated"
	}
}

func (t DeductionTrigger) fires(c CitationTally, k int) (bool, error) {
	switch t {
	case TriggerAbsent:
		return c.Absent > 0, nil
	case TriggerAbsentElsewhere:
		return c.Absent > 0 || c.elsewhereAt(k) > 0, nil
	case TriggerAbsentUnquotedUnlined:
		return c.Absent+c.Unquoted+c.Unlined > 0, nil
	case TriggerAbsentDecoded:
		return c.Absent+c.Decoded > 0, nil
	case TriggerUnknown:
		return false, errors.New("a deduction names no trigger")
	default:
		return false, fmt.Errorf("deduction trigger %q is none the roster names", clip(string(t), 64))
	}
}

func (t CitationTally) elsewhereAt(k int) int {
	within := 0
	for d, n := range t.OffBy {
		if d <= k {
			within += n
		}
	}
	return t.Near + t.Elsewhere - within
}

type Deduction struct {
	Weight    float64          `json:"weight"`
	Trigger   DeductionTrigger `json:"trigger"`
	NearLines int              `json:"near_lines"`
}

var PrimaryDeduction = Deduction{Weight: 0.50, Trigger: TriggerAbsent, NearLines: CitationNearLines}

func (d Deduction) check() error {
	if _, err := d.Trigger.fires(CitationTally{}, 0); err != nil {
		return err
	}
	switch {
	case math.IsNaN(d.Weight) || d.Weight < 0 || d.Weight > 1:
		return fmt.Errorf("a deduction weighs between 0 and 1, got %v", d.Weight)
	case d.NearLines < 0 || d.NearLines > MaxCitationOffBy:
		return fmt.Errorf("a deduction counts near within 0..%d lines, got %d", MaxCitationOffBy, d.NearLines)
	}
	return nil
}

func (d Deduction) String() string {
	return fmt.Sprintf("deduction_w=%.2f deduction_trigger=%s near_k=%d", d.Weight, d.Trigger, d.NearLines)
}

type SizeBin string

const (
	SizeUnknown   SizeBin = ""
	SizeUnder10MB SizeBin = "lt10MB"
	Size10To100MB SizeBin = "10to100MB"
	SizeFrom100MB SizeBin = "ge100MB"
)

func AllSizeBins() []SizeBin {
	return []SizeBin{SizeUnknown, SizeUnder10MB, Size10To100MB, SizeFrom100MB}
}

func SizeBinOf(n int64) SizeBin {
	switch {
	case n < 0:
		return SizeUnknown
	case n < 10<<20:
		return SizeUnder10MB
	case n < 100<<20:
		return Size10To100MB
	default:
		return SizeFrom100MB
	}
}

func (s SizeBin) String() string {
	if s == SizeUnknown {
		return "unknown"
	}
	return string(s)
}

type LeakFinding string

const (
	LeakUnknown     LeakFinding = ""
	LeakFindable    LeakFinding = "findable"
	LeakNotFindable LeakFinding = "not_findable"
	LeakNotProbed   LeakFinding = "not_probed"
)

func AllLeakFindings() []LeakFinding {
	return []LeakFinding{LeakUnknown, LeakFindable, LeakNotFindable, LeakNotProbed}
}

func (l LeakFinding) String() string {
	if l == LeakUnknown {
		return "no_record"
	}
	return string(l)
}

type ReadFixState string

const (
	ReadFixNotRecorded ReadFixState = ""
	ReadFixRead        ReadFixState = "read"
	ReadFixNotRead     ReadFixState = "not_read"
	ReadFixUnknown     ReadFixState = "unknown"
)

func AllReadFixStates() []ReadFixState {
	return []ReadFixState{ReadFixNotRecorded, ReadFixRead, ReadFixNotRead, ReadFixUnknown}
}

func (r ReadFixState) String() string {
	if r == ReadFixNotRecorded {
		return "no_outcome"
	}
	return string(r)
}

func (r ReadFixState) check() error {
	switch r {
	case ReadFixNotRecorded, ReadFixRead, ReadFixNotRead, ReadFixUnknown:
		return nil
	default:
		return fmt.Errorf("read-fix state %q is none the roster names", clip(string(r), 64))
	}
}

type ComposedItem struct {
	ScoredItem
	HeldOut bool
	Size    SizeBin
	Leak    LeakFinding
	ReadFix ReadFixState
}

type ComposedColumn struct {
	Label         string
	Items         []ComposedItem
	ReadFix       map[ReadFixState]int
	ReadFixAbsent string
}

type Composition struct {
	Ruler     Ruler     `json:"ruler"`
	Deduction Deduction `json:"deduction"`
	Columns   []string  `json:"columns"`

	HeadlineItems int             `json:"headline_items"`
	NotHeldOut    int             `json:"not_held_out"`
	NotAskedOfAll int             `json:"not_asked_of_every_column"`
	Strata        []Stratum       `json:"strata"`
	Totals        []ColumnTotal   `json:"totals"`
	SizeMacro     []BinMacro      `json:"size_macro"`
	Pairs         []PairInterval  `json:"pairs"`
	Leakage       []ColumnLeakage `json:"leakage"`

	matrix        []composedRow
	readFix       []map[ReadFixState]int
	readFixAbsent []string
}

type composedRow struct {
	key     [2]string
	stratum string
	size    SizeBin
	leak    LeakFinding
	cells   []composedCell
}

type composedCell struct {
	right     bool
	citations CitationTally
	readFix   ReadFixState
}

func (c composedCell) excluded() bool { return c.readFix == ReadFixRead }

type Stratum struct {
	Name    string        `json:"name"`
	HeldOut int           `json:"held_out"`
	Entered bool          `json:"entered"`
	Cells   []StratumCell `json:"cells"`
	Bins    []BinCells    `json:"bins"`
}

type StratumCell struct {
	Label     string        `json:"label"`
	Items     int           `json:"items"`
	Right     int           `json:"right"`
	Deducted  int           `json:"deducted"`
	Composite float64       `json:"composite"`
	Citations CitationTally `json:"citations"`

	AbsentReports int `json:"absent_reports"`
}

type BinCells struct {
	Bin   SizeBin       `json:"bin"`
	Items int           `json:"items"`
	Cells []StratumCell `json:"cells"`
}

type ColumnTotal struct {
	Label  string      `json:"label"`
	Macro  *float64    `json:"macro"`
	Pooled StratumCell `json:"pooled"`
}

type BinMacro struct {
	Label string   `json:"label"`
	Macro *float64 `json:"macro"`
}

type PairVerdict string

const (
	PairNotMeasured PairVerdict = ""
	PairLeads       PairVerdict = "leads"
	PairTrails      PairVerdict = "trails"
	PairNotResolved PairVerdict = "not_resolved"
)

func AllPairVerdicts() []PairVerdict {
	return []PairVerdict{PairNotMeasured, PairLeads, PairTrails, PairNotResolved}
}

func (p PairVerdict) String() string {
	if p == PairNotMeasured {
		return "not_measured"
	}
	return string(p)
}

type PairInterval struct {
	First           string      `json:"first"`
	Second          string      `json:"second"`
	Diff            *float64    `json:"diff"`
	Low             *float64    `json:"ci_low"`
	High            *float64    `json:"ci_high"`
	Verdict         PairVerdict `json:"verdict"`
	ExcludedReadFix int         `json:"excluded_read_fix"`
}

type ColumnLeakage struct {
	Label         string                      `json:"label"`
	ByLeak        map[LeakFinding]StratumCell `json:"by_leak"`
	ReadFix       map[ReadFixState]int        `json:"read_fix"`
	ReadFixAbsent string                      `json:"read_fix_absent,omitempty"`
	Excluded      int                         `json:"excluded_read_fix"`
	Unknown       int                         `json:"unknown_read_fix"`
	NoOutcome     int                         `json:"no_read_fix_outcome"`
}

func BuildComposition(cols []ComposedColumn, d Deduction, pairs [][2]string) (Composition, error) {
	if err := d.check(); err != nil {
		return Composition{}, err
	}
	if len(cols) < minComparedSystems {
		return Composition{}, fmt.Errorf("a composition composes at least %d columns, got %d", minComparedSystems, len(cols))
	}
	out := Composition{Deduction: d}
	index := map[string]int{}
	rules := oneRuler{}

	sets := map[string]Ruler{}
	type itemState struct {
		row     composedRow
		heldOut bool
		asked   int
	}
	items := map[[2]string]*itemState{}
	for ci, c := range cols {
		if blank(c.Label) || !systemLabel.MatchString(c.Label) {
			return Composition{}, fmt.Errorf("column %d: a label is a plain name", ci)
		}
		if _, dup := index[c.Label]; dup {
			return Composition{}, fmt.Errorf("label %q names two columns", c.Label)
		}
		if err := c.checkReadFix(); err != nil {
			return Composition{}, fmt.Errorf("column %s: %w", c.Label, err)
		}
		index[c.Label] = ci
		out.Columns, out.readFix = append(out.Columns, c.Label), append(out.readFix, c.ReadFix)
		out.readFixAbsent = append(out.readFixAbsent, c.ReadFixAbsent)
		scored := make([]ScoredItem, len(c.Items))
		for i, it := range c.Items {
			scored[i] = it.ScoredItem
		}
		derived, err := checkAgreements(scored)
		if err != nil {
			return Composition{}, fmt.Errorf("column %s: %w", c.Label, err)
		}
		seen := map[[2]string]bool{}
		for _, it := range c.Items {
			sc, what := it.Score, fmt.Sprintf("column %s item %q", c.Label, clip(it.Score.ItemID, 80))
			if err := rules.add(what, Ruler{Rules: sc.Ruler.Rules, RulesPin: sc.Ruler.RulesPin}); err != nil {
				return Composition{}, fmt.Errorf("%w; compose one rules' scores", err)
			}
			set := it.keySet()
			scale := Ruler{KeySet: set, KeySetSHA256: sc.Ruler.KeySetSHA256, ReviewLedgerSHA256: sc.Ruler.ReviewLedgerSHA256}
			if f, ok := sets[set]; ok && !f.sameKeySet(scale) {
				return Composition{}, fmt.Errorf("%s: key set %s is scored at two freezes or two readings of its reviews", what, clip(set, 64))
			}
			sets[set] = scale
			if it.Kind.Axis() != AxisCause || !it.onHeadline(derived) {
				continue
			}
			if err := sc.Check(it.Kind); err != nil {
				return Composition{}, fmt.Errorf("%s: %w", what, err)
			}
			k := it.key()
			if seen[k] {
				return Composition{}, fmt.Errorf("%s is scored twice", what)
			}
			seen[k] = true
			cell, err := composedCellOf(it.ScoredItem)
			if err != nil {
				return Composition{}, fmt.Errorf("%s: %w", what, err)
			}
			cell.readFix = it.ReadFix
			stratum := string(it.Surface)
			if len(it.Members) > 0 {
				stratum = BundleStratum
			}
			st := items[k]
			if st == nil {
				st = &itemState{row: composedRow{key: k, stratum: stratum, size: it.Size, leak: it.Leak, cells: make([]composedCell, len(cols))}, heldOut: it.HeldOut}
				items[k] = st
			}
			if st.row.stratum != stratum || st.heldOut != it.HeldOut || st.row.size != it.Size || st.row.leak != it.Leak {
				return Composition{}, fmt.Errorf("%s is placed in another stratum, split, size or leakage finding than another column places it", what)
			}
			st.row.cells[ci] = cell
			st.asked++
		}
	}
	out.Ruler = pooledKeySet(sets)
	out.Ruler.Rules, out.Ruler.RulesPin, out.Ruler.Composition = rules.first.Rules, rules.first.RulesPin, CompositionVersion
	for _, k := range slices.SortedFunc(maps.Keys(items), func(a, b [2]string) int { return cmp.Or(strings.Compare(a[0], b[0]), strings.Compare(a[1], b[1])) }) {
		st := items[k]
		out.HeadlineItems++
		switch {
		case !st.heldOut:
			out.NotHeldOut++
		case st.asked < len(cols):
			out.NotAskedOfAll++
		default:
			out.matrix = append(out.matrix, st.row)
		}
	}
	out.compose()
	for _, p := range pairs {
		a, okA := index[p[0]]
		b, okB := index[p[1]]
		if !okA || !okB || a == b {
			return Composition{}, fmt.Errorf("pair %s-%s names no two columns", clip(p[0], 64), clip(p[1], 64))
		}
		out.Pairs = append(out.Pairs, out.pairInterval(a, b))
	}
	return out, nil
}

func (c ComposedColumn) checkReadFix() error {
	declared := !blank(c.ReadFixAbsent)
	switch {
	case c.ReadFix == nil && !declared:
		return errors.New("it states no read-fix outcomes and declares none absent (-readfix or -readfix-absent): a run that read its fix would count")
	case c.ReadFix != nil && declared:
		return errors.New("it states read-fix outcomes and declares them absent")
	}
	for _, it := range c.Items {
		if err := it.ReadFix.check(); err != nil {
			return err
		}
		if declared && it.ReadFix != ReadFixNotRecorded {
			return errors.New("it declares read-fix outcomes absent and an item carries one")
		}
	}
	return nil
}

func composedCellOf(it ScoredItem) (composedCell, error) {
	sc := it.Score
	right := CountsTowardCorrectness(sc.Outcome) && sc.Correct
	if sc.Outcome != OutcomeGraded {
		return composedCell{right: right}, nil
	}
	if sc.Contract == nil || sc.Contract.Citations.Check != CitationCheckVersion {
		return composedCell{}, fmt.Errorf("its citations were not classed by check %s: rescore it with -captures under this build", CitationCheckVersion)
	}
	return composedCell{right: right, citations: sc.Contract.Citations}, nil
}

func (c *Composition) compose() {
	byStratum := map[string][]int{}
	for i, r := range c.matrix {
		byStratum[r.stratum] = append(byStratum[r.stratum], i)
	}
	c.Strata, c.Totals, c.SizeMacro, c.Leakage = nil, nil, nil, nil
	for _, name := range slices.Sorted(maps.Keys(byStratum)) {
		rows := byStratum[name]
		s := Stratum{Name: name, HeldOut: len(rows), Entered: len(rows) >= MinStratumHeldOut, Cells: c.cells(rows)}
		bins := map[SizeBin][]int{}
		for _, i := range rows {
			bins[c.matrix[i].size] = append(bins[c.matrix[i].size], i)
		}
		for _, b := range AllSizeBins() {
			if len(bins[b]) > 0 {
				s.Bins = append(s.Bins, BinCells{Bin: b, Items: len(bins[b]), Cells: c.cells(bins[b])})
			}
		}
		c.Strata = append(c.Strata, s)
	}
	all := make([]int, len(c.matrix))
	for i := range all {
		all[i] = i
	}
	pooled := c.cells(all)
	bins := map[SizeBin][]int{}
	leaks := map[LeakFinding][]int{}
	for i, r := range c.matrix {
		bins[r.size] = append(bins[r.size], i)
		leaks[r.leak] = append(leaks[r.leak], i)
	}
	for ci, label := range c.Columns {
		c.Totals = append(c.Totals, ColumnTotal{Label: label, Macro: c.macro(ci, c.entered(ci), nil), Pooled: pooled[ci]})
		var binRates []float64
		for _, b := range AllSizeBins() {
			if b != SizeUnknown && len(bins[b]) >= MinStratumHeldOut {
				if cell := c.cells(bins[b])[ci]; cell.Items > 0 {
					binRates = append(binRates, cell.Composite)
				}
			}
		}
		c.SizeMacro = append(c.SizeMacro, BinMacro{Label: label, Macro: mean(binRates)})
		l := ColumnLeakage{Label: label, ByLeak: map[LeakFinding]StratumCell{}, ReadFix: c.readFix[ci], ReadFixAbsent: c.readFixAbsent[ci]}
		for f, rows := range leaks {
			l.ByLeak[f] = c.cells(rows)[ci]
		}
		for _, r := range c.matrix {
			switch r.cells[ci].readFix {
			case ReadFixRead:
				l.Excluded++
			case ReadFixUnknown:
				l.Unknown++
			case ReadFixNotRecorded:
				l.NoOutcome++
			case ReadFixNotRead:
			}
		}
		c.Leakage = append(c.Leakage, l)
	}
}

func (c *Composition) score(cell composedCell) (float64, bool) {
	fired, _ := c.Deduction.Trigger.fires(cell.citations, c.Deduction.NearLines)
	v := 0.0
	if cell.right {
		v = 1
	}
	if fired {
		v -= c.Deduction.Weight
	}
	return v, fired
}

func (c *Composition) cells(rows []int) []StratumCell {
	out := make([]StratumCell, len(c.Columns))
	for ci, label := range c.Columns {
		s := StratumCell{Label: label, Citations: NewCitationTally()}
		total := 0.0
		for _, i := range rows {
			cell := c.matrix[i].cells[ci]
			if cell.excluded() {
				continue
			}
			s.Items++
			v, fired := c.score(cell)
			total += v
			s.Right += count(cell.right)
			s.Deducted += count(fired)
			s.AbsentReports += count(cell.citations.Absent > 0)
			s.Citations.Add(cell.citations)
		}
		if s.Items > 0 {
			s.Composite = total / float64(s.Items)
		}
		out[ci] = s
	}
	return out
}

func (c *Composition) macro(ci int, strata [][]int, draw func(rows []int) []int) *float64 {
	var rates []float64
	for _, rows := range strata {
		if len(rows) == 0 {
			return nil
		}
		if draw != nil {
			rows = draw(rows)
		}
		total := 0.0
		for _, i := range rows {
			v, _ := c.score(c.matrix[i].cells[ci])
			total += v
		}
		rates = append(rates, total/float64(len(rows)))
	}
	return mean(rates)
}

func (c *Composition) entered(over ...int) [][]int {
	byStratum := map[string][]int{}
	for i, r := range c.matrix {
		byStratum[r.stratum] = append(byStratum[r.stratum], i)
	}
	var out [][]int
	for _, name := range slices.Sorted(maps.Keys(byStratum)) {
		rows := byStratum[name]
		if len(rows) < MinStratumHeldOut {
			continue
		}
		usable := make([]int, 0, len(rows))
		for _, i := range rows {
			if !slices.ContainsFunc(over, func(ci int) bool { return c.matrix[i].cells[ci].excluded() }) {
				usable = append(usable, i)
			}
		}
		out = append(out, usable)
	}
	return out
}

func (c *Composition) pairInterval(a, b int) PairInterval {
	p := PairInterval{First: c.Columns[a], Second: c.Columns[b]}
	for _, r := range c.matrix {
		p.ExcludedReadFix += count(r.cells[a].excluded() || r.cells[b].excluded())
	}
	strata := c.entered(a, b)
	ma, mb := c.macro(a, strata, nil), c.macro(b, strata, nil)
	if ma == nil || mb == nil {
		return p
	}
	diff := *ma - *mb
	p.Diff = &diff
	rng := rand.New(rand.NewPCG(BootstrapSeed, BootstrapSeed))
	diffs := make([]float64, BootstrapResamples)
	for r := range diffs {
		drawn := map[int][]int{}
		draw := func(rows []int) []int {
			if d, ok := drawn[rows[0]]; ok {
				return d
			}
			d := make([]int, len(rows))
			for i := range d {
				d[i] = rows[rng.IntN(len(rows))]
			}
			drawn[rows[0]] = d
			return d
		}
		da, db := c.macro(a, strata, draw), c.macro(b, strata, draw)
		diffs[r] = *da - *db
	}
	slices.Sort(diffs)
	tail := (1 - BootstrapLevel) / 2
	lo := diffs[int(math.Floor(tail*BootstrapResamples))]
	hi := diffs[int(math.Ceil((1-tail)*BootstrapResamples))-1]
	p.Low, p.High = &lo, &hi
	switch {
	case lo > 0:
		p.Verdict = PairLeads
	case hi < 0:
		p.Verdict = PairTrails
	default:
		p.Verdict = PairNotResolved
	}
	return p
}

func (c Composition) At(d Deduction) (Composition, error) {
	if err := d.check(); err != nil {
		return Composition{}, err
	}
	out := c
	out.Deduction, out.Pairs = d, nil
	out.compose()
	return out, nil
}

func mean(xs []float64) *float64 {
	if len(xs) == 0 {
		return nil
	}
	total := 0.0
	for _, x := range xs {
		total += x
	}
	m := total / float64(len(xs))
	return &m
}

func rate3(v *float64) string {
	if v == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.3f", *v)
}

func (c Composition) Lines() []string {
	out := []string{c.Ruler.Line(), fmt.Sprintf("composition %s min_stratum_held_out=%d resamples=%d seed=%d level=%.2f",
		c.Deduction, MinStratumHeldOut, BootstrapResamples, BootstrapSeed, BootstrapLevel)}
	out = append(out, fmt.Sprintf("population headline_items=%d composed=%d not_held_out=%d not_asked_of_every_column=%d",
		c.HeadlineItems, len(c.matrix), c.NotHeldOut, c.NotAskedOfAll))
	var entered, excluded []string
	for _, s := range c.Strata {
		if s.Entered {
			entered = append(entered, s.Name)
		} else {
			excluded = append(excluded, fmt.Sprintf("%s:%d", s.Name, s.HeldOut))
		}
	}
	line := fmt.Sprintf("strata_entered=%s strata_excluded=%s", orDash(entered), orDash(excluded))
	switch len(entered) {
	case 0:
		line += " (no stratum holds " + fmt.Sprint(MinStratumHeldOut) + " held-out items: no macro)"
	case 1:
		line += " (one stratum entered: the macro equals its rate)"
	}
	out = append(out, line)
	for _, t := range c.Totals {
		out = append(out, fmt.Sprintf("column=%s headline_macro=%s pooled=%s pooled_composite=%.3f deducted=%d/%d",
			t.Label, rate3(t.Macro), share(t.Pooled.Right, t.Pooled.Items), t.Pooled.Composite, t.Pooled.Deducted, t.Pooled.Items))
	}
	for _, s := range c.Strata {
		for _, cell := range s.Cells {
			out = append(out, fmt.Sprintf("column=%s stratum=%s entered=%t %s", cell.Label, s.Name, s.Entered, cell.line()))
		}
		for _, b := range s.Bins {
			for _, cell := range b.Cells {
				out = append(out, fmt.Sprintf("column=%s stratum=%s size=%s right=%s composite=%.3f", cell.Label, s.Name, b.Bin, share(cell.Right, cell.Items), cell.Composite))
			}
		}
	}
	for _, t := range c.Totals {
		out = append(out, fmt.Sprintf("column=%s citations %s absent_reports=%d", t.Label, t.Pooled.Citations.Line(), t.Pooled.AbsentReports))
	}
	for _, m := range c.SizeMacro {
		out = append(out, fmt.Sprintf("column=%s size_macro=%s (secondary, never the headline)", m.Label, rate3(m.Macro)))
	}
	for _, p := range c.Pairs {
		out = append(out, p.Line())
	}
	for _, l := range c.Leakage {
		var parts []string
		for _, f := range AllLeakFindings() {
			if s, ok := l.ByLeak[f]; ok {
				parts = append(parts, fmt.Sprintf("%s=%s", f, share(s.Right, s.Items)))
			}
		}
		readFix := "read_fix=declared_absent"
		if l.ReadFix != nil {
			readFix = "read_fix=" + counts(l.ReadFix)
		}
		out = append(out, fmt.Sprintf("leakage column=%s %s %s", l.Label, strings.Join(parts, " "), readFix))
		out = append(out, l.readFixLine())
	}
	return out
}

func (l ColumnLeakage) readFixLine() string {
	if l.ReadFix == nil {
		return fmt.Sprintf("read_fix column=%s outcomes=declared_absent reason=%q excluded_read_fix=n/a", l.Label, l.ReadFixAbsent)
	}
	return fmt.Sprintf("read_fix column=%s outcomes=given excluded_read_fix=%d unknown_read_fix=%d no_read_fix_outcome=%d",
		l.Label, l.Excluded, l.Unknown, l.NoOutcome)
}

func (s StratumCell) line() string {
	on, of := s.Citations.StrictPrecision()
	return fmt.Sprintf("right=%s deducted=%d composite=%.3f absent_reports=%d strict_precision=%s",
		share(s.Right, s.Items), s.Deducted, s.Composite, s.AbsentReports, share(on, of))
}

func (p PairInterval) Line() string {
	if p.Diff == nil {
		return fmt.Sprintf("paired %s-%s diff=n/a ci95=n/a resolved=%s excluded_read_fix=%d", p.First, p.Second, p.Verdict, p.ExcludedReadFix)
	}
	return fmt.Sprintf("paired %s-%s diff=%+.3f ci95=[%+.3f,%+.3f] resolved=%s excluded_read_fix=%d", p.First, p.Second, *p.Diff, *p.Low, *p.High, p.Verdict, p.ExcludedReadFix)
}

func orDash(xs []string) string {
	if len(xs) == 0 {
		return "-"
	}
	return strings.Join(xs, ",")
}
