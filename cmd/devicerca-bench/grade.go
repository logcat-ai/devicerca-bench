// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcascore"
)

func grade(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("grade", flag.ContinueOnError)
	fs.SetOutput(stderr)
	items := fs.String("items", "", "the folder of items, one directory each")
	reports := fs.String("reports", "", "the folder of <item>.rca.json reports")
	out := fs.String("out", "", "the new or empty folder to write the scores to")
	verdictsPath := fs.String("config-verdicts", "", "the configuration equivalence verdicts a configuration item's report is read with")
	if err := fs.Parse(args); err != nil || *items == "" || *reports == "" || *out == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	var verdicts *benchscore.ConfigVerdicts
	if *verdictsPath != "" {
		var err error
		if verdicts, err = benchscore.ReadConfigVerdicts(*verdictsPath); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	g, err := rcascore.GradeFolder(*items, *reports, verdicts)
	if err == nil {
		err = g.WriteScores(*out)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	for _, l := range g.Lines() {
		fmt.Fprintln(stdout, l)
	}
	return 0
}
