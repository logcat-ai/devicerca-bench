// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"fmt"
	"slices"
	"strings"
)

type PoolSet struct {
	Name  string
	Items []ScoredItem
}

type PooledCard struct {
	Card ReportCard  `json:"card"`
	Sets []PoolTally `json:"sets"`
}

type PoolTally struct {
	Name       string      `json:"name"`
	Ruler      Ruler       `json:"ruler"`
	Totals     KeyedTally  `json:"totals"`
	TierTotals []TierTally `json:"tier_totals,omitempty"`
}

func BuildPooledCard(sets []PoolSet, reports []GradedReport) (PooledCard, error) {
	if len(sets) < 2 {
		return PooledCard{}, fmt.Errorf("a pooled card pools two or more key sets; %d given", len(sets))
	}
	var out PooledCard
	var all []ScoredItem

	seen := map[string]string{}
	once := func(set, what, id string) error {
		if id == "" {
			return nil
		}
		if other, ok := seen[what+"\x00"+id]; ok {
			return fmt.Errorf("%s %q is in key sets %s and %s: a pooled card counts a question once, so score it in one of them",
				what, clip(id, 80), other, clip(set, 64))
		}
		seen[what+"\x00"+id] = set
		return nil
	}
	var names []string
	var rules oneRuler
	for _, s := range sets {
		if blank(s.Name) || slices.Contains(names, s.Name) {
			return PooledCard{}, fmt.Errorf("key set %q is unnamed or pooled twice", clip(s.Name, 64))
		}
		names = append(names, s.Name)
		c, err := BuildCard(s.Items, nil)
		if err != nil {
			return PooledCard{}, fmt.Errorf("key set %s: %w", clip(s.Name, 64), err)
		}
		if err := rules.add("key set "+clip(s.Name, 64), c.Ruler); err != nil {
			return PooledCard{}, fmt.Errorf("%w: pool one ruler's scores", err)
		}
		for _, it := range s.Items {
			if ks := it.Score.Ruler.KeySet; ks != "" && ks != s.Name {
				return PooledCard{}, fmt.Errorf("key set %s holds item %q scored against key set %q", clip(s.Name, 64), clip(it.Score.ItemID, 80), clip(ks, 64))
			}
			if it.QuestionByRef == "" {
				return PooledCard{}, fmt.Errorf("key set %s item %q names no corpus reference for its capture, so a pooled card cannot tell it from another set's question on the same capture re-hashed: record the capture's artifact_ref in its key, or card the set alone",
					clip(s.Name, 64), clip(it.Score.ItemID, 80))
			}
			for _, x := range [][2]string{{"question", it.Question}, {"question (by capture)", it.QuestionByRef}, {"report", it.Report}, {"item", it.Score.ItemID}} {
				if err := once(s.Name, x[0], x[1]); err != nil {
					return PooledCard{}, err
				}
			}
		}
		all = append(all, s.Items...)
		out.Sets = append(out.Sets, PoolTally{Name: s.Name, Ruler: c.Ruler, Totals: c.Totals, TierTotals: c.TierTotals})
	}
	scale := make(map[string]Ruler, len(out.Sets))
	for _, s := range out.Sets {
		scale[s.Name] = s.Ruler
	}
	pooled, set := rules.first, pooledKeySet(scale)
	pooled.KeySet, pooled.KeySetSHA256, pooled.ReviewLedgerSHA256 = set.KeySet, set.KeySetSHA256, set.ReviewLedgerSHA256
	card, err := buildCard(pooled, all, reports)
	if err != nil {
		return PooledCard{}, err
	}
	out.Card = card
	return out, nil
}

func (pc PooledCard) Lines() []string {
	var n []string
	for _, s := range pc.Sets {
		n = append(n, fmt.Sprintf("%s:%d", s.Name, s.Totals.Cause.Items))
	}
	out := []string{fmt.Sprintf("pool sets=%d headline_cause_items=%s total=%d (every item weighs one)", len(pc.Sets), strings.Join(n, ","), pc.Card.Totals.Cause.Items)}
	out = append(out, pc.Card.Lines()...)
	for _, s := range pc.Sets {
		row := "set=" + s.Name
		out = append(out, row+" "+s.Ruler.Line())
		out = append(out, keyedLines(row, s.Totals)...)
		out = append(out, tierLines(row, s.TierTotals)...)
	}
	return out
}
