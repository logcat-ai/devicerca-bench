// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type System struct {
	Label   string `json:"label"`
	Harness string `json:"harness"`
	Model   string `json:"model"`

	WebAccess *bool  `json:"web_access"`
	Tools     string `json:"tools"`

	Prompt PromptCondition `json:"prompt"`
}

type PromptCondition string

const (
	PromptUnknown PromptCondition = ""

	PromptAsAsked PromptCondition = "as_asked"

	PromptReportContract PromptCondition = "report_contract"

	PromptNeutral PromptCondition = "neutral"
)

func AllPromptConditions() []PromptCondition {
	return []PromptCondition{PromptUnknown, PromptAsAsked, PromptReportContract, PromptNeutral}
}

func (p PromptCondition) String() string {
	if p == PromptUnknown {
		return "unstated"
	}
	return string(p)
}

func (p PromptCondition) Describe() string {
	switch p {
	case PromptAsAsked:
		return "asked as a user asks"
	case PromptReportContract:
		return "given the report contract and the fault-kind roster"
	case PromptNeutral:
		return "asked for a root-cause analysis report in its own form, graded through a blind transcription"
	case PromptUnknown:
		return "the prompt condition was not stated"
	default:
		return fmt.Sprintf("prompt condition %q is none the comparison names", clip(string(p), 64))
	}
}

func (p PromptCondition) AsksStructured() bool {
	switch p {
	case PromptReportContract:
		return true
	case PromptUnknown, PromptAsAsked, PromptNeutral:
		return false
	default:
		return false
	}
}

func (p PromptCondition) PostsAsks() bool {
	switch p {
	case PromptReportContract, PromptNeutral:
		return true
	case PromptUnknown, PromptAsAsked:
		return false
	default:
		return false
	}
}

func (p PromptCondition) stated() bool {
	switch p {
	case PromptAsAsked, PromptReportContract, PromptNeutral:
		return true
	default:
		return false
	}
}

const (
	MaxComparedSystems  = 16
	MaxSystemLabelBytes = 64
	MaxSystemFieldBytes = 256
	minComparedSystems  = 2
)

var systemLabel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func ValidateSystems(systems []System) error {
	switch n := len(systems); {
	case n < minComparedSystems:
		return fmt.Errorf("a comparison has at least %d systems, got %d", minComparedSystems, n)
	case n > MaxComparedSystems:
		return fmt.Errorf("a comparison has at most %d systems, got %d", MaxComparedSystems, n)
	}
	seen := map[string]bool{}
	for i, s := range systems {
		switch {
		case len(s.Label) > MaxSystemLabelBytes || !systemLabel.MatchString(s.Label):
			return fmt.Errorf("systems[%d]: a label is a plain name of letters, digits, '.', '_' and '-', at most %d bytes", i, MaxSystemLabelBytes)
		case seen[s.Label]:
			return fmt.Errorf("systems[%d]: label %q names two columns", i, s.Label)
		case s.WebAccess == nil:
			return fmt.Errorf("system %s: web_access is required", s.Label)
		case !s.Prompt.stated():
			return fmt.Errorf("system %s: prompt is required, one of %s, %s or %s; got %q", s.Label, PromptAsAsked, PromptReportContract, PromptNeutral, clip(string(s.Prompt), 64))
		}
		seen[s.Label] = true
		for _, f := range [][2]string{{"harness", s.Harness}, {"model", s.Model}, {"tools", s.Tools}} {
			if !PlainText(f[1], MaxSystemFieldBytes) {
				return fmt.Errorf("system %s: %s is required, printable, at most %d bytes", s.Label, f[0], MaxSystemFieldBytes)
			}
		}
	}
	return nil
}

