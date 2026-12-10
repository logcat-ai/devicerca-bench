// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcabridge

import (
	"fmt"
	"strings"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

type dialect struct {
	path func(string) string

	kind     func(rcacontract.IDKind) rcacontract.IDKind
	describe func(rcacontract.Level) string
	test     benchscore.TestShapeWords

	member, lookups, looks, stops, ask string

	stop func(doc rcacontract.Document, c rcacontract.Coverage, i, j int) string

	pinned func(site) bool
}

func article(noun string) string {
	if strings.ContainsRune("aeiou", rune(noun[0])) {
		return "an " + noun
	}
	return "a " + noun
}

var dialect06 = dialect{
	path:     func(p string) string { return p },
	kind:     func(k rcacontract.IDKind) rcacontract.IDKind { return k },
	describe: rcacontract.Level.Describe,
	test:     benchscore.TestShapeWords06,
	member:   "member", lookups: "looks", looks: "absences and test looks", stops: "coverage stops", ask: "ask",
	stop: func(_ rcacontract.Document, _ rcacontract.Coverage, i, j int) string {
		return fmt.Sprintf("coverage[%d].stops[%d]", i, j)
	},
	pinned: func(site) bool { return false },
}

var fields07 = map[string]string{
	"member": "artifact", "members": "artifacts", "between": "evaluates", "results": "outcomes", "look": "query",
	"ask": "subquestion", "asks": "subquestions", "member_hypotheses": "artifact_hypotheses",
}

func path07(p string) string {
	var b strings.Builder
	start := -1
	flush := func(end int) {
		if start >= 0 {
			name := p[start:end]
			if to, ok := fields07[name]; ok {
				name = to
			}
			b.WriteString(name)
			start = -1
		}
	}
	for i, r := range p {
		if r == '_' || r >= 'a' && r <= 'z' {
			if start < 0 {
				start = i
			}
			continue
		}
		flush(i)
		b.WriteRune(r)
	}
	flush(len(p))
	return b.String()
}

var dialect07 = dialect{
	path: path07,
	kind: func(k rcacontract.IDKind) rcacontract.IDKind {
		switch k {
		case rcacontract.IDMember:
			return rcacontract.IDArtifact
		case rcacontract.IDAsk:
			return rcacontract.IDSubquestion
		}
		return k
	},
	describe: rcacontract.Level.Describe07,
	test:     benchscore.TestShapeWords{Judges: "evaluates", NotJudged: "the test does not evaluate", Results: "outcomes"},
	member:   "artifact", lookups: "queries", looks: "absences and test queries", stops: "unexamined entries", ask: "subquestion",
	stop: func(doc rcacontract.Document, c rcacontract.Coverage, _, j int) string {
		for k, m := range doc.Members {
			if m.ID == c.Member {
				return fmt.Sprintf("artifacts[%d].coverage.unexamined[%d]", k, j)
			}
		}
		return fmt.Sprintf("artifacts.coverage.unexamined[%d]", j)
	},
	pinned: func(s site) bool { return s.field == "tested_by" || strings.HasSuffix(s.at, ".ruled_out") },
}
