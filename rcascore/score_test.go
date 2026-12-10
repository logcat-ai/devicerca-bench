// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcascore

import (
	"slices"
	"testing"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

func TestARewordedAskIsNotAsked(t *testing.T) {
	own := benchscore.Key{Kind: benchscore.ItemKindFacts, Question: "question three", Mechanism: benchscore.MechUndetermined,
		Facts: []benchscore.Fact{{ID: "f1", Kind: benchscore.FactKindCount, Ask: "how many of thing three?", Value: "4", Command: "cmd three"}}}
	reworded := own
	reworded.Facts = []benchscore.Fact{own.Facts[0]}
	reworded.Facts[0].Ask = "how many of thing three, counted again?"
	posted := []string{"f1"}
	a := Answer{Posted: &posted, Own: &own}
	if got := a.asked(rcacontract.Document{}, own); !slices.Equal(got, posted) {
		t.Errorf("the same ask: %v", got)
	}
	if got := a.asked(rcacontract.Document{}, reworded); len(got) != 0 {
		t.Errorf("a reworded ask: %v, want none", got)
	}
	a.Own = nil
	if got := a.asked(rcacontract.Document{}, reworded); !slices.Equal(got, posted) {
		t.Errorf("no own key at hand: %v", got)
	}

	stampedAs := func(text string) rcacontract.Document {
		return rcacontract.Document{Question: &rcacontract.Question{Asks: []rcacontract.Ask{{ID: "f1", Text: text}}}}
	}
	posting := own.Asks()[0].Phrased()
	for _, c := range []struct {
		name    string
		a       Answer
		doc     rcacontract.Document
		graded  benchscore.Key
		readsF1 bool
	}{
		{"stamped as the graded key asks", Answer{Posted: &posted, Own: &own, AsksStamped: true}, stampedAs(posting), own, true},
		{"stamped in other words", Answer{Posted: &posted, Own: &own, AsksStamped: true}, stampedAs("how many?"), own, false},
		{"stamped in other words, no own key", Answer{Posted: &posted, AsksStamped: true}, stampedAs("how many?"), own, false},
		{"stamped, the ask not in the question", Answer{Posted: &posted, Own: &own, AsksStamped: true}, rcacontract.Document{}, own, true},
		{"a comparator's own words", Answer{Posted: &posted, Own: &own}, stampedAs("how many?"), own, true},
	} {
		if got := c.a.asked(c.doc, c.graded); slices.Equal(got, posted) != c.readsF1 {
			t.Errorf("%s: asked %v", c.name, got)
		}
	}
	if !slices.Equal(posted, []string{"f1"}) {
		t.Errorf("asked wrote the posted ids: %v", posted)
	}
}
