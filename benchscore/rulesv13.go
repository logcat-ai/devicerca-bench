// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"unicode"
)

func skipsFinest(ref []string, stated map[int]statedLevel) bool {
	if _, ok := stated[len(ref)-1]; ok || len(ref) == 0 {
		return false
	}
	for j := range stated {
		if j >= len(ref) {
			return true
		}
	}
	return false
}

func (p places) foreignFile(spec SurfaceSpec, s statedLevel) bool {
	return spec.FileIsCapture && !p.shape.IsBundle() && !fileName.MatchString(cmp.Or(s.bare, s.value))
}

func (p places) namedAlike(refs [][]string, prefix []string, stated map[int]statedLevel) (string, bool) {
	i := len(prefix)
	s, ok := stated[i-1]
	if i == 0 || !ok {
		return "", false
	}
	if spec, level, ok := p.shape.levelAt(prefix, i-1); !ok || !slices.Contains(spec.NamesNext, level) {
		return "", false
	}
	v := p.resolveLevel(prefix, s)
	held := slices.ContainsFunc(refs, func(ref []string) bool {
		return len(ref) > i && commonPrefix(ref, prefix) == i && ref[i] == v
	})
	return v, held
}

func (p places) installPath(prefix []string, v, to string) bool {
	if !strings.HasPrefix(v, "/") || strings.ContainsFunc(v, unicode.IsSpace) {
		return false
	}
	last := aliasForm(v[strings.LastIndex(v, "/")+1:])
	if last == "" {
		return false
	}
	named := false
	for _, sp := range p.spellingsOf(prefix, to) {
		if strings.ContainsAny(sp, `/\`) {
			return false
		}
		named = named || last == aliasForm(identOf(sp).name)
	}
	return named
}

func (sc ItemScore) MarshalJSON() ([]byte, error) {
	type plain ItemScore
	if !sc.NoVerdict {
		return json.Marshal(plain(sc))
	}
	return json.Marshal(struct {
		plain
		Correct *bool `json:"correct,omitempty"`
	}{plain: plain(sc)})
}
