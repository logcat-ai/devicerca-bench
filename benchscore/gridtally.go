// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
)

type GridTally struct {
	Coverage *CoverageTally `json:"coverage,omitempty"`

	Verifiable VerifiableTally `json:"verifiable"`
}

type CoverageTally struct {
	Read   int `json:"grids_read"`
	Unread int `json:"grids_unread"`
	Listed int `json:"listed"`
	Graded int `json:"graded"`
}

type VerifiableTally struct {
	Read       int `json:"grids_read"`
	Unread     int `json:"grids_unread"`
	Asserting  int `json:"asserting"`
	Verifiable int `json:"citing_capture"`
}

func (v *VerifiableTally) add(o VerifiableTally) {
	v.Read, v.Unread, v.Asserting, v.Verifiable = v.Read+o.Read, v.Unread+o.Unread, v.Asserting+o.Asserting, v.Verifiable+o.Verifiable
}

func (v VerifiableTally) line() string {
	if v.Read == 0 {
		return "claims_citing_capture=n/a"
	}
	out := "claims_citing_capture=" + share(v.Verifiable, v.Asserting)
	if v.Unread > 0 {
		out += fmt.Sprintf(" citing_grids_unread=%d", v.Unread)
	}
	return out
}

type gridRead struct {
	recorded       bool
	listed, graded int
	verifiable     VerifiableTally
}

func readGrid(r GradedReport, grid *ClaimGrid) (gridRead, error) {
	var out gridRead
	if grid == nil {
		out.verifiable.Unread = 1
		return out, nil
	}
	out.recorded, out.listed = true, len(grid.Listed)
	out.verifiable.Read = 1
	for _, g := range r.Adjudicated.Grades {
		if !slices.Contains(grid.Listed, g.ClaimID) {
			return gridRead{}, fmt.Errorf("report %q grades claim %q, which its document does not state: grade the claims of the document it was scored on",
				clip(r.Adjudicated.Report, 64), clip(g.ClaimID, 64))
		}
		out.graded++
		if g.Verdict == ClaimVerdictNoAssertion {
			continue
		}
		out.verifiable.Asserting++
		out.verifiable.Verifiable += count(slices.Contains(grid.Cited, g.ClaimID))
	}
	return out, nil
}

func (t *GridTally) count(r gridRead) {
	t.Verifiable.add(r.verifiable)
	if t.Coverage == nil {
		t.Coverage = &CoverageTally{}
	}
	if !r.recorded {
		t.Coverage.Unread++
		return
	}
	t.Coverage.Read++
	t.Coverage.Listed += r.listed
	t.Coverage.Graded += r.graded
}

func (t *GridTally) measured() {
	if t.Coverage != nil && t.Coverage.Read == 0 {
		t.Coverage = nil
	}
}

func (t GridTally) line() string {
	if t.Coverage == nil {
		return ""
	}
	out := fmt.Sprintf(" claims_listed=%d claims_graded=%d", t.Coverage.Listed, t.Coverage.Graded)
	if t.Coverage.Unread > 0 {
		out += fmt.Sprintf(" coverage_grids_unread=%d", t.Coverage.Unread)
	}
	return out
}

type ClaimTierTally struct {
	Tier       string               `json:"tier"`
	Reports    int                  `json:"reports"`
	Verdicts   map[ClaimVerdict]int `json:"verdicts"`
	Verifiable VerifiableTally      `json:"verifiable"`
}

const unmappedTier = "unmapped"

type claimTiers map[string]*ClaimTierTally

func (m claimTiers) add(tier string, r GradedReport, read gridRead) {
	t := m[tier]
	if t == nil {
		t = &ClaimTierTally{Tier: tier, Verdicts: map[ClaimVerdict]int{}}
		m[tier] = t
	}
	t.Reports++
	for _, g := range r.Adjudicated.Grades {
		t.Verdicts[g.Verdict]++
	}
	t.Verifiable.add(read.verifiable)
}

func (m claimTiers) sorted() []ClaimTierTally {
	var sources []KeySource
	for t := range m {
		if t != unmappedTier {
			sources = append(sources, KeySource(t))
		}
	}
	var out []ClaimTierTally
	for _, s := range sortTiers(slices.Values(sources)) {
		out = append(out, *m[string(s)])
	}
	if u := m[unmappedTier]; u != nil {
		out = append(out, *u)
	}
	return out
}

func (t ClaimTierTally) line() string {
	return fmt.Sprintf("claims tier=%s reports=%d %s %s", t.Tier, t.Reports, verdictShares(t.Verdicts), t.Verifiable.line())
}

func gridsOf(items []ScoredItem) map[string]*ClaimGrid {
	grids := map[string]*ClaimGrid{}
	for _, it := range items {
		if g := it.Score.ClaimGrid; g != nil && it.Report != "" {
			grids[it.Report] = g
		}
	}
	return grids
}