func Printable(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

func PlainText(s string, limit int) bool { return !blank(s) && len(s) <= limit && Printable(s) }

type ComparedSystem struct {
	System     System
	Items      []ScoredItem
	Pool       []PoolSet
	Second     []ScoredItem
	SecondPool []PoolSet
	Reports    []GradedReport
}

func (c ComparedSystem) AllItems() []ScoredItem {
	out := slices.Clone(c.items())
	out = append(out, c.Second...)
	for _, s := range c.SecondPool {
		out = append(out, s.Items...)
	}
	return out
}

func (c ComparedSystem) items() []ScoredItem {
	if len(c.Pool) == 0 {
		return c.Items
	}
	var out []ScoredItem
	for _, s := range c.Pool {
		out = append(out, s.Items...)
	}
	return out
}

type DeclaredItem struct {
	Set           string `json:"set"`
	ItemID        string `json:"item_id"`
	QuestionByRef string `json:"question_by_ref,omitempty"`
}

const MaxDeclaredItems = 4096

func ValidateDeclaredItems(items []DeclaredItem) error {
	switch {
	case len(items) == 0:
		return errors.New("a comparison declares the items it compares: items is required")
	case len(items) > MaxDeclaredItems:
		return fmt.Errorf("a comparison declares at most %d items, got %d", MaxDeclaredItems, len(items))
	}
	seen := map[[2]string]bool{}
	for i, d := range items {
		switch k := [2]string{d.Set, d.ItemID}; {
		case !PlainText(d.Set, MaxSystemFieldBytes) || validateItemID(d.ItemID) != nil || !Printable(d.ItemID) || len(d.QuestionByRef) > MaxSystemFieldBytes:
			return fmt.Errorf("items[%d]: set and item_id are required, printable and bounded", i)
		case seen[k]:
			return fmt.Errorf("items[%d]: key set %s item %q is declared twice", i, clip(d.Set, 64), clip(d.ItemID, 80))
		default:
			seen[k] = true
		}
	}
	return nil
}

type Comparison struct {
	CatalogVersion string `json:"catalog_version"`

	Ruler   Ruler           `json:"ruler"`
	Systems []System        `json:"systems"`
	Rows    []ComparisonRow `json:"rows"`

	Totals []SystemTotals `json:"totals"`

	Absent []AbsentSystem `json:"absent,omitempty"`
}

type AbsentSystem struct {
	System string `json:"system"`
	Reason string `json:"reason"`
}

type SystemTotals struct {
	Label           string           `json:"label"`
	Totals          KeyedTally       `json:"totals"`
	Tiers           []TierTally      `json:"tiers,omitempty"`
	ClaimTiers      []ClaimTierTally `json:"claim_tiers,omitempty"`
	Concurrency     []int            `json:"concurrency,omitempty"`
	SourceGrounding SourceGrounding  `json:"source_grounding,omitempty"`

	OutsideCompared *int `json:"outside_compared,omitempty"`

	Consistency *Consistency `json:"consistency,omitempty"`
}

type ComparisonRow struct {
	Surface Surface          `json:"surface,omitempty"`
	Kind    ItemKind         `json:"kind,omitempty"`
	Members []Surface        `json:"members,omitempty"`
	Cells   []ComparisonCell `json:"cells"`
}

type ComparisonCell struct {
	Label string       `json:"label"`
	Card  *SurfaceCard `json:"card"`
}

func BuildComparison(cols []ComparedSystem, declared []DeclaredItem) (Comparison, error) {
	systems := make([]System, len(cols))
	for i, c := range cols {
		systems[i] = c.System
	}
	if err := ValidateSystems(systems); err != nil {
		return Comparison{}, err
	}
	var outside []int
	if declared != nil {
		var err error
		if cols, outside, err = declaredColumns(cols, declared); err != nil {
			return Comparison{}, err
		}
	}
	all := make([][]ScoredItem, len(cols))
	for i, c := range cols {
		all[i] = c.items()
	}
	reportSeen := map[string]string{}
	for i, c := range cols {
		if len(all[i]) == 0 && len(c.Reports) == 0 {
			return Comparison{}, fmt.Errorf("system %s: nothing was scored or graded", c.System.Label)
		}
		if err := ValidateGradedReports(c.Reports); err != nil {
			return Comparison{}, fmt.Errorf("system %s: %w", c.System.Label, err)
		}
		for _, r := range c.Reports {
			if other, ok := reportSeen[r.Adjudicated.Report]; ok {
				return Comparison{}, fmt.Errorf("report %q is counted for both %s and %s", clip(r.Adjudicated.Report, 64), other, c.System.Label)
			}
			reportSeen[r.Adjudicated.Report] = c.System.Label
		}
	}
	if err := checkItemSets(cols, all); err != nil {
		return Comparison{}, err
	}

	pooled := make([]*PooledCard, len(cols))
	for i, c := range cols {
		if len(c.Pool) > 0 {
			pc, err := BuildPooledCard(c.Pool, c.Reports)
			if err != nil {
				return Comparison{}, fmt.Errorf("system %s: %w", c.System.Label, err)
			}
			pooled[i] = &pc
		}
	}
	ruler, err := checkRulers(cols, all, pooled)
	if err != nil {
		return Comparison{}, err
	}
	columns := make([]ReportCard, len(cols))
	for i, c := range cols {
		if columns[i], err = columnCard(ruler, c, pooled[i]); err != nil {
			return Comparison{}, fmt.Errorf("system %s: %w", c.System.Label, err)
		}
	}

	cards := make([]map[string]*SurfaceCard, len(cols))
	rows := map[string]ComparisonRow{}
	totals := make([]SystemTotals, len(cols))
	for i, c := range cols {
		cards[i] = map[string]*SurfaceCard{}
		card := columns[i]
		cons, err := columnConsistency(c)
		if err != nil {
			return Comparison{}, fmt.Errorf("system %s: %w", c.System.Label, err)
		}
		totals[i] = SystemTotals{Label: c.System.Label, Totals: card.Totals, Tiers: card.TierTotals, ClaimTiers: card.ClaimTiers,
			Concurrency: card.Concurrency, SourceGrounding: card.SourceGrounding, Consistency: cons}
		if outside != nil {
			totals[i].OutsideCompared = &outside[i]
		}
		for _, sc := range card.Surfaces {
			id := rowID(sc.Surface, sc.Kind, sc.Members)
			cards[i][id] = &sc
			rows[id] = ComparisonRow{Surface: sc.Surface, Kind: sc.Kind, Members: sc.Members}
		}
	}
	out := Comparison{CatalogVersion: ClaimCatalogVersion, Ruler: ruler, Systems: systems, Totals: totals}
	for _, id := range slices.Sorted(maps.Keys(rows)) {
		row := rows[id]
		for i, c := range cols {
			row.Cells = append(row.Cells, ComparisonCell{Label: c.System.Label, Card: cards[i][id]})
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

func checkItemSets(cols []ComparedSystem, all [][]ScoredItem) error {
	type first struct {
		label string
		items map[string]bool
	}
	byRow := map[string]first{}
	for i, c := range cols {
		mine := map[string]map[string]bool{}
		for _, it := range all[i] {
			id := rowID(it.Surface, it.Kind, it.Members)
			if mine[id] == nil {
				mine[id] = map[string]bool{}
			}
			if mine[id][it.Score.ItemID] {
				return fmt.Errorf("system %s scores item %q twice; a column counts one run per item", c.System.Label, clip(it.Score.ItemID, 80))
			}
			mine[id][it.Score.ItemID] = true
		}
		for _, id := range slices.Sorted(maps.Keys(mine)) {
			ref, ok := byRow[id]
			if !ok {
				byRow[id] = first{c.System.Label, mine[id]}
				continue
			}
			extra, missing := 0, 0
			for it := range mine[id] {
				if !ref.items[it] {
					extra++
				}
			}
			for it := range ref.items {
				if !mine[id][it] {
					missing++
				}
			}
			if extra+missing > 0 {
				return fmt.Errorf("row %s: %s scores %d item(s) %s does not and misses %d it scores; every column scores the same items, an unanswered run scored as failed (score)",
					rowName(id), c.System.Label, extra, ref.label, missing)
			}
		}
	}
	return nil
}

func checkRulers(cols []ComparedSystem, all [][]ScoredItem, pooled []*PooledCard) (Ruler, error) {
	o := oneRuler{keySet: true}
	keyFile, rerun := map[string]string{}, map[string]string{}
	for i, c := range cols {
		if len(all[i]) == 0 {
			continue
		}
		r, err := columnRuler(c, pooled[i])
		if err != nil {
			return Ruler{}, fmt.Errorf("system %s: %w", c.System.Label, err)
		}
		if err := o.add(c.System.Label, r); err != nil {
			return Ruler{}, fmt.Errorf("%w; score every column under one ruler", err)
		}
		for _, it := range all[i] {
			if prior, ok := keyFile[it.Score.ItemID]; ok && prior != it.Score.KeySHA256 {
				return Ruler{}, fmt.Errorf("item %q was scored against two versions of its key file", clip(it.Score.ItemID, 80))
			}
			keyFile[it.Score.ItemID] = it.Score.KeySHA256
			if !it.Score.ReadsRerun(nil) {
				continue
			}
			if prior, ok := rerun[it.Score.ItemID]; ok && prior != it.Score.RerunSHA256 {
				return Ruler{}, fmt.Errorf("item %q was scored against two re-runs of its key, which grade its facts differently", clip(it.Score.ItemID, 80))
			}
			rerun[it.Score.ItemID] = it.Score.RerunSHA256
		}
	}
	return o.first, nil
}

func columnRuler(c ComparedSystem, pc *PooledCard) (Ruler, error) {
	if pc == nil {
		return rulerOf(c.Items)
	}
	return pc.Card.Ruler, nil
}

func columnCard(ruler Ruler, c ComparedSystem, pc *PooledCard) (ReportCard, error) {
	if pc == nil {
		return buildCard(ruler, c.Items, c.Reports)
	}
	return pc.Card, nil
}

func columnConsistency(c ComparedSystem) (*Consistency, error) {
	switch {
	case len(c.Pool) == 0 && c.Second == nil, len(c.Pool) > 0 && c.SecondPool == nil:
		return NotMeasuredConsistency(), nil
	case len(c.Pool) == 0:
		cons, err := BuildConsistency([]ConsistencySet{{First: c.Items, Second: c.Second}})
		return &cons, err
	}
	const otherSets = "its second run names key sets other than its pool's: name each pooled set's second run once"
	if len(c.SecondPool) != len(c.Pool) {
		return nil, errors.New(otherSets)
	}
	second := map[string][]ScoredItem{}
	for _, s := range c.SecondPool {
		second[s.Name] = s.Items
	}
	sets := make([]ConsistencySet, len(c.Pool))
	for i, s := range c.Pool {
		items, ok := second[s.Name]
		if !ok {
			return nil, errors.New(otherSets)
		}
		sets[i] = ConsistencySet{Name: s.Name, First: s.Items, Second: items}
	}
	cons, err := BuildConsistency(sets)
	return &cons, err
}

func declaredColumns(cols []ComparedSystem, declared []DeclaredItem) ([]ComparedSystem, []int, error) {
	if err := ValidateDeclaredItems(declared); err != nil {
		return nil, nil, err
	}
	want := map[[2]string]DeclaredItem{}
	for _, d := range declared {
		want[[2]string{d.Set, d.ItemID}] = d
	}
	question := map[[2]string]string{}
	keep := func(set string, items []ScoredItem) (kept []ScoredItem, dropped []string) {
		for _, it := range items {
			if _, ok := want[declaredKey(set, it)]; ok {
				kept = append(kept, it)
			} else {
				dropped = append(dropped, it.Report)
			}
		}
		return kept, dropped
	}
	pooled := func(sets []PoolSet) ([]PoolSet, []string) {
		var out []PoolSet
		var dropped []string
		for _, s := range sets {
			kept, d := keep(s.Name, s.Items)
			out, dropped = append(out, PoolSet{Name: s.Name, Items: kept}), append(dropped, d...)
		}
		return out, dropped
	}
	out := make([]ComparedSystem, len(cols))
	outside := make([]int, len(cols))
	for i, c := range cols {
		var dropped []string
		if len(c.Pool) == 0 {
			c.Items, dropped = keep("", c.Items)
			c.Second, _ = keep("", c.Second)
		} else {
			c.Pool, dropped = pooled(c.Pool)
			c.SecondPool, _ = pooled(c.SecondPool)
		}
		outside[i] = len(dropped)
		gone := map[string]bool{}
		for _, r := range dropped {
			gone[r] = true
		}
		c.Reports = slices.DeleteFunc(slices.Clone(c.Reports), func(r GradedReport) bool {
			return r.Adjudicated.Report != "" && gone[r.Adjudicated.Report]
		})
		held := map[[2]string]bool{}
		for _, s := range append([]PoolSet{{Items: c.Items}}, c.Pool...) {
			for _, it := range s.Items {
				k := declaredKey(s.Name, it)
				set := k[0]
				held[k] = true
				if q := want[k].QuestionByRef; q != "" && it.QuestionByRef != q {
					return nil, nil, fmt.Errorf("system %s scores key set %s item %q, which asks another question than the one declared",
						c.System.Label, clip(set, 64), clip(it.Score.ItemID, 80))
				}
				if prior, ok := question[k]; ok && it.QuestionByRef != prior {
					return nil, nil, fmt.Errorf("system %s scores key set %s item %q as another question than an earlier column",
						c.System.Label, clip(set, 64), clip(it.Score.ItemID, 80))
				}
				question[k] = it.QuestionByRef
			}
		}
		for _, d := range declared {
			if !held[[2]string{d.Set, d.ItemID}] {
				return nil, nil, fmt.Errorf("system %s scores no declared key set %s item %q: every column scores every declared item, an unanswered run as failed (score)",
					c.System.Label, clip(d.Set, 64), clip(d.ItemID, 80))
			}
		}
		out[i] = c
	}
	return out, outside, nil
}

func declaredKey(set string, it ScoredItem) [2]string {
	if set == "" {
		return it.key()
	}
	return [2]string{set, it.Score.ItemID}
}

func rowName(id string) string {
	if kind, members, ok := strings.Cut(id, ":"); ok {
		return fmt.Sprintf("kind=%s members=%s", kind, members)
	}
	return "surface=" + id
}

func (c Comparison) Lines() []string {
	out := []string{c.Ruler.Line()}
	width := 0
	for _, s := range c.Systems {
		width = max(width, len(s.Label))
		web := s.WebAccess != nil && *s.WebAccess
		out = append(out, fmt.Sprintf("system=%s harness=%q model=%q web_access=%t tools=%q prompt=%s", s.Label, s.Harness, s.Model, web, s.Tools, s.Prompt))
	}
	for _, a := range c.Absent {
		out = append(out, fmt.Sprintf("absent system=%s reason=%q", a.System, a.Reason))
	}
	row := func(label, s string) string { return fmt.Sprintf("  %-*s  %s", width, label, s) }
	for _, r := range c.Rows {
		out = append(out, rowName(rowID(r.Surface, r.Kind, r.Members)))
		var unverified, claims []string
		tiers := make([][]TierTally, len(r.Cells))
		for i, cell := range r.Cells {
			out = append(out, row(cell.Label, cellLine(cell.Card)))
			if cell.Card == nil {
				continue
			}
			if cell.Card.Items > 0 {
				unverified = append(unverified, row(cell.Label, cell.Card.unverifiedLine()))
				if apart := cell.Card.apartLine(); apart != "" {
					unverified = append(unverified, row(cell.Label, apart))
				}
				tiers[i] = cell.Card.Tiers
			}
			for _, t := range cell.Card.ClaimTiers {
				claims = append(claims, row(cell.Label, t.line()))
			}
		}
		out = slices.Concat(out, unverified, c.tierBlock(row, tiers), claims)
	}
	out = append(out, "totals")
	var unverified, claims, consistency []string
	tiers := make([][]TierTally, len(c.Totals))
	for i, t := range c.Totals {
		keyed := "items=n/a"
		if t.Totals.Items > 0 {
			keyed = t.Totals.cell() + " " + concurrencyLine(t.Concurrency)
			if l := groundingLine(t.SourceGrounding); l != "" {
				keyed += " " + l
			}
			unverified = append(unverified, row(t.Label, t.Totals.unverifiedLine()))
			if apart := t.Totals.apartLine(); apart != "" {
				unverified = append(unverified, row(t.Label, apart))
			}
			if t.Totals.Fix != nil && t.Totals.Fix.Graded > 0 {
				unverified = append(unverified, row(t.Label, t.Totals.Fix.Line()))
			}
			tiers[i] = t.Tiers
		}
		if t.OutsideCompared != nil {
			keyed += fmt.Sprintf(" outside_compared=%d", *t.OutsideCompared)
		}
		out = append(out, row(t.Label, keyed))
		for _, ct := range t.ClaimTiers {
			claims = append(claims, row(t.Label, ct.line()))
		}
		if t.Consistency != nil {
			for _, l := range t.Consistency.Lines() {
				consistency = append(consistency, row(t.Label, l))
			}
		}
	}
	if l := unequalPassesLine(c.Totals); l != "" {
		out = append(out, l)
	}
	return slices.Concat(out, unverified, c.tierBlock(row, tiers), claims, consistency)
}

func (c Comparison) tierBlock(row func(label, s string) string, tiers [][]TierTally) []string {
	lines := map[KeySource][]string{}
	for i, ts := range tiers {
		for _, t := range ts {
			lines[t.Source] = append(lines[t.Source], row(c.Systems[i].Label, "tier="+string(t.Source)+" "+t.KeyedTally.cell()))
		}
	}
	var out []string
	for _, tier := range sortTiers(maps.Keys(lines)) {
		out = append(out, lines[tier]...)
	}
	return out
}

func (t KeyedTally) cell() string {
	return fmt.Sprintf("items=%d graded=%d%s facts_correct=%s graded_items_facts_not_asked=%d%s", t.Items, t.Graded, t.axes(), t.factShare(), t.FactsNotAsked, t.recorded())
}

func cellLine(sc *SurfaceCard) string {
	if sc == nil {
		return "n/a"
	}
	keyed := "items=n/a"
	if sc.Items > 0 {
		keyed = sc.KeyedTally.cell()
	}
	claims := "claims=n/a"
	if sc.Reports > 0 {
		claims = fmt.Sprintf("reports=%d %s flagged=%t", sc.Reports, sc.claimShares(), sc.Flagged)
	}
	return keyed + " | " + claims
}
