// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type PassTally struct {
	CauseItems    int        `json:"cause_items"`
	CauseGraded   int        `json:"cause_graded"`
	CauseCorrect  int        `json:"cause_correct"`
	OriginItems   int        `json:"origin_items"`
	OriginGraded  int        `json:"origin_graded"`
	OriginCorrect int        `json:"origin_correct"`
	Points        PassPoints `json:"points,omitzero"`
}

type PassPoints struct {
	Graded      int `json:"graded"`
	Unrecorded  int `json:"unrecorded"`
	RightHalves int `json:"right_halves"`
	PointHalves int `json:"point_halves"`
}

func (p *PassTally) add(t KeyedTally) {
	p.CauseItems += t.Cause.Items
	p.CauseGraded += t.Cause.Graded
	p.CauseCorrect += t.Cause.Correct
	p.OriginItems += t.Origin.Items
	p.OriginGraded += t.Origin.Graded
	p.OriginCorrect += t.Origin.Correct
	if f := t.Fix; f != nil {
		p.Points.Graded += f.Graded
		p.Points.Unrecorded += f.Unrecorded
		p.Points.RightHalves += f.RightHalves
		p.Points.PointHalves += f.PointHalves
	}
}

func passLine(passes []PassTally, sameItems bool) string {
	line := fmt.Sprintf("passes=%d", len(passes))
	stat := func(name string, read func(PassTally) float64) {
		values, each := make([]float64, len(passes)), make([]string, len(passes))
		for i, p := range passes {
			values[i] = read(p)
			each[i] = passNumber(values[i])
		}
		if sameItems {
			line += fmt.Sprintf(" %s mean=%s range=%s-%s", name, passNumber(*mean(values)), passNumber(slices.Min(values)), passNumber(slices.Max(values)))
		} else {
			line += fmt.Sprintf(" %s per_pass=%s", name, strings.Join(each, ","))
		}
	}
	axis := func(name string, read func(PassTally) (items, graded, correct int)) bool {
		items, graded, held, short := make([]string, len(passes)), make([]string, len(passes)), 0, false
		for i, p := range passes {
			n, g, _ := read(p)
			items[i], graded[i] = strconv.Itoa(n), strconv.Itoa(g)
			held, short = held+n, short || g != n
		}
		if held == 0 {
			return false
		}
		line += " " + name + "_items=" + strings.Join(items, ",")
		if short {
			line += " " + name + "_graded=" + strings.Join(graded, ",")
		}
		stat(name+"_correct", func(p PassTally) float64 { _, _, c := read(p); return float64(c) })
		return true
	}
	if axis("cause", func(p PassTally) (int, int, int) { return p.CauseItems, p.CauseGraded, p.CauseCorrect }) {
		pointed, unrecorded := 0, 0
		for _, p := range passes {
			pointed += p.Points.Graded
			unrecorded += count(p.Points.Unrecorded > 0)
		}
		switch {
		case unrecorded > 0 && pointed > 0:
			line += fmt.Sprintf(" points_unrecorded_passes=%d", unrecorded)
		case pointed > 0:
			stat("right_points", func(p PassTally) float64 { return float64(p.Points.RightHalves) / 2 })
			stat("fix_headline_points", func(p PassTally) float64 { return float64(p.Points.PointHalves) / 2 })
		}
	}
	axis("origin", func(p PassTally) (int, int, int) { return p.OriginItems, p.OriginGraded, p.OriginCorrect })
	if !sameItems {
		line += "; the passes hold different items, so no mean"
	}
	return line + "; the rows and the totals line are the first pass"
}

func passNumber(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func (c *Consistency) passCount() int {
	if c == nil || c.Outcome != ConsistencyMeasured {
		return 1
	}
	return len(c.Passes)
}

func unequalPassesLine(totals []SystemTotals) string {
	var counts []string
	seen := map[int]bool{}
	for _, t := range totals {
		if t.Totals.Items > 0 {
			seen[t.Consistency.passCount()] = true
			counts = append(counts, fmt.Sprintf("%s=%d", t.Label, t.Consistency.passCount()))
		}
	}
	if len(seen) < 2 {
		return ""
	}
	return "unequal_passes " + strings.Join(counts, " ") + ": a column of one pass has no range, and its count is not a mean"
}
