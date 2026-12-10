// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcascore"
)

const usage = "usage: devicerca-bench validate -reports <dir>\n" +
	"       devicerca-bench grade -items <dir> -reports <dir> -out <new dir> [-config-verdicts <file>]"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	switch args[0] {
	case "validate":
		return validate(args[1:], stdout, stderr)
	case "grade":
		return grade(args[1:], stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return 2
}

func validate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("reports", "", "the folder of <item id>.rca.json reports")
	if err := fs.Parse(args); err != nil || *dir == "" || fs.NArg() != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	reports, other, err := rcascore.ReportEntries(*dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	invalid := 0
	for _, item := range slices.Sorted(maps.Keys(reports)) {
		level, why := check(reports[item])
		if why != "" {
			invalid++
			fmt.Fprintln(stdout, rcascore.InvalidLine(item, why))
			continue
		}
		fmt.Fprintf(stdout, "valid %s level=%s\n", rcascore.ShownName(item+rcascore.ReportSuffix), level)
	}
	for _, name := range other {
		fmt.Fprintf(stdout, "other %s\n", rcascore.ShownName(name))
	}
	fmt.Fprintf(stdout, "reports=%d valid=%d invalid=%d other_files=%d\n", len(reports), len(reports)-invalid, invalid, len(other))
	if invalid > 0 || len(other) > 0 {
		return 1
	}
	return 0
}

func check(path string) (level, why string) {
	doc, end, refused, err := rcascore.ReadAnswer(path, "")
	switch {
	case err != nil:
		return "", err.Error()
	case end == benchscore.NoAnswerContractRefused:
		return "", refused
	}
	return doc.Level().String(), ""
}
