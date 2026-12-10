package rcacontract

import "testing"

// Every lack the answers make, and no other, is a lack of the answers.
func TestALackOfTheAnswersIsKnownByItsPath(t *testing.T) {
	d := Document{Question: &Question{Asks: []Ask{{ID: "a1", Text: "How many?"}, {ID: "a2", Text: "Which?"}}},
		Answers: []Answer{{Ask: "a1", State: AnswerStated, Value: " "}, {Ask: "x"}}}
	answers, other := 0, 0
	for _, l := range d.Lacks(LevelAnswer) {
		if l.OfAnswers() {
			answers++
		} else {
			other++
		}
	}
	// a2 unanswered, x of no state, a1 stated with no value; the conclusion's state and the
	// candidates are the other two.
	if answers != 3 || other != 2 {
		t.Errorf("%d lacks of the answers and %d others, want 3 and 2: %+v", answers, other, d.Lacks(LevelAnswer))
	}
}
