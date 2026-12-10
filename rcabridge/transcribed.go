// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package rcabridge

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	"github.com/logcat-ai/devicerca-bench/benchscore"
	"github.com/logcat-ai/devicerca-bench/rcacontract"
)

func RepairedMemberPaths(data []byte, names []string) ([]byte, int, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var doc map[string]any
	if dec.Decode(&doc) != nil {
		return data, 0, nil
	}
	level := benchscore.MemberLevel
	if v, _ := doc["spec_version"].(string); rcacontract.ReadsAs07(v) {

		var l rcacontract.LocusLevel
		_ = l.UnmarshalText([]byte(benchscore.MemberLevel))
		level = rcacontract.LocusLevel07(l).String()
	}
	repaired := 0
	fix := func(locus any) {
		steps, _ := locus.([]any)
		for _, step := range steps {
			s, _ := step.(map[string]any)
			v, isName := s["value"].(string)
			if s["level"] != level || !isName || slices.Contains(names, v) {
				continue
			}
			if name, ok := uniqueMemberPathOrSuffix(v, names); ok {
				s["value"] = name
				repaired++
			}
		}
	}
	each := func(list any, visit func(map[string]any)) {
		items, _ := list.([]any)
		for _, item := range items {
			if m, ok := item.(map[string]any); ok {
				visit(m)
			}
		}
	}
	if c, ok := doc["conclusion"].(map[string]any); ok {
		fix(c["locus"])
		fix(c["reported_at"])
		each(c["chain"], func(s map[string]any) { fix(s["locus"]) })
	}
	each(doc["candidates"], func(c map[string]any) { fix(c["locus"]) })
	each(doc["findings"], func(f map[string]any) { fix(f["locus"]) })
	each(doc["fixes"], func(f map[string]any) {
		if target, ok := f["target"].(map[string]any); ok {
			fix(target["locus"])
		}
	})
	if repaired == 0 {
		return data, 0, nil
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(doc); err != nil {
		return data, 0, err
	}
	return out.Bytes(), repaired, nil
}

const minAbbrevMemberStem = 6

func uniqueMemberPathOrSuffix(v string, names []string) (string, bool) {
	var hits []string
	for _, n := range names {
		if n != "" && strings.HasSuffix(v, "/"+n) && !slices.Contains(hits, n) {
			hits = append(hits, n)
		}
	}
	if len(hits) == 1 {
		return hits[0], true
	}
	if len(hits) > 1 {
		return "", false
	}
	suf, hadEllipsis := v, false
	if s, ok := strings.CutPrefix(suf, "…"); ok {
		suf, hadEllipsis = s, true
	} else if s, ok := strings.CutPrefix(suf, "..."); ok {
		suf, hadEllipsis = s, true
	}

	hasLeadingSep := hadEllipsis && (strings.HasPrefix(suf, "-") || strings.HasPrefix(suf, "_"))
	stemStart := 0
	if hasLeadingSep {
		stemStart = 1
	}
	dot := strings.IndexByte(suf, '.')
	if strings.ContainsRune(suf, '/') || dot-stemStart < minAbbrevMemberStem || dot >= len(suf)-1 {
		return "", false
	}
	for _, n := range names {
		if len(n) <= len(suf) || !strings.HasSuffix(n, suf) {
			continue
		}
		if !hasLeadingSep {
			prev := n[len(n)-len(suf)-1]
			if prev != '-' && prev != '_' && prev != '/' {
				continue
			}
		}
		if !slices.Contains(hits, n) {
			hits = append(hits, n)
		}
	}
	if len(hits) == 1 {
		return hits[0], true
	}
	return "", false
}
