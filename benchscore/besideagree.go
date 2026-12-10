// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type BesideOutcome string

const (
	BesideOutcomeUnknown BesideOutcome = ""

	BesideNotApplicable BesideOutcome = "not_applicable"

	BesideCauseDiffers BesideOutcome = "cause_differs"

	BesideNotStated BesideOutcome = "not_stated"

	BesideNotValid BesideOutcome = "not_valid"

	BesideDisagreed BesideOutcome = "disagreed"

	BesideKept BesideOutcome = "kept"
)

func AllBesideOutcomes() []BesideOutcome {
	return []BesideOutcome{BesideOutcomeUnknown, BesideNotApplicable, BesideCauseDiffers, BesideNotStated, BesideNotValid,
		BesideDisagreed, BesideKept}
}

func (o BesideOutcome) Describe() string {
	switch o {
	case BesideNotApplicable:
		return "the key has nothing this field states"
	case BesideCauseDiffers:
		return "a draft's cause is not the key's"
	case BesideNotStated:
		return "a draft states none"
	case BesideNotValid:
		return "a draft's value is not valid on the key"
	case BesideDisagreed:
		return "the drafts state values the grader reads apart"
	case BesideKept:
		return "the drafts agree; the key states it"
	default:
		return "the field was not read"
	}
}

type BesideAgreement struct {
	Chain       BesideOutcome `json:"chain"`
	FixTarget   BesideOutcome `json:"fix_target"`
	UpstreamFix BesideOutcome `json:"upstream_fix"`
}

func (a BesideAgreement) Check() error {
	for _, o := range []BesideOutcome{a.Chain, a.FixTarget, a.UpstreamFix} {
		if o == BesideOutcomeUnknown || !slices.Contains(AllBesideOutcomes(), o) {
			return fmt.Errorf("beside outcome %q is not one the roster names", clip(string(o), 64))
		}
	}
	return nil
}

func (k Key) WithoutBeside() Key {
	k.Chain, k.FixTarget, k.UpstreamFix = nil, nil, nil
	return k
}

const BesideRulesVersion = 14

