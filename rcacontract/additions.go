package rcacontract

import (
	"errors"
	"fmt"
)

// orderedAdditions is what a strict reader holds the 0.2.0 additions to beyond
// their keys and words: a chain's orders run 1, 2, … in list order, it states
// at most one root and the root has the highest order; an upstream change's
// ref is written in its kind's grammar (UpstreamKind.RefFits); an answer's
// basis sits where answerBases says, and a conclusion's reported-at list where
// reportedAt says.
func (d Document) orderedAdditions() error {
	if c := d.Conclusion; c != nil {
		if err := checkChain(len(c.Chain), func(i int) (int, bool) { return c.Chain[i].Order, c.Chain[i].Role.IsRoot() }); err != nil {
			return err
		}
	}
	for i, f := range d.Fixes {
		if err := checkUpstream(i, f.Upstream); err != nil {
			return err
		}
	}
	if err := d.answerBases(); err != nil {
		return err
	}
	return d.reportedAt()
}

// checkChain holds a chain of n steps to its order: orders run 1, 2, … in list order, and at most
// one root sits at the highest. step is a step's order and whether it is the root.
func checkChain(n int, step func(int) (order int, root bool)) error {
	roots := 0
	for i := range n {
		order, root := step(i)
		if order != i+1 {
			return fmt.Errorf("rcacontract: $.conclusion.chain[%d].order: %d; write %d (orders run from 1 at the symptom, one per step in list order)", i, order, i+1)
		}
		if root {
			if roots++; roots > 1 || i != n-1 {
				return fmt.Errorf("rcacontract: $.conclusion.chain[%d].role: a root that is not the last step; a chain states one root, at its highest order", i)
			}
		}
	}
	return nil
}

// checkUpstream holds fix i's upstream changes to their kinds' grammars.
func checkUpstream(i int, upstream []UpstreamChange) error {
	for j, u := range upstream {
		if !u.Kind.RefFits(u.Ref) {
			return fmt.Errorf("rcacontract: $.fixes[%d].upstream[%d].ref: %q is not a %s ref; %s", i, j, Clip(u.Ref), u.Kind, u.Kind.Describe())
		}
	}
	return nil
}

// reportedAt holds the 0.4.0 reported-at list to the conclusion it may sit on:
// a cause of a 0.4.0 or later document may state it (absent is not stated, an
// empty list states none), no other conclusion does, and an earlier document
// carries none. A document whose version this reader does not read is judged
// on the cause rule alone.
func (d Document) reportedAt() error {
	c := d.Conclusion
	if c == nil || c.ReportedAt == nil {
		return nil
	}
	minor, known := minorOf(d.SpecVersion)
	switch {
	case known && minor < 4:
		return fmt.Errorf("rcacontract: $.conclusion.reported_at: reported_at is defined from 0.4.0, and this document states %s", Clip(d.SpecVersion))
	case !c.State.IsCause():
		return errors.New("rcacontract: $.conclusion.reported_at: reported_at is stated with a cause alone")
	}
	return nil
}

// answerBases holds the 0.3.0 basis to the answer it may sit on: a stated
// answer of a 0.3.0 or later document states it, no other answer does, and an
// earlier document carries none. A document whose version this reader does
// not read is judged on the stated-answer rule alone.
func (d Document) answerBases() error {
	minor, known := minorOf(d.SpecVersion)
	for i, a := range d.Answers {
		switch {
		case known && minor < 3 && a.Basis != AnswerBasisUnknown:
			return fmt.Errorf("rcacontract: $.answers[%d].basis: basis is defined from 0.3.0, and this document states %s", i, Clip(d.SpecVersion))
		case !a.State.IsStated() && a.Basis != AnswerBasisUnknown:
			return fmt.Errorf("rcacontract: $.answers[%d].basis: basis is stated with a stated answer alone", i)
		case known && minor >= 3 && a.State.IsStated() && a.Basis == AnswerBasisUnknown:
			return fmt.Errorf("rcacontract: $.answers[%d].basis: a stated answer states its basis; write %s", i, OneOf(Words[AnswerBasis]()))
		}
	}
	return nil
}
