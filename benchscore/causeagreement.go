// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type CauseAgreement string

const (
	CauseAgreementUnknown CauseAgreement = ""

	CauseAgreementAgreed CauseAgreement = "agreed"

	CauseAgreementContested CauseAgreement = "contested"

	CauseAgreementSingle CauseAgreement = "single_author"

	CauseAgreementSharedPlace CauseAgreement = "agreed_at_shared_place"

	CauseAgreementConstructed CauseAgreement = "constructed"

	CauseAgreementOperatorReviewed CauseAgreement = "operator_reviewed"
)

func AllCauseAgreements() []CauseAgreement {
	return []CauseAgreement{CauseAgreementUnknown, CauseAgreementAgreed, CauseAgreementContested, CauseAgreementSingle,
		CauseAgreementSharedPlace, CauseAgreementConstructed, CauseAgreementOperatorReviewed}
}

type AuthorsAgreement struct {
	State    CauseAgreement
	Place    []string
	Reviewed bool
}

func (a AuthorsAgreement) Under(rules string) AuthorsAgreement {
	if a.Reviewed && ReadsReviewedKeys(rules) {
		return AuthorsAgreement{State: CauseAgreementOperatorReviewed, Reviewed: true}
	}
	return a
}

func (a AuthorsAgreement) Headlines(rules string) bool { return a.Under(rules).State.headlines(rules) }

func ReadsReviewedKeys(rules string) bool { return rulesFrom(rules, reviewedKeysFrom) }

type Author struct {
	Agent         string
	Key           Key
	Fit           MechanismFit
	OldVocabulary bool
	Partial       bool
}

type neighbour struct {
	was Mechanism
	why string
}

var FirstVocabularyNeighbours = map[Mechanism][]neighbour{
	MechLockContention: {
		{MechDeadlock, "parties stalled behind a lock read as a cycle"},
		{MechResourceExhaustion, "one lock is a finite supply many parties demand"},
		{MechSchedulingStarvation, "serialized parties denied progress read as denied the processor"},
		{MechUnboundedWait, "parties blocked behind one lock wait without a bound"},
	},
	MechMissedNotification: {
		{MechUnboundedWait, "a waiter never woken waits without a bound"},
		{MechDeadlock, "a waiter never woken reads as waiting on what another holds"},
	},
	MechExternalCondition: {
		{MechHardwareFault, "an outside condition the device met reads as its hardware failing"},
	},
	MechFalseDetection: {
		{MechHardwareFault, "a detector reporting what did not happen reads as the detector failing"},
	},
}

func migrated(a, b Author) Key {
	k := a.Key
	near := slices.ContainsFunc(FirstVocabularyNeighbours[b.Key.Mechanism], func(n neighbour) bool { return n.was == a.Key.Mechanism })
	if a.OldVocabulary && a.Fit == MechanismFitClosest && near {
		k.Mechanism, k.MechanismAlternates = b.Key.Mechanism, nil
	}
	return k
}

func (a CauseAgreement) String() string {
	if a == CauseAgreementUnknown {
		return "not_derived"
	}
	return string(a)
}

func (a CauseAgreement) Describe() string {
	switch a {
	case CauseAgreementAgreed:
		return "the key's independent authors agree on the cause"
	case CauseAgreementContested:
		return "the key's independent authors disagree on the cause"
	case CauseAgreementSingle:
		return "one independent author keyed the cause"
	case CauseAgreementSharedPlace:
		return "the key's independent authors agree on the cause at the place all of them state"
	case CauseAgreementConstructed:
		return "the key was stated by the generator (constructed or recorded), the ground truth"
	case CauseAgreementOperatorReviewed:
		return "the operator reviewed the key, which decides the item whatever its authors read"
	case CauseAgreementUnknown:
		return "whether the key's authors agree was not derived"
	default:
		return fmt.Sprintf("agreement %q is none the contract names", clip(string(a), 64))
	}
}

func (a CauseAgreement) headlines(rules string) bool {
	switch a {
	case CauseAgreementAgreed, CauseAgreementSingle:
		return true
	case CauseAgreementSharedPlace, CauseAgreementConstructed:
		return GradesAtSharedPlace(rules)
	case CauseAgreementOperatorReviewed:
		return rulesFrom(rules, reviewedKeysFrom)
	case CauseAgreementContested, CauseAgreementUnknown:
		return false
	default:
		return false
	}
}

