// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcascore

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/citeclass"
	"github.com/logcat-ai/devicerca-bench/rcabridge"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

func ReadDocument(raw []byte, askedUnder string) (rcacontract.Document, benchscore.NoAnswerEnd, string, error) {
	err := rcabridge.PastAsked(raw, cmp.Or(askedUnder, rcacontract.SpecVersion07))
	doc := rcacontract.Document{}
	if err == nil {
		doc, err = rcabridge.ReadGraded(raw)
	}
	if err != nil {
		return rcacontract.Document{}, benchscore.NoAnswerContractRefused, "the contract document does not validate: " + err.Error(), nil
	}
	return doc, benchscore.NoAnswerEndUnknown, "", nil
}

type Item struct {
	Key       benchscore.Key
	Agreement benchscore.AuthorsAgreement
	Checks    func() (benchscore.FactChecks, error)
}

func ItemOf(k benchscore.Key, in GradingInputs) Item {
	return Item{Key: k, Agreement: in.Agreement.Read(), Checks: func() (benchscore.FactChecks, error) { return in.Checks.Read(), nil }}
}

func (it Item) GradedKey(rules string) (benchscore.Key, []string, error) {
	if place := SharedPlace(it.Agreement.Under(rules)); place != nil && benchscore.GradesAtSharedPlace(rules) {
		at, err := it.Key.AtPlaceUnder(rules, place)
		return at, place, err
	}
	return it.Key, nil, nil
}

func SharedPlace(a benchscore.AuthorsAgreement) []string {
	if a.State != benchscore.CauseAgreementSharedPlace {
		return nil
	}
	return a.Place
}

type Answer struct {
	Document func() (doc rcacontract.Document, end benchscore.NoAnswerEnd, why string, err error)

	Posted     *[]string
	Own        *benchscore.Key
	FactOf     map[string]string
	AskedUnder string
	Inputs     []citeclass.Input

	AsksStamped bool
}

func (a Answer) asked(doc rcacontract.Document, graded benchscore.Key) []string {
	var ids []string
	switch {
	case a.Posted != nil:
		ids = slices.Clone(*a.Posted)
	case doc.Question != nil:
		for _, q := range doc.Question.Asks {
			ids = append(ids, q.ID)
		}
	}
	phrased := func(k benchscore.Key) map[string]string {
		out := map[string]string{}
		for _, q := range k.Asks() {
			out[q.ID] = q.Phrased()
		}
		return out
	}
	now := phrased(graded)
	stamped := map[string]string{}
	if a.AsksStamped && doc.Question != nil {
		for _, q := range doc.Question.Asks {
			stamped[q.ID] = q.Text
		}
	}
	var was map[string]string
	if a.Own != nil {
		was = phrased(*a.Own)
	}
	return slices.DeleteFunc(ids, func(id string) bool {
		if s, ok := stamped[id]; ok && s != now[id] {
			return true
		}
		w, ok := was[id]
		return a.Own != nil && (!ok || w != now[id])
	})
}

type Citations func(doc rcacontract.Document, inputs []citeclass.Input) (benchscore.CitationTally, error)

func Score(rules string, verdicts *benchscore.ConfigVerdicts, it Item, a Answer, cite Citations) (benchscore.ItemScore, *rcacontract.Document, benchscore.CitationTally, error) {
	var tally benchscore.CitationTally
	doc, end, why, err := a.Document()
	switch {
	case err != nil:
		return benchscore.ItemScore{}, nil, tally, err
	case end != benchscore.NoAnswerEndUnknown:
		sc, err := benchscore.UnansweredScoreUnder(rules, it.Key.ItemID, end, why)
		return sc, nil, tally, err
	}
	filed := doc
	if doc, err = rcabridge.AsksNamed(doc, a.FactOf); err != nil {
		return benchscore.ItemScore{}, nil, tally, err
	}
	if cite == nil {
		cite = func(doc rcacontract.Document, inputs []citeclass.Input) (benchscore.CitationTally, error) {
			return citeclass.Check(doc, inputs, nil)
		}
	}
	if tally, err = cite(doc, a.Inputs); err != nil {
		return benchscore.ItemScore{}, nil, tally, err
	}
	graded, at, err := it.GradedKey(rules)
	if err != nil {
		return benchscore.ItemScore{}, nil, tally, err
	}

	p := rcabridge.ProjectFor(doc, graded)
	if p.Outcome == rcabridge.OutcomeUnreadable || p.Outcome == rcabridge.OutcomeUnknown {
		return benchscore.ItemScore{}, nil, tally, fmt.Errorf("a document read at the graded level projected %s: %s", p.Outcome, p.Outcome.Describe())
	}
	checks, err := it.Checks()
	if err != nil {
		return benchscore.ItemScore{}, nil, tally, err
	}
	reading := p.Reading().WithConfigVerdicts(verdicts).WithConclusionText(rcabridge.ConclusionText(doc)).WithKindsCarried(rcabridge.KindsCarried(doc, a.AskedUnder))
	text := rcabridge.Text(doc)
	sc, err := benchscore.ScoreReadingUnder(rules, graded, reading, text, a.asked(doc, graded), checks)
	if err == nil {
		sc, err = benchscore.WithContractDetail(sc, graded, reading, text, doc.Level().String(), checks, tally)
	}
	if err != nil {
		return benchscore.ItemScore{}, nil, tally, err
	}
	sc.GradedAt = at
	if sc.Outcome == benchscore.OutcomeGraded {
		sc.ClaimGrid = rcabridge.ClaimGrid(doc)
		if it.Key.Kind.Axis() == benchscore.AxisCause {
			sc.Grounding = rcabridge.Grounding(doc)
		}
	}
	return sc, &filed, tally, nil
}

func Settle(sc benchscore.ItemScore, kind benchscore.ItemKind, concurrency int, grounding benchscore.SourceGrounding, stamp Stamp, rules string) (benchscore.ItemScore, error) {
	if sc.Outcome == benchscore.OutcomeKeyDefect {
		return sc, fmt.Errorf("its key is defective under rules %s: %s", rules, sc.Reason)
	}
	sc.Concurrency, sc.SourceGrounding = max(concurrency, 1), grounding
	if err := sc.Check(kind); err != nil {
		return sc, fmt.Errorf("its score: %w", err)
	}
	return stamp.On(sc), nil
}
