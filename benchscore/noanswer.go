// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import "slices"

type NoAnswerEnd string

const (
	NoAnswerEndUnknown NoAnswerEnd = ""

	NoAnswerTimedOut NoAnswerEnd = "timed_out"

	NoAnswerOverOutput NoAnswerEnd = "output_over_budget"

	NoAnswerEndedWithout NoAnswerEnd = "ended_without_report"

	NoAnswerUngradable NoAnswerEnd = "report_ungradable"

	NoAnswerNoContract NoAnswerEnd = "no_contract"

	NoAnswerContractRefused NoAnswerEnd = "contract_refused"

	NoAnswerConclusionUnreadable NoAnswerEnd = "conclusion_unreadable"
)

func AllNoAnswerEnds() []NoAnswerEnd {
	return []NoAnswerEnd{NoAnswerEndUnknown, NoAnswerTimedOut, NoAnswerOverOutput, NoAnswerEndedWithout, NoAnswerUngradable,
		NoAnswerNoContract, NoAnswerContractRefused, NoAnswerConclusionUnreadable}
}

func ValidNoAnswerEnd(e NoAnswerEnd) bool { return slices.Contains(AllNoAnswerEnds(), e) }

func (e NoAnswerEnd) Describe() string {
	switch e {
	case NoAnswerTimedOut:
		return "stopped at its time limit"
	case NoAnswerOverOutput:
		return "stopped for its output: past what a run may write, or left beyond reading"
	case NoAnswerEndedWithout:
		return "ended with no report"
	case NoAnswerUngradable:
		return "left a report no grader reads"
	case NoAnswerNoContract:
		return "left no report contract document"
	case NoAnswerContractRefused:
		return "left a report contract document the grader refuses"
	case NoAnswerConclusionUnreadable:
		return "stated its conclusion in a word the grader does not know"
	case NoAnswerEndUnknown:
		return "ended with no answer, how not recorded"
	default:
		return "ended in an unrecognised way"
	}
}

func (e NoAnswerEnd) String() string {
	if e == NoAnswerEndUnknown {
		return "unknown"
	}
	return string(e)
}
