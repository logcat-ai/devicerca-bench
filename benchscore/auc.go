// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"slices"
)

func AUC(pos, neg []float64) float64 {
	if len(pos) == 0 || len(neg) == 0 {
		return -1
	}
	type scored struct {
		s   float64
		pos bool
	}
	all := make([]scored, 0, len(pos)+len(neg))
	for _, s := range pos {
		all = append(all, scored{s, true})
	}
	for _, s := range neg {
		all = append(all, scored{s, false})
	}
	slices.SortFunc(all, func(a, b scored) int { return cmp.Compare(a.s, b.s) })

	var rankSum float64
	for i := 0; i < len(all); {
		j := i
		for j < len(all) && all[j].s == all[i].s {
			j++
		}
		mid := float64(float64(i+j+1) / 2)
		for k := i; k < j; k++ {
			if all[k].pos {
				rankSum += mid
			}
		}
		i = j
	}
	np, nn := float64(len(pos)), float64(len(neg))
	return (rankSum - float64(np*(np+1)/2)) / (np * nn)
}

func WeightedAUC(pos, neg, wpos, wneg []float64) float64 {
	if wpos == nil && wneg == nil {
		return AUC(pos, neg)
	}
	if len(pos) == 0 || len(neg) == 0 {
		return -1
	}
	weight := func(w []float64, i int) float64 {
		if w == nil {
			return 1
		}
		return w[i]
	}
	type scored struct {
		s, w float64
		pos  bool
	}
	all := make([]scored, 0, len(pos)+len(neg))
	var wp, wn float64
	for i, s := range pos {
		all = append(all, scored{s, weight(wpos, i), true})
		wp += weight(wpos, i)
	}
	for i, s := range neg {
		all = append(all, scored{s, weight(wneg, i), false})
		wn += weight(wneg, i)
	}
	slices.SortFunc(all, func(a, b scored) int { return cmp.Compare(a.s, b.s) })
	var below, sum float64
	for i := 0; i < len(all); {
		j := i
		var runPos, runNeg float64
		for j < len(all) && all[j].s == all[i].s {
			if all[j].pos {
				runPos += all[j].w
			} else {
				runNeg += all[j].w
			}
			j++
		}
		sum += float64(runPos * (below + float64(runNeg/2)))
		below += runNeg
		i = j
	}
	return sum / float64(wp*wn)
}

func AUCVariance(a float64, n1, n2 int) float64 {
	q1, q2 := a/(2-a), 2*a*a/(1+a)
	aa := float64(a * a)
	t0 := float64(a * (1 - a))
	t1 := float64(float64(n1-1) * (q1 - aa))
	t2 := float64(float64(n2-1) * (q2 - aa))
	return (t0 + t1 + t2) / float64(n1*n2)
}
