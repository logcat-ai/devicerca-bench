// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const EndpointLevel = "endpoint"

func outsideMark(level string) string { return markPrefix + level + "⟩" }

const outsideCoordinate = "outside"

var outsideLevelList, outsideByMark, outsideSpecs = func() ([]string, map[string]string, map[string]SurfaceSpec) {
	var levels []string
	for _, spec := range surfaces {
		for _, l := range spec.Outside {
			if !slices.Contains(levels, l) {
				levels = append(levels, l)
			}
		}
	}
	slices.Sort(levels)
	marks, specs := map[string]string{}, map[string]SurfaceSpec{}
	for _, l := range levels {
		marks[outsideMark(l)] = l
		spec := SurfaceSpec{Locus: []string{l}}
		for _, s := range surfaces {
			if slices.Contains(s.FoldCase, l) {
				spec.FoldCase = []string{l}
			}
		}
		specs[l] = spec
	}
	return levels, marks, specs
}()

const markPrefix = "⟨"

func isOutsideMark(c string) bool { return strings.HasPrefix(c, markPrefix) && outsideByMark[c] != "" }

func ReservedMark(v string) bool { return isOutsideMark(v) }

func outsideLevelOf(coords []string) string {
	if len(coords) == 0 || !strings.HasPrefix(coords[0], markPrefix) {
		return ""
	}
	return outsideByMark[coords[0]]
}

func OutsidePlace(level, value string) LocusRef {
	return LocusRef{Coordinates: []string{outsideMark(level), value}}
}

func UnnamedOutsidePlace(level string) LocusRef {
	return LocusRef{Coordinates: []string{outsideMark(level)}}
}

func (r LocusRef) OutsideLevel() string { return outsideLevelOf(r.Coordinates) }

func (r LocusRef) UnnamedOutside() bool { return len(r.Coordinates) == 1 && r.OutsideLevel() != "" }

func (r LocusRef) StatedCoordinates() []string {
	if r.OutsideLevel() != "" {
		return r.Coordinates[1:]
	}
	return r.Coordinates
}

func (r LocusRef) StatedSpellings() [][]string {
	if r.OutsideLevel() == "" {
		return r.Spellings
	}
	if len(r.Spellings) > 1 {
		return r.Spellings[1:]
	}
	return nil
}

func (r LocusRef) RawIndex(i int) int { return i + len(r.Coordinates) - len(r.StatedCoordinates()) }

func (spec SurfaceSpec) readsOutside(level string) bool { return slices.Contains(spec.Outside, level) }

func (spec SurfaceSpec) readsOnDevice(level string) bool { return slices.Contains(spec.Locus, level) }

func (sh Shape) readsOutside(level string) bool {
	if !sh.IsBundle() {
		return surfaces[sh.Surface].readsOutside(level)
	}
	return slices.ContainsFunc(sh.Members, func(m Member) bool { return surfaces[m.Surface].readsOutside(level) })
}

func (k Key) outsideLevel() string {
	for _, r := range k.everyPlace() {
		if level := r.OutsideLevel(); level != "" {
			return level
		}
	}
	return ""
}

func (c acceptedCause) placedOutside() bool { return c.repaired.OutsideLevel() != "" }

func (c acceptedCause) besideRefs() []LocusRef {
	if c.placedOutside() {
		return nil
	}
	return append([]LocusRef{c.reported}, c.adjacent...)
}

func checkBesideOutside(prefix string, repaired, reported LocusRef, adjacent []LocusRef) error {
	if level := reported.OutsideLevel(); level != "" {
		return fmt.Errorf("%sreported is outside the device at %s, where nothing is adjacent: an outside place is only a cause's own", prefix, level)
	}
	for i, a := range adjacent {
		if level := a.OutsideLevel(); level != "" {
			return fmt.Errorf("%sadjacent[%d] is outside the device at %s, where nothing is adjacent: only the place itself matches", prefix, i, level)
		}
	}
	level := repaired.OutsideLevel()
	switch {
	case level == "":
		return nil
	case len(adjacent) > 0:
		return fmt.Errorf("%sadjacent[0] sits beside a cause outside the device at %s, which is placed there alone", prefix, level)
	case reported.Role != PlaceRoleUnknown:
		return fmt.Errorf("%sreported carries role %q beside a cause outside the device at %s, which credits no place beside it", prefix, reported.Role, level)
	}
	return nil
}