func AgreeBeside(k, a, b Key, causesAgree bool) (Key, BesideAgreement, error) {
	out := k.WithoutBeside()
	fault := k.Kind.Axis() == AxisCause && IsFault(k.Mechanism)
	got := BesideAgreement{Chain: BesideNotApplicable, FixTarget: BesideNotApplicable, UpstreamFix: BesideNotApplicable}
	if !fault {
		return out, got, nil
	}
	v := BesideRulesVersion
	pids := pidsUnder(v, nil)
	sh := k.Shape()

	checks := FactChecks{Outcomes: map[string]RerunOutcome{}}
	for _, f := range k.Facts {
		checks.Outcomes[f.ID] = RerunReproduced
	}
	with := func(set func(*Key)) (Key, bool) {
		kx := out
		set(&kx)
		return kx, ValidateKey(kx) == nil
	}

	ka, va := with(func(x *Key) { x.Chain = a.Chain })
	kb, vb := with(func(x *Key) { x.Chain = b.Chain })
	switch {
	case !causesAgree:
		got.Chain = BesideCauseDiffers
	case len(a.Chain) == 0 || len(b.Chain) == 0:
		got.Chain = BesideNotStated
	case !va || !vb:
		got.Chain = BesideNotValid
	default:
		ab, err := chainDepth(v, ka, &Structured{Chain: stepsOf(sh, b.Chain)}, pids, checks)
		if err != nil {
			return k, got, err
		}
		ba, err := chainDepth(v, kb, &Structured{Chain: stepsOf(sh, a.Chain)}, pids, checks)
		if err != nil {
			return k, got, err
		}
		got.Chain = BesideDisagreed
		if ab.Matched == len(a.Chain) && ba.Matched == len(b.Chain) {
			got.Chain, out.Chain = BesideKept, slices.Clone(a.Chain)
		}
	}

	ta, tb := a.FixTarget, b.FixTarget
	switch {
	case !causesAgree:
		got.FixTarget = BesideCauseDiffers
	case ta == nil || tb == nil:
		got.FixTarget = BesideNotStated
	default:
		ka, va := with(func(x *Key) { x.FixTarget = ta })
		kb, vb := with(func(x *Key) { x.FixTarget = tb })
		if !va || !vb {
			got.FixTarget = BesideNotValid
			break
		}
		ab, err := fixTargetMatch(v, ka, &Structured{Fixes: []StructuredFix{{Target: targetOf(sh, *tb)}}}, pids, checks)
		if err != nil {
			return k, got, err
		}
		ba, err := fixTargetMatch(v, kb, &Structured{Fixes: []StructuredFix{{Target: targetOf(sh, *ta)}}}, pids, checks)
		if err != nil {
			return k, got, err
		}
		got.FixTarget = BesideDisagreed
		if ab == FixTargetMatched && ba == FixTargetMatched {
			t := *ta
			if tb.Before == "" || tb.After == "" {
				t.Before, t.After = "", ""
			}
			got.FixTarget, out.FixTarget = BesideKept, &t
		}
	}

	if k.Source == KeySourceUpstreamFix {
		_, va := with(func(x *Key) { x.UpstreamFix = a.UpstreamFix })
		_, vb := with(func(x *Key) { x.UpstreamFix = b.UpstreamFix })
		covers := func(x, y []UpstreamChange) bool {
			return !slices.ContainsFunc(x, func(u UpstreamChange) bool {
				return !slices.ContainsFunc(y, func(w UpstreamChange) bool { return sameUpstream(u, w) })
			})
		}
		switch {
		case len(a.UpstreamFix) == 0 || len(b.UpstreamFix) == 0:
			got.UpstreamFix = BesideNotStated
		case !va || !vb:
			got.UpstreamFix = BesideNotValid
		case covers(a.UpstreamFix, b.UpstreamFix) && covers(b.UpstreamFix, a.UpstreamFix):
			got.UpstreamFix, out.UpstreamFix = BesideKept, slices.Clone(a.UpstreamFix)
		default:
			got.UpstreamFix = BesideDisagreed
		}
	}
	if err := ValidateKey(out); err != nil {
		return k, got, fmt.Errorf("the key with the fields kept does not validate: %w", err)
	}
	return out, got, nil
}

func stepsOf(sh Shape, chain []ChainStep) []StructuredStep {
	out := make([]StructuredStep, len(chain))
	for i, s := range chain {
		out[i] = StructuredStep{Role: s.Role, Mechanism: s.Mechanism, Place: labelled(sh, s.Locus)}
	}
	return out
}

func targetOf(sh Shape, t FixTarget) *StructuredFixTarget {
	return &StructuredFixTarget{Kind: t.Kind, Place: labelled(sh, t.Locus), Before: t.Before, After: t.After}
}

func labelled(sh Shape, ref LocusRef) []PlaceLevel {
	names, _, _ := sh.coordinates(ref.Coordinates)
	out := make([]PlaceLevel, 0, len(ref.Coordinates))
	for i, v := range ref.Coordinates {
		level := ""
		if i < len(names) {
			level = names[i]
		}
		out = append(out, PlaceLevel{Level: level, Value: v})
	}
	return out
}

func CheckExtends(base, ext StoredKey) error {
	if len(base.Chain) > 0 || base.FixTarget != nil || len(base.UpstreamFix) > 0 {
		return errors.New("the key extended already states a chain, a fix target or an upstream fix")
	}
	if want := ComputeItemID(ext.ArtifactSHA256, ext.Key); ext.ItemID != want {
		return fmt.Errorf("the extended key's item id is %s, its fields hash to %s", ext.ItemID, want)
	}
	stripped := ext
	stripped.Key = ext.WithoutBeside()
	stripped.ItemID = base.ItemID
	a, errA := json.Marshal(base)
	b, errB := json.Marshal(stripped)
	if err := errors.Join(errA, errB); err != nil {
		return err
	}
	if !bytes.Equal(a, b) {
		return errors.New("the extended key changes a field other than its chain, fix target and upstream fix")
	}
	return nil
}
