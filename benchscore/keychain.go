// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const MaxChainSteps = 8

type ChainRole string

const (
	ChainRoleUnknown   ChainRole = ""
	ChainRoleSymptom   ChainRole = "symptom"
	ChainRoleProximate ChainRole = "proximate"
	ChainRoleRoot      ChainRole = "root"
)

func AllChainRoles() []ChainRole {
	return []ChainRole{ChainRoleUnknown, ChainRoleSymptom, ChainRoleProximate, ChainRoleRoot}
}

type ChangeKind string

const (
	ChangeKindUnknown     ChangeKind = ""
	ChangeKindCodeChange  ChangeKind = "code_change"
	ChangeKindConfigValue ChangeKind = "config_value"
	ChangeKindResource    ChangeKind = "resource"
	ChangeKindDependency  ChangeKind = "dependency"
	ChangeKindOther       ChangeKind = "other"
)

func AllChangeKinds() []ChangeKind {
	return []ChangeKind{ChangeKindUnknown, ChangeKindCodeChange, ChangeKindConfigValue, ChangeKindResource, ChangeKindDependency, ChangeKindOther}
}

type ChainStep struct {
	Role      ChainRole `json:"role"`
	Mechanism Mechanism `json:"mechanism,omitempty"`
	Locus     LocusRef  `json:"locus"`
}

type FixTarget struct {
	Kind   ChangeKind `json:"kind"`
	Locus  LocusRef   `json:"locus"`
	Before string     `json:"before,omitempty"`
	After  string     `json:"after,omitempty"`
}

func (k Key) validateChain(shape Shape) error {
	if len(k.Chain) == 0 {
		return nil
	}
	if len(k.Chain) > MaxChainSteps {
		return fmt.Errorf("chain has %d steps, limit %d", len(k.Chain), MaxChainSteps)
	}
	if k.Kind.Axis() != AxisCause || !IsFault(k.Mechanism) {
		return fmt.Errorf("a %s key with mechanism %s has no fault to chain", k.Kind, k.Mechanism)
	}
	last := len(k.Chain) - 1
	for i, s := range k.Chain {
		field := fmt.Sprintf("chain[%d]", i)
		switch {
		case s.Role == ChainRoleUnknown || !slices.Contains(AllChainRoles(), s.Role):
			return fmt.Errorf("%s role %q is not one of symptom, proximate, root", field, clip(string(s.Role), 64))
		case s.Role == ChainRoleRoot && i != last:
			return fmt.Errorf("%s is a root before the chain's end; the root is its last step", field)
		case i == last && s.Role != ChainRoleRoot:
			return fmt.Errorf("%s ends the chain as a %s; a chain ends at its root", field, s.Role)
		case s.Role == ChainRoleSymptom && i != 0:
			return fmt.Errorf("%s is a symptom after the chain's start; the symptom is its first step", field)
		case s.Mechanism == "" && s.Role != ChainRoleSymptom:
			return fmt.Errorf("%s is a %s naming no mechanism", field, s.Role)
		case s.Mechanism != "" && !ValidMechanism(s.Mechanism):
			return fmt.Errorf("%s mechanism %q is not in the closed vocabulary", field, clip(string(s.Mechanism), 64))
		}
		if err := shape.checkRef(field+" locus", s.Locus); err != nil {
			return err
		}
	}
	if root := k.Chain[last].Mechanism; root != k.Mechanism && !slices.Contains(k.MechanismAlternates, root) {
		return fmt.Errorf("chain's root names %s, neither the key's mechanism %s nor one of its alternates", root, k.Mechanism)
	}
	return nil
}

func (k Key) validateFixTarget(shape Shape) error {
	t := k.FixTarget
	switch {
	case t == nil:
		return nil
	case k.Kind.Axis() != AxisCause || !IsFault(k.Mechanism):
		return fmt.Errorf("a %s key with mechanism %s has no fault for a fix target to remove", k.Kind, k.Mechanism)
	case t.Kind == ChangeKindUnknown || !slices.Contains(AllChangeKinds(), t.Kind):
		return fmt.Errorf("fix_target kind %q is not one of the change kinds", clip(string(t.Kind), 64))
	case len(t.Before) > MaxNoteBytes || len(t.After) > MaxNoteBytes:
		return fmt.Errorf("fix_target before or after is over %d bytes", MaxNoteBytes)
	case (t.Before == "") != (t.After == ""):
		return errors.New("fix_target states a before without an after, or an after without a before")
	}
	return shape.checkRef("fix_target locus", t.Locus)
}

var (
	keyCommit = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
	keyChange = regexp.MustCompile(`^[0-9]{1,12}$`)
)

func IsCommitID(s string) bool { return keyCommit.MatchString(s) }

func (k Key) validateUpstreamFix() error {
	if len(k.UpstreamFix) == 0 {
		return nil
	}
	if k.Source != KeySourceUpstreamFix {
		return fmt.Errorf("upstream_fix names an upstream fix on a key sourced %s", k.Source)
	}
	if len(k.UpstreamFix) > MaxUpstreamPerFix {
		return fmt.Errorf("upstream_fix names %d changes, limit %d", len(k.UpstreamFix), MaxUpstreamPerFix)
	}
	for i, u := range k.UpstreamFix {
		field := fmt.Sprintf("upstream_fix[%d]", i)
		switch {
		case !keyUpstreamRef(u):
			return fmt.Errorf("%s is not a %s as a key writes one (a commit in lower-case hex of 7 to 64 digits, a change by its number, a link over http or https)", field, clip(string(u.Kind), 64))
		case len(u.Codebase) > MaxCitationRefBytes:
			return fmt.Errorf("%s codebase is over %d bytes", field, MaxCitationRefBytes)
		case slices.Index(k.UpstreamFix, u) < i:
			return fmt.Errorf("%s repeats an earlier one", field)
		}
	}
	return nil
}

func keyUpstreamRef(u UpstreamChange) bool {
	switch u.Kind {
	case UpstreamKindCommit:
		return IsCommitID(u.Ref)
	case UpstreamKindChangeNumber:
		return keyChange.MatchString(u.Ref)
	case UpstreamKindURL:
		return len(u.Ref) <= MaxCitationRefBytes && (strings.HasPrefix(u.Ref, "https://") || strings.HasPrefix(u.Ref, "http://")) &&
			!strings.ContainsAny(u.Ref, " \t\r\n")
	default:
		return false
	}
}

func (sh Shape) checkRef(field string, ref LocusRef) error {
	if len(ref.Coordinates) == 0 {
		return errors.New(field + " names no coordinates")
	}
	if err := sh.validateLocus(field, ref.Coordinates); err != nil {
		return err
	}
	if err := checkOutside(field, ref); err != nil {
		return err
	}
	if err := sh.validateSpellings(field, ref); err != nil {
		return err
	}
	if len(ref.Note) > MaxNoteBytes {
		return fmt.Errorf("%s note is %d bytes, limit %d", field, len(ref.Note), MaxNoteBytes)
	}
	return nil
}
