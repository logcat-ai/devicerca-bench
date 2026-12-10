// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
)

type PathPlace struct {
	From string `json:"from"`

	FirstHop string `json:"first_hop"`

	To []string `json:"to"`

	Name string `json:"name,omitempty"`

	Note string `json:"note,omitempty"`
}

const MaxPathDestinations = 3

var PathPlaceRule = fmt.Sprintf("`path_place` belongs only to a %s key whose cause is a fault graded on its mechanism, never a multi-part one; "+
	"`from`, `first_hop` and each of `to` (1 to %d, sorted, distinct) are IP address literals, all distinct; `first_hop` is the first "+
	"coordinate of `repaired`; `name`, where given, is a DNS name.", SurfacePacketCapture, MaxPathDestinations)

var dnsNameRE = regexp.MustCompile(`^([A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*$`)

func (k Key) validatePathPlace() error {
	p := k.PathPlace
	if p == nil {
		return nil
	}
	switch {
	case k.Surface != SurfacePacketCapture:
		return fmt.Errorf("path_place belongs to a %s key, not %s", SurfacePacketCapture, k.Surface)
	case !k.Kind.GradesMechanism() || !IsFault(k.Mechanism) || k.MultiPart:
		return errors.New("path_place belongs to a key whose cause is a fault graded on its mechanism, not a multi-part one")
	case len(p.To) == 0 || len(p.To) > MaxPathDestinations:
		return fmt.Errorf("path_place names %d destinations, want 1 to %d", len(p.To), MaxPathDestinations)
	case !slices.IsSorted(p.To):
		return errors.New("path_place lists its destinations unsorted")
	case len(p.Note) > MaxNoteBytes:
		return fmt.Errorf("path_place note is %d bytes, limit %d", len(p.Note), MaxNoteBytes)
	case p.Name != "" && (len(p.Name) > 253 || !dnsNameRE.MatchString(p.Name)):
		return fmt.Errorf("path_place name %q is not a DNS name", p.Name)
	case len(k.Repaired.Coordinates) == 0 || k.Repaired.Coordinates[0] != p.FirstHop:
		return fmt.Errorf("path_place's first hop %q is not the first coordinate of repaired", p.FirstHop)
	}
	seen := map[netip.Addr]string{}
	for _, a := range append([]string{p.From, p.FirstHop}, p.To...) {
		ip, err := netip.ParseAddr(a)
		if err != nil {
			return fmt.Errorf("path_place address %q is not an IP address literal", a)
		}
		if other, dup := seen[ip]; dup {
			return fmt.Errorf("path_place names %s twice (%q, %q)", ip, other, a)
		}
		seen[ip] = a
	}
	return nil
}
