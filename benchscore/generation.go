// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

type Generation struct {
	Split    Split    `json:"split"`
	Salience Salience `json:"salience"`
}

type Split string

const (
	SplitUnknown Split = ""
	SplitDev     Split = "dev"
	SplitTest    Split = "test"
)

func AllSplits() []Split { return []Split{SplitUnknown, SplitDev, SplitTest} }

func (k LoadedKey) RecordedSplit() Split {
	if k.Generation == nil {
		return SplitUnknown
	}
	return k.Generation.Split
}

type Salience string

const (
	SalienceUnknown    Salience = ""
	SalienceEasy       Salience = "easy"
	SalienceHard       Salience = "hard"
	SalienceUnmeasured Salience = "unmeasured"
)

func AllSaliences() []Salience {
	return []Salience{SalienceUnknown, SalienceEasy, SalienceHard, SalienceUnmeasured}
}

func (g Generation) validate() error {
	if err := oneOf("generation split", g.Split, AllSplits(), "a generated key's generation names its split"); err != nil {
		return err
	}
	return oneOf("generation salience", g.Salience, AllSaliences(), "a generated key's generation names its salience")
}
