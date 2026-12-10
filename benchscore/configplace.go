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

type ConfigPlace struct {
	Setting string `json:"setting"`

	Spellings []string `json:"spellings,omitempty"`

	Document          string   `json:"document,omitempty"`
	DocumentSpellings []string `json:"document_spellings,omitempty"`

	Note string `json:"note,omitempty"`
}

const (
	ConfigDocumentLevel = "document"
	ConfigSettingLevel  = "setting"

	ConfigSectionLevel = "section"
	SourceFileLevel    = "file"
)

var ConfigPlaceRule = fmt.Sprintf("`setting` is the setting's key as the configuration spells it, with `=<value>` after it only where the fix states the value; "+
	"`spellings` (at most %d) are other spellings of that key, never a value; `document` is the file or SIM elementary file holding it, only where it is known, "+
	"with at most %d `document_spellings`. Each is an identifier of at most %d words.", MaxSpellings, MaxSpellings, MaxCoordinateWords)

func settingKey(setting string) string {
	k, _, _ := strings.Cut(setting, "=")
	return strings.TrimSpace(k)
}

func (k Key) validateConfigPlace() error {
	c := k.ConfigPlace
	if c == nil {
		return nil
	}
	if err := TakesConfigPlace(k); err != nil {
		return err
	}
	switch {
	case settingKey(c.Setting) == "":
		return errors.New("config_place names no setting key")
	case c.Document == "" && len(c.DocumentSpellings) > 0:
		return errors.New("config_place lists document spellings beside no document")
	case len(c.Note) > MaxNoteBytes:
		return fmt.Errorf("config_place note is %d bytes, limit %d", len(c.Note), MaxNoteBytes)
	}
	if err := configNames("setting", c.Setting, slices.Concat([]string{settingKey(c.Setting)}, c.Spellings), true); err != nil {
		return err
	}
	if c.Document == "" {
		return nil
	}
	return configNames("document", c.Document, slices.Concat([]string{c.Document}, c.DocumentSpellings), false)
}

func TakesConfigPlace(k Key) error {
	switch {
	case !k.Kind.GradesMechanism() || !IsFault(k.Mechanism) ||
		k.Mechanism != MechConfigurationError && !slices.Contains(k.MechanismAlternates, MechConfigurationError):
		return fmt.Errorf("a configuration place belongs to a cause key naming %s as its mechanism or an alternate", MechConfigurationError)
	case k.MultiPart:
		return errors.New("a multi-part key's headline is its parts; it takes no configuration place")
	case k.Surface == SurfaceConfigDocument:
		return errors.New("a configuration document's key places its setting in its own coordinates; it takes no configuration place")
	}
	return nil
}

func configNames(field, value string, names []string, setting bool) error {
	switch {
	case blank(value) || value != strings.TrimSpace(value) || len(value) > MaxLocusCoordinateBytes:
		return fmt.Errorf("config_place %s is blank, padded or over %d bytes", field, MaxLocusCoordinateBytes)
	case len(names)-1 > MaxSpellings:
		return fmt.Errorf("config_place %s lists %d spellings, limit %d", field, len(names)-1, MaxSpellings)
	}
	for i, n := range names {
		switch {
		case blank(n) || n != strings.TrimSpace(n) || len(n) > MaxLocusCoordinateBytes:
			return fmt.Errorf("config_place %s has a blank, padded or overlong spelling", field)
		case setting && i > 0 && strings.Contains(n, "="):
			return fmt.Errorf("config_place %s spelling %q states a value; a spelling names the key", field, clip(n, 64))
		case slices.Index(names, n) != i:
			return fmt.Errorf("config_place %s spelling %q repeats its key or another spelling", field, clip(n, 64))
		}
	}
	return nil
}

func CheckConfigures(base, configured StoredKey) error {
	c := configured.ConfigPlace
	switch b := base.ConfigPlace; {
	case c == nil:
		return errors.New("the configured key states no configuration place")
	case b != nil && (c.Setting != b.Setting || c.Document != b.Document || c.Note != b.Note):
		return errors.New("a respelling keeps the configuration place's setting, document and note")
	case configured.ItemID != ComputeItemID(configured.ArtifactSHA256, configured.Key):
		return fmt.Errorf("the configured key's item id is %s, its fields hash to %s", configured.ItemID, ComputeItemID(configured.ArtifactSHA256, configured.Key))
	}
	if err := checkAuthoredConfigPlace(c); err != nil {
		return err
	}
	stripped := configured
	stripped.ConfigPlace, stripped.ItemID = base.ConfigPlace, base.ItemID
	a, errA := json.Marshal(base)
	b, errB := json.Marshal(stripped)
	if err := errors.Join(errA, errB); err != nil {
		return err
	}
	if !bytes.Equal(a, b) {
		return errors.New("the configured key changes a field other than its configuration place")
	}
	return nil
}

func checkAuthoredConfigPlace(c *ConfigPlace) error {
	if c == nil {
		return nil
	}
	for _, n := range slices.Concat([]string{settingKey(c.Setting), c.Document}, c.Spellings, c.DocumentSpellings) {
		if sentenceShaped(n) {
			return fmt.Errorf("config_place name %q reads as a sentence; name the setting or file by its identifier, at most %d words", clip(n, 64), MaxCoordinateWords)
		}
	}
	return nil
}

type configStated struct{ document, setting, file string }

func configOf(place, report []PlaceLevel) configStated {
	if report == nil {
		report = place
	}
	var c configStated
	for _, l := range report {
		switch l.Level {
		case ConfigDocumentLevel:
			c.document = strings.TrimSpace(l.Value)
		case ConfigSettingLevel:
			c.setting = strings.TrimSpace(l.Value)
		case SourceFileLevel:
			c.file = strings.TrimSpace(l.Value)
		}
	}
	return c
}

func (k Key) configMatch(v int, c configStated, verdicts *ConfigVerdicts) (rel Relation, judged bool) {
	cp := k.ConfigPlace
	if cp == nil {
		return RelationWrong, false
	}
	keyed := slices.Concat([]string{cp.Document}, cp.DocumentSpellings)
	doc := configDocument(v, c, slices.Concat(keyed, k.repairedDocuments(v)))
	docNamed, docKeyed := doc != "", cp.Document != ""
	docMatches := docNamed && docKeyed && (sameDocument(doc, keyed) || k.repairedDocument(v, doc))
	key := settingIdentity(v, c.setting)
	worded := settingWorded(v, c.setting, slices.Concat([]string{settingIdentity(v, cp.Setting)}, cp.Spellings))
	if !worded && reportSettingShaped(key) {
		verdict, _ := verdicts.verdict(k.configPairOf(v, key))
		judged = verdict.names()
	}
	switch {
	case worded || judged:
		if docNamed && docKeyed && !docMatches {
			return RelationAdjacent, judged
		}
		return RelationExact, judged
	case docMatches:
		return RelationContainer, false
	default:
		return RelationWrong, false
	}
}

func settingWorded(v int, setting string, names []string) bool {
	key, resource := settingIdentity(v, setting), resourceName(v, setting)
	return key != "" && slices.ContainsFunc(names, func(n string) bool {
		return sameSettingWording(key, n) || resource != "" && sameSettingWording(resource, n)
	})
}

func sameDocument(doc string, keyed []string) bool {
	base := func(p string) string { return p[strings.LastIndex(p, "/")+1:] }
	return slices.ContainsFunc(keyed, func(k string) bool { return k == doc || base(k) == base(doc) })
}