func AgreeOnCause(authors []Author, graded Key, judge func(a, b Key) ItemScore) AuthorsAgreement {
	if len(authors) == 0 {
		return AuthorsAgreement{State: CauseAgreementSingle}
	}

	if slices.ContainsFunc(authors, func(a Author) bool { return !sameLayouts(a.Key, graded) }) {
		return AuthorsAgreement{State: CauseAgreementContested}
	}
	p := graded.placesUnder(ruling{v: currentRules})
	ref := p.canonical(graded.Repaired.Coordinates)
	authors = slices.Clone(authors)
	for i := range authors {
		authors[i].Key.Repaired = LocusRef{Coordinates: p.readToward(ref, authors[i].Key.Repaired.Coordinates)}
	}
	all := append(slices.Clone(authors), Author{Key: graded})
	nestedOnly := false
	for i, a := range all {
		for _, b := range all[i+1:] {
			ka, kb := migrated(a, b), migrated(b, a)
			ab, ba := judge(ka, kb), judge(kb, ka)
			switch {
			case ab.Correct && ba.Correct:
			case ab.Mechanism == RelationExact && ba.Mechanism == RelationExact && sameCausesBeside(ka, kb) &&
				nested(p.canonical(a.Key.Repaired.Coordinates), p.canonical(b.Key.Repaired.Coordinates)):
				nestedOnly = true
			default:
				return AuthorsAgreement{State: CauseAgreementContested}
			}
		}
	}

	var shared []string
	if nestedOnly {
		for i, a := range all {
			pa := p.canonical(a.Key.Repaired.Coordinates)
			for _, b := range all[i+1:] {
				if !nested(pa, p.canonical(b.Key.Repaired.Coordinates)) {
					return AuthorsAgreement{State: CauseAgreementContested}
				}
			}
			if i < len(authors) && !authors[i].Partial && (shared == nil || len(pa) < len(shared)) {
				shared = pa
			}
		}
		if len(shared) == 0 || len(p.canonical(graded.Repaired.Coordinates)) < len(shared) {
			return AuthorsAgreement{State: CauseAgreementContested}
		}
	}
	agents := map[string]bool{}
	for i, a := range authors {
		switch {
		case a.Partial:
		case a.Agent == "":
			agents[fmt.Sprintf("\x00%d", i)] = true
		default:
			agents[a.Agent] = true
		}
	}
	switch {
	case len(agents) <= 1:
		return AuthorsAgreement{State: CauseAgreementSingle}
	case !nestedOnly:
		return AuthorsAgreement{State: CauseAgreementAgreed}
	}
	return AuthorsAgreement{State: CauseAgreementSharedPlace, Place: shared}
}

func (p places) readToward(ref, place []string) []string {
	c := p.canonical(place)
	same := func(x, y string) bool { return x == y || sameIdent(identOf(x), identOf(y)) }
	consistent := func(r []string) bool {
		for j := 0; j < min(len(r), len(ref)); j++ {
			if !same(r[j], ref[j]) {
				return false
			}
		}
		return true
	}
	if consistent(c) {
		return c
	}

	s := slices.Clone(c)
	if len(s) >= len(ref) {
		for j := range min(len(s), len(ref)) {
			if j == len(s)-1 && !p.shape.finestAt(s, j) {
				continue
			}
			if head, ok := described(s[j]); ok && !same(s[j], ref[j]) && p.resolveLevel(ref[:j], statedLevel{value: head}) == ref[j] {
				s[j] = ref[j]
			}
		}
	}
	if consistent(s) {
		return s
	}
	var found [][]string
	keep := func(r []string) {
		if consistent(r) && !slices.ContainsFunc(found, func(f []string) bool { return slices.Equal(f, r) }) {
			found = append(found, r)
		}
	}

	alike := func(x, y string) bool { return x == y || aliasForm(x) != "" && aliasForm(x) == aliasForm(y) }
	for j := 0; j+1 < len(s) && j < len(ref); j++ {
		for _, sep := range splitJoins {
			if alike(s[j]+sep+s[j+1], ref[j]) {
				keep(slices.Concat(s[:j], []string{ref[j]}, s[j+2:]))
			}
		}
	}
	for j := 0; j < len(s) && j+1 < len(ref); j++ {
		for _, sep := range splitJoins {
			if alike(s[j], ref[j]+sep+ref[j+1]) {
				keep(slices.Concat(s[:j], ref[j:j+2], s[j+1:]))
			}
		}
	}
	if len(found) == 1 {
		return found[0]
	}
	return c
}

