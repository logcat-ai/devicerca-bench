// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package citeclass

import (
	"errors"
	"strings"
	"testing"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

type memTexts struct {
	text    map[string]string
	bounded bool
}

func (m memTexts) Open(in Input) (string, error) {
	if _, ok := m.text[in.CorpusID]; !ok {
		return "", errors.New("no such input")
	}
	return in.CorpusID, nil
}

func (m memTexts) Walk(path string, visit func(Unit) (bool, error)) error {
	if m.bounded {
		return ErrReadBound
	}
	_, err := visit(Unit{Text: strings.NewReader(m.text[path])})
	return err
}

func cited(quote string, line int) rcacontract.Document {
	return rcacontract.Document{Members: []rcacontract.Member{{ID: "m1", Name: "log.txt"}}, Evidence: []rcacontract.Evidence{{ID: "e1",
		At: rcacontract.Locator{Kind: rcacontract.LocatorLines, Member: "m1", Start: line, End: line}, Quote: quote, QuoteState: rcacontract.QuoteIncluded}}}
}

func TestTheClassingReadsOnlyThroughItsReader(t *testing.T) {
	in := []Input{{Name: "log.txt", CorpusID: "c1", SHA256: "x"}}
	text := "alpha starts\nbeta refused handle 0x3f\ngamma stops\n"
	for name, tc := range map[string]struct {
		r    Reader
		line int
		want string
	}{
		"no reader":  {nil, 2, "not_checked:" + WhyNoReader},
		"on lines":   {func(int64) Texts { return memTexts{text: map[string]string{"c1": text}} }, 2, string(benchscore.CitationOnLines)},
		"near":       {func(int64) Texts { return memTexts{text: map[string]string{"c1": text}} }, 3, string(benchscore.CitationNear)},
		"over bound": {func(int64) Texts { return memTexts{text: map[string]string{"c1": text}, bounded: true} }, 2, "not_checked:" + WhyBound},
	} {
		got := Classes(cited("beta refused handle 0x3f", tc.line), in, tc.r)
		if len(got) != 1 {
			t.Fatalf("%s: %d citations classed", name, len(got))
		}
		g := string(got[0].Class)
		if got[0].Class == benchscore.CitationNotChecked {
			g += ":" + got[0].Why
		}
		if g != tc.want || got[0].ID != "e1" {
			t.Errorf("%s: %s (%s), want %s", name, g, got[0].ID, tc.want)
		}
	}
}
