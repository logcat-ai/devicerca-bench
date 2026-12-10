// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"net"
	"slices"
	"strings"
	"unicode"
)

func (p places) deviceMatched(v int, got []string, refs []candidate) bool {
	if v < pastMemberMatchFrom {
		r, _ := p.matchCanonical(got, refs)
		return r != RelationWrong
	}
	return slices.ContainsFunc(refs, func(r candidate) bool {
		return commonPrefix(p.fileAt(got, r, refs), r.coords) > 1
	})
}

func (sh Shape) memberHoldsNetwork(member string, seen []string) bool {
	s, err := sh.memberSurface(member)
	if err != nil {
		return false
	}
	spec := sh.spec(s)
	if !spec.OutsideInMixedBundle {
		return slices.Contains(seen, EndpointLevel)
	}
	return !slices.ContainsFunc(seen, func(l string) bool { return !spec.readsOnDevice(l) })
}

func (p places) aliasIdent(a, b ident) bool {
	if p.addresses && a.name != "" && b.name != "" {
		hostA, hostB := EndpointHost(a.name), EndpointHost(b.name)
		ipA, ipB := net.ParseIP(hostA), net.ParseIP(hostB)
		if ipA != nil && ipB != nil {
			return ipA.Equal(ipB) && (a.number == "" || b.number == "" || sameNumber(a.number, b.number))
		}
		formA, formB := aliasForm(a.name), aliasForm(b.name)
		switch {
		case formA == formB:
		case portOnly(a.name) && hostB != "", portOnly(b.name) && hostA != "":
			return false
		case ipA != nil && addressFragmentForm(b.name, formB), ipB != nil && addressFragmentForm(a.name, formA):
			return false
		}
	}
	return sameIdent(a, b)
}

func addressFragmentForm(name, f string) bool {
	s := strings.TrimSpace(name)
	if f == "" || len(strings.Trim(s, qualifiers)) == len(s) && !strings.ContainsAny(f, ".:") {
		return false
	}
	for g := range strings.FieldsFuncSeq(f, func(r rune) bool { return r == '.' || r == ':' }) {
		if !isDecimal(g) && (len(g) > 4 || !isLowerHex(g)) {
			return false
		}
	}
	return true
}

func statesPrefixedField(text, name string) bool {
	if !upperInitial(name) || !strings.ContainsFunc(name, unicode.IsLower) {
		return false
	}
	for i := 0; i+1+len(name) <= len(text); i++ {
		if c := text[i]; c != 'm' && c != 's' || letterOrDigit(lastRune(text[:i])) {
			continue
		}
		at, rest := text[i+1:i+1+len(name)], text[i+1+len(name):]
		if upperInitial(at) && strings.EqualFold(at, name) && !letterOrDigit(firstRune(rest)) {
			return true
		}
	}
	return false
}
