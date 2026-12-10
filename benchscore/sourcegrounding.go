// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"encoding/json"
	"fmt"
)

type SourceGrounding string

const (
	GroundingOff SourceGrounding = ""
	GroundingOn  SourceGrounding = "on"
)

func AllSourceGroundings() []SourceGrounding { return []SourceGrounding{GroundingOff, GroundingOn} }

func (g SourceGrounding) String() string {
	switch g {
	case GroundingOff:
		return "off"
	case GroundingOn:
		return "on"
	default:
		return fmt.Sprintf("unrecognised(%q)", clip(string(g), 32))
	}
}

func (g *SourceGrounding) Set(s string) error {
	switch s {
	case "off":
		*g = GroundingOff
	case "on":
		*g = GroundingOn
	default:
		return fmt.Errorf("source grounding %q is neither on nor off", clip(s, 32))
	}
	return nil
}

func (g *SourceGrounding) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s == "" {
		*g = GroundingOff
		return nil
	}
	return g.Set(s)
}
