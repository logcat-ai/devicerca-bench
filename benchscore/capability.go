// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Capability string

const (
	CapabilityUnstated Capability = ""

	CapabilityLogOnly Capability = "log_only"

	CapabilitySource Capability = "source"

	CapabilityCDD Capability = "cdd"

	CapabilityStandard Capability = "standard"

	CapabilityDecoder Capability = "decoder"

	CapabilityScale Capability = "scale"

	CapabilityMultiArtifact Capability = "multi_artifact"
)

func AllCapabilities() []Capability {
	return []Capability{CapabilityUnstated, CapabilityLogOnly, CapabilitySource, CapabilityCDD, CapabilityStandard,
		CapabilityDecoder, CapabilityScale, CapabilityMultiArtifact}
}

func (c Capability) Reach() bool {
	return c == CapabilityDecoder || c == CapabilityScale || c == CapabilityMultiArtifact
}

func (c Capability) Meaning() string {
	switch c {
	case CapabilityLogOnly:
		return "the capture alone."
	case CapabilitySource:
		return "source code the device's release ran, from the capture's evidence."
	case CapabilityCDD:
		return "the platform's compatibility definition, from the capture's evidence."
	case CapabilityStandard:
		return "a published standard's rule, from the capture's evidence."
	case CapabilityDecoder:
		return "a decoder for a binary or vendor format general tools cannot read."
	case CapabilityScale:
		return "an index: the capture is too large to read whole."
	case CapabilityMultiArtifact:
		return "a join across two or more captures."
	default:
		return ""
	}
}

type Capabilities []Capability

func NewCapabilities(cs ...Capability) (Capabilities, error) {
	out := Capabilities(slices.Clone(cs))
	slices.SortFunc(out, func(a, b Capability) int { return capabilityRank(a) - capabilityRank(b) })
	out = slices.Compact(out)
	if err := out.Validate(); err != nil {
		return nil, err
	}
	return out, nil
}

func capabilityRank(c Capability) int { return slices.Index(AllCapabilities(), c) }

func (cs Capabilities) Validate() error {
	for i, c := range cs {
		if c == CapabilityUnstated || capabilityRank(c) < 0 {
			return fmt.Errorf("capability %q is not one of %v", clip(string(c), 64), AllCapabilities()[1:])
		}
		if i > 0 && capabilityRank(cs[i-1]) >= capabilityRank(c) {
			return fmt.Errorf("capability tags %v are not each listed once in roster order %v", cs, AllCapabilities()[1:])
		}
	}
	if len(cs) > 1 && slices.Contains(cs, CapabilityLogOnly) {
		return fmt.Errorf("capability tags %v: %s excludes every other tag", cs, CapabilityLogOnly)
	}
	return nil
}

func (cs Capabilities) Has(c Capability) bool { return slices.Contains(cs, c) }

func (cs Capabilities) String() string {
	if len(cs) == 0 {
		return "unstated"
	}
	parts := make([]string, len(cs))
	for i, c := range cs {
		parts[i] = string(c)
	}
	return strings.Join(parts, "+")
}

func (cs *Capabilities) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	switch {
	case bytes.Equal(b, []byte("null")):
		*cs = nil
		return nil
	case len(b) > 0 && b[0] == '"':
		var one Capability
		if err := json.Unmarshal(b, &one); err != nil {
			return err
		}
		if one == CapabilityUnstated {
			*cs = nil
		} else {
			*cs = Capabilities{one}
		}
		return nil
	case len(b) > 0 && b[0] == '[':
		var list []Capability
		if err := json.Unmarshal(b, &list); err != nil {
			return err
		}
		*cs = list
		return nil
	}
	return errors.New("capability is neither a tag nor a list of tags")
}

type TagEvidence struct {
	Tag Capability `json:"tag"`
	Why string     `json:"why"`
}

func CheckTagEvidence(tags Capabilities, evidence []TagEvidence) error {
	for _, c := range tags {
		n := 0
		for _, e := range evidence {
			if e.Tag == c {
				n++
			}
		}
		if c.Reach() && n != 1 {
			return fmt.Errorf("reach tag %s carries %d whys, not one", c, n)
		}
	}
	for _, e := range evidence {
		switch {
		case !e.Tag.Reach() || !tags.Has(e.Tag):
			return fmt.Errorf("a why is stated for %q, which is not a reach tag the key carries", clip(string(e.Tag), 64))
		case strings.TrimSpace(e.Why) == "":
			return fmt.Errorf("the %s tag is stated with no why", e.Tag)
		case len(e.Why) > MaxNoteBytes:
			return fmt.Errorf("the %s tag's why is %d bytes, limit %d", e.Tag, len(e.Why), MaxNoteBytes)
		}
	}
	return nil
}

func (cs Capabilities) HasReach() bool { return slices.ContainsFunc(cs, Capability.Reach) }

func CapabilityLeakTerms() []string {
	out := []string{"compatibility definition"}
	for _, c := range AllCapabilities()[1:] {
		s := string(c)
		for _, t := range []string{s, strings.ReplaceAll(s, "_", "-"), strings.ReplaceAll(s, "_", " ")} {
			if !slices.Contains(out, t) {
				out = append(out, t)
			}
		}
	}
	return out
}
