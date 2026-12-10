// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

type LocusMatched string

const (
	LocusMatchedUnknown  LocusMatched = ""
	LocusMatchedRepaired LocusMatched = "repaired"
	LocusMatchedReported LocusMatched = "reported"
	LocusMatchedAdjacent LocusMatched = "adjacent"
	LocusMatchedNone     LocusMatched = "none"

	LocusMatchedConfiguration LocusMatched = "configuration"

	LocusMatchedPath LocusMatched = "path"
)

func AllLocusMatched() []LocusMatched {
	return []LocusMatched{LocusMatchedUnknown, LocusMatchedRepaired, LocusMatchedReported, LocusMatchedAdjacent, LocusMatchedNone,
		LocusMatchedConfiguration, LocusMatchedPath}
}

func MatchLocus(answer []string, k Key) (Relation, LocusMatched) {
	return k.matchLocus(k.places(), answer)
}

func (k Key) RepairedAt(place []string) bool {
	p := k.places()
	a, b := p.compared(place), p.compared(k.Repaired.Coordinates)
	return len(a) > 0 && len(b) > 0 && commonPrefix(a, b) == min(len(a), len(b))
}

func SharedPlaceLevels(ka Key, a []string, kb Key, b []string) int {
	pa, pb := ka.places(), kb.places()
	return max(commonPrefix(pa.compared(a), pa.compared(b)), commonPrefix(pb.compared(a), pb.compared(b)))
}

func (k Key) matchLocus(p places, answer []string) (Relation, LocusMatched) {
	return k.primary().matchLocus(p, answer)
}

type candidate struct {
	coords  []string
	full    Relation
	matched LocusMatched
	cause   bool
}

func (p places) matchCanonical(answer []string, refs []candidate) (Relation, LocusMatched) {
	best, at := p.bestRef(answer, refs)
	if at < 0 {
		return best, LocusMatchedNone
	}
	return best, refs[at].matched
}

func (p places) bestRef(answer []string, refs []candidate) (Relation, int) {
	causesOnly, deepest := p.causesOnly(), p.rules >= deepestLevelFrom

	contradicts := func(answer []string, r candidate) bool {
		coords := r.coords
		for _, o := range refs {
			if causesOnly && r.cause && !o.cause {
				continue
			}
			finer := o.coords
			if len(finer) > len(coords) && commonPrefix(finer, coords) == len(coords) &&
				commonPrefix(answer, finer) < min(len(answer), len(finer)) {
				return true
			}
		}
		return false
	}
	best, won, full := RelationWrong, -1, false
	for i, r := range refs {
		at := p.fileAt(answer, r, refs)
		shared := commonPrefix(at, r.coords)
		switch {
		case shared == len(r.coords) && !contradicts(at, r):
			better := rank(r.full) > rank(best)
			if deepest && full {
				if w := refs[won]; len(r.coords) > len(w.coords) {
					better = !nestsInCause(r, w)
				} else if len(r.coords) < len(w.coords) {
					better = nestsInCause(w, r)
				}
			}
			if better {
				best, won, full = r.full, i, true
			}
		case shared > 0:
			if rank(RelationContainer) > rank(best) {
				best, won = RelationContainer, i
			}
		}
	}
	return best, won
}

func nestsInCause(inner, outer candidate) bool {
	protected := outer.cause || outer.matched == LocusMatchedRepaired
	return protected && len(inner.coords) > len(outer.coords) && commonPrefix(inner.coords, outer.coords) == len(outer.coords)
}

func rank(r Relation) int {
	switch r {
	case RelationExact:
		return 3
	case RelationAdjacent:
		return 2
	case RelationContainer:
		return 1
	default:
		return 0
	}
}

func commonPrefix(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	if n == 1 && isOutsideMark(a[0]) && (len(a) > 1 || len(b) > 1) {
		return 0
	}
	return n
}