func checkOutside(field string, ref LocusRef) error {
	level := ref.OutsideLevel()
	if level == "" {
		return nil
	}
	values := ref.StatedCoordinates()
	switch {
	case len(values) > 1:
		return fmt.Errorf("%s places it outside the device at %s, which takes one value or none", field, level)
	case len(values) == 0 && len(ref.Spellings) > 0:
		return fmt.Errorf("%s places it outside the device at %s naming no value, so it has no spelling", field, level)
	}
	if level != EndpointLevel {
		return nil
	}
	if sp := ref.StatedSpellings(); len(sp) > 0 {
		values = append(slices.Clone(values), sp[0]...)
	}
	for _, v := range values {
		if v == "" || EndpointHost(v) != v {
			return fmt.Errorf("%s endpoint %q is not a host as a key writes one: lower case, no scheme, port or path, an IP address in its canonical form", field, clip(v, 64))
		}
		if !EndpointFilable(v) {
			return fmt.Errorf("%s endpoint %q is a host no report can file: an IP address, localhost, or a dotted name whose last label starts with a letter and is two characters or more", field, clip(v, 64))
		}
	}
	return nil
}

func EndpointHost(v string) string {
	h := strings.Trim(strings.TrimSpace(v), "`'\"")
	switch {
	case strings.Contains(h, "://"):
		u, err := url.Parse(h)
		if err != nil || u.Host == "" {
			return ""
		}
		if p := u.Port(); p != "" && !validPort(p) {
			return ""
		}
		h = u.Hostname()
	case strings.HasPrefix(h, "[") && strings.HasSuffix(h, "]"):
		h = h[1 : len(h)-1]
	default:
		if host, port, err := net.SplitHostPort(h); err == nil {
			if !validPort(port) {
				return ""
			}
			h = host
		}
	}
	h = strings.TrimSuffix(strings.ToLower(h), ".")
	if ip := net.ParseIP(h); ip != nil {
		return ip.String()
	}
	if !hostName(h) {
		return ""
	}
	return h
}

func validPort(p string) bool {
	n, err := strconv.Atoi(p)
	return err == nil && n >= 1 && n <= 65535 && strconv.Itoa(n) == p
}

func portOnly(name string) bool {
	host, port, err := net.SplitHostPort(strings.TrimSpace(name))
	return err == nil && host == "" && validPort(port)
}

func EndpointFilable(h string) bool {
	if len(h) < 3 {
		return false
	}
	if net.ParseIP(h) != nil || h == "localhost" {
		return true
	}
	i := strings.LastIndexByte(h, '.')
	if i < 0 || !hostName(h) {
		return false
	}
	last := h[i+1:]
	return len(last) >= 2 && last[0] >= 'a' && last[0] <= 'z' && !strings.Contains(last, "_")
}

func hostName(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	for label := range strings.SplitSeq(h, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				return false
			}
		}
	}
	return true
}

type locusRefWire struct {
	Levels []string `json:"levels,omitempty"`
	plainLocusRef
}

type plainLocusRef LocusRef

func (r LocusRef) MarshalJSON() ([]byte, error) {
	level := r.OutsideLevel()
	if level == "" {
		return json.Marshal(plainLocusRef(r))
	}
	w := locusRefWire{Levels: []string{level}, plainLocusRef: plainLocusRef(r)}
	w.Coordinates, w.Spellings = r.StatedCoordinates(), r.StatedSpellings()
	return json.Marshal(w)
}

func (r *LocusRef) UnmarshalJSON(b []byte) error {
	if string(bytes.TrimSpace(b)) == "null" {
		return nil
	}
	var w locusRefWire
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return err
	}
	if i := slices.IndexFunc(w.Coordinates, isOutsideMark); i >= 0 {
		return fmt.Errorf("coordinate %q is reserved; state an outside place's level in levels", clip(w.Coordinates[i], 64))
	}
	*r = LocusRef(w.plainLocusRef)
	if len(w.Levels) == 0 {
		return nil
	}
	if len(w.Levels) != 1 || !slices.Contains(outsideLevelList, w.Levels[0]) {
		return fmt.Errorf("levels %q: a place states its level only outside the device, as one of %v", w.Levels, outsideLevelList)
	}
	if len(w.Coordinates) > 1 {
		return errors.New("levels and coordinates are index-aligned: an outside place names one level and at most its one value")
	}
	r.Coordinates = append([]string{outsideMark(w.Levels[0])}, w.Coordinates...)
	if len(w.Spellings) > 0 {
		r.Spellings = append([][]string{nil}, w.Spellings...)
	}
	return nil
}

func (k Key) PlaceLevels(ref LocusRef) (levels, values []string) {
	if level := ref.OutsideLevel(); level != "" {
		return []string{level}, ref.StatedCoordinates()
	}
	names, _, err := k.Shape().coordinates(ref.Coordinates)
	if err != nil {
		names = nil
	}
	levels = make([]string, len(ref.Coordinates))
	for i := range levels {
		if i < len(names) {
			levels[i] = names[i]
		}
	}
	return levels, ref.Coordinates
}

func (k Key) PlaceText(ref LocusRef) string {
	_, values := k.PlaceLevels(ref)
	return strings.Join(values, " › ")
}