func (sh Shape) finestAt(coords []string, i int) bool {
	spec, level, ok := sh.levelAt(coords, i)
	return ok && len(spec.Locus) > 0 && level == spec.Locus[len(spec.Locus)-1]
}

var splitJoins = []string{"/", ".", "::"}

func described(s string) (head string, ok bool) {
	s = strings.TrimSpace(s)
	desc := ""
	if m := displayPair.FindStringSubmatch(s); m != nil {
		head, desc = strings.TrimSpace(m[1]), m[2]
	} else {
		for _, sep := range []string{" - ", " – ", " — ", ": "} {
			if h, d, found := strings.Cut(s, sep); found {
				head, desc = strings.TrimSpace(h), d
				break
			}
		}
	}
	return head, head != "" && proseOnly(desc)
}

func proseOnly(desc string) bool {
	words := strings.Fields(desc)
	for _, w := range words {
		w = strings.Trim(w, `,;.!?'"`)
		if strings.ContainsAny(w, "0123456789_./\\:#$>[]{}<()=@") || strings.ToLower(w[min(1, len(w)):]) != w[min(1, len(w)):] {
			return false
		}
	}
	return len(words) > 0
}

func ScoreAuthor(k Key, s Submission) ItemScore {
	return score(k, s, commitmentOf(k.Kind, s.Answer, false), FactChecks{every: true, strict: true}, ruling{v: currentRules})
}

func GradesAtSharedPlace(rules string) bool { return rulesFrom(rules, equivalencesFrom) }

func (k Key) AtPlace(place []string) (Key, error) { return k.AtPlaceUnder(ScoringRules, place) }

func (k Key) AtPlaceUnder(rules string, place []string) (Key, error) {
	p := k.places()
	if r := p.canonical(k.Repaired.Coordinates); len(place) == 0 || len(place) > len(r) || commonPrefix(place, r) != len(place) {
		return Key{}, errors.New("the shared place is not within the key's own repaired location")
	}
	out := k
	out.Repaired = LocusRef{Coordinates: slices.Clone(place)}
	if rulesFrom(rules, sharedSpellingsFrom) {
		out.Repaired.Spellings = spellingsWithin(k.Repaired.Spellings, len(place))
	}
	if nested(p.canonical(k.Reported.Coordinates), place) {
		out.Reported = LocusRef{}
	}
	out.Adjacent = slices.DeleteFunc(slices.Clone(k.Adjacent), func(a LocusRef) bool { return nested(p.canonical(a.Coordinates), place) })
	return out, ValidateKey(out)
}

func spellingsWithin(spellings [][]string, n int) [][]string {
	out := slices.Clone(spellings[:min(n, len(spellings))])
	for len(out) > 0 && len(out[len(out)-1]) == 0 {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return nil
	}
	for i := range out {
		out[i] = slices.Clone(out[i])
	}
	return out
}

func checkAgreements(items []ScoredItem) (derived bool, err error) {
	var with, without []string
	for _, it := range items {
		if it.Kind.Axis() != AxisCause {
			continue
		}
		if !slices.Contains(AllCauseAgreements(), it.Agreement) {
			return false, fmt.Errorf("item %q: %s", clip(it.Score.ItemID, 80), it.Agreement.Describe())
		}
		if it.Agreement == CauseAgreementUnknown {
			without = append(without, it.Score.ItemID)
		} else {
			with = append(with, it.Score.ItemID)
		}
	}
	if len(with) > 0 && len(without) > 0 {
		return false, fmt.Errorf("items %s carry no cause agreement beside items that do: derive every item's or none", clip(strings.Join(without, ","), 160))
	}
	return len(with) > 0, nil
}
