// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Key struct {
	ItemID string `json:"item_id"`

	Kind ItemKind `json:"kind"`

	Surface  Surface  `json:"surface,omitempty"`
	Members  []Member `json:"members,omitempty"`
	Question string   `json:"question"`

	LocusRevision int `json:"locus_revision,omitempty"`

	Mechanism Mechanism `json:"mechanism"`

	MechanismAlternates []Mechanism `json:"mechanism_alternates,omitempty"`

	Accepts []Accept `json:"accepts,omitempty"`

	LeadingCauses []LeadingCause `json:"leading_causes,omitempty"`

	Explanation LocusRef `json:"explanation,omitempty"`

	Repaired LocusRef   `json:"repaired"`
	Reported LocusRef   `json:"reported,omitempty"`
	Adjacent []LocusRef `json:"adjacent,omitempty"`

	Facts []Fact `json:"facts,omitempty"`

	Further []Finding `json:"further,omitempty"`

	MultiPart bool `json:"multi_part,omitempty"`

	Chain       []ChainStep      `json:"chain,omitempty"`
	FixTarget   *FixTarget       `json:"fix_target,omitempty"`
	UpstreamFix []UpstreamChange `json:"upstream_fix,omitempty"`

	ConfigPlace *ConfigPlace `json:"config_place,omitempty"`

	PathPlace *PathPlace `json:"path_place,omitempty"`

	MustName []string `json:"must_name,omitempty"`

	MustAlsoName [][]string `json:"must_also_name,omitempty"`

	MechanismAlternateNames []AlternateNames `json:"mechanism_alternate_names,omitempty"`

	NotRight []NotRightAnswer `json:"not_right,omitempty"`

	Verdict string `json:"verdict"`

	Source KeySource `json:"source"`

	SourceRef string `json:"source_ref,omitempty"`

	Difficulty Difficulty `json:"difficulty"`

	DifficultyLevel DifficultyLevel `json:"difficulty_level,omitempty"`

	Capabilities Capabilities `json:"capability,omitempty"`
}

func (k Key) IsControl() bool { return k.Mechanism == MechNoFault }

type LocusRef struct {
	Coordinates []string `json:"coordinates"`

	Spellings [][]string `json:"spellings,omitempty"`

	Note string `json:"note,omitempty"`

	Role PlaceRole `json:"role,omitempty"`
}

type KeySource string

const (
	KeySourceUnknown KeySource = ""

	KeySourceUpstreamFix KeySource = "upstream_fix"

	KeySourceInjected KeySource = "injected"

	KeySourceVendorConfirmed KeySource = "vendor_confirmed"

	KeySourceHandLabelled KeySource = "hand_labelled"
)

type Difficulty string

const (
	DifficultyUnknown    Difficulty = ""
	DifficultyExplicit   Difficulty = "explicit"
	DifficultyCorrelated Difficulty = "correlated"
	DifficultyInferred   Difficulty = "inferred"
)

var difficultyMeaning = map[Difficulty]string{
	DifficultyExplicit:   "the artifact names the fault outright (a stack trace).",
	DifficultyCorrelated: "the answer needs two or more signals related.",
	DifficultyInferred:   "the answer needs domain knowledge the artifact does not state.",
}

func (d Difficulty) Meaning() string { return difficultyMeaning[d] }

type DifficultyLevel string

const (
	DifficultyLevelUnrated      DifficultyLevel = ""
	DifficultyLevelCapture      DifficultyLevel = "1"
	DifficultyLevelSource       DifficultyLevel = "2"
	DifficultyLevelArchitecture DifficultyLevel = "3"
	DifficultyLevelHistory      DifficultyLevel = "4"
)

func AllDifficultyLevels() []DifficultyLevel {
	return []DifficultyLevel{DifficultyLevelUnrated, DifficultyLevelCapture, DifficultyLevelSource, DifficultyLevelArchitecture, DifficultyLevelHistory}
}

func (l DifficultyLevel) Meaning() string {
	switch l {
	case DifficultyLevelCapture:
		return "read from the capture alone."
	case DifficultyLevelSource:
		return "needs source code the capture's build ran: a name or a behaviour the capture does not print."
	case DifficultyLevelArchitecture:
		return "needs the platform's architecture: how its parts are designed to work together."
	case DifficultyLevelHistory:
		return "needs history or outside context: earlier changes, other releases, or facts outside the device."
	default:
		return ""
	}
}

func DifficultyFits(l DifficultyLevel, d Difficulty) bool {
	if l == DifficultyLevelUnrated {
		return true
	}
	return (l == DifficultyLevelCapture) != (d == DifficultyInferred)
}

func DifficultyFor(l DifficultyLevel, stated ...Difficulty) Difficulty {
	out := DifficultyUnknown
	for _, d := range stated {
		if DifficultyFits(l, d) && slices.Index(AllDifficulties(), d) > slices.Index(AllDifficulties(), out) {
			out = d
		}
	}
	switch {
	case out != DifficultyUnknown || l == DifficultyLevelUnrated:
		return out
	case l == DifficultyLevelCapture:
		return DifficultyCorrelated
	}
	return DifficultyInferred
}

func (l DifficultyLevel) String() string {
	if l == DifficultyLevelUnrated {
		return "unrated"
	}
	return string(l)
}

func AllKeySources() []KeySource {
	return []KeySource{KeySourceUnknown, KeySourceUpstreamFix, KeySourceInjected, KeySourceVendorConfirmed, KeySourceHandLabelled}
}

type SetTier string

const (
	SetTierUnstated SetTier = ""

	SetTierInjected SetTier = "injected"

	SetTierReal SetTier = "real"
)

func AllSetTiers() []SetTier { return []SetTier{SetTierUnstated, SetTierInjected, SetTierReal} }

func (t SetTier) Holds(s KeySource) bool {
	switch t {
	case SetTierInjected:
		return s == KeySourceInjected
	case SetTierReal:
		return s != KeySourceInjected && s != KeySourceUnknown
	default:
		return false
	}
}

type RealismLabel struct {
	Family string `json:"family"`

	Status       RealismStatus `json:"status"`
	Label        string        `json:"label"`
	Record       string        `json:"record"`
	RecordSHA256 string        `json:"record_sha256"`

	Report       string `json:"report"`
	ReportSHA256 string `json:"report_sha256"`

	Waiver       string `json:"waiver,omitempty"`
	WaiverSHA256 string `json:"waiver_sha256,omitempty"`
	Disclosure   string `json:"disclosure,omitempty"`
}

func (l RealismLabel) Waived() bool {
	return l.Waiver != "" && IsSHA256Hex(l.WaiverSHA256) && strings.TrimSpace(l.Disclosure) != ""
}

func (l RealismLabel) Settles() bool {
	if l.Waiver != "" || l.WaiverSHA256 != "" || l.Disclosure != "" {
		return l.Waived() && l.Status.Waivable()
	}
	return l.Status.Settles()
}

func AllDifficulties() []Difficulty {
	return []Difficulty{DifficultyUnknown, DifficultyExplicit, DifficultyCorrelated, DifficultyInferred}
}

func (s KeySource) Externally() bool {
	switch s {
	case KeySourceUpstreamFix, KeySourceVendorConfirmed:
		return true
	case KeySourceUnknown, KeySourceInjected, KeySourceHandLabelled:
		return false
	default:
		return false
	}
}

func ValidateKey(k Key) error {
	shape := k.Shape()
	if err := shape.Validate(); err != nil {
		return err
	}
	if err := validateItemID(k.ItemID); err != nil {
		return err
	}
	if blank(k.Question) {
		return errors.New("question is required; it is part of the item's identity")
	}
	if len(k.Question) > MaxQuestionBytes {
		return fmt.Errorf("question is %d bytes, limit %d", len(k.Question), MaxQuestionBytes)
	}
	if blank(k.Verdict) {
		return errors.New("verdict is required; the judge never sees the artifact, so everything it needs is here")
	}
	if len(k.Verdict) > MaxVerdictBytes {
		return fmt.Errorf("verdict is %d bytes, limit %d", len(k.Verdict), MaxVerdictBytes)
	}
	if len(k.SourceRef) > MaxNoteBytes {
		return fmt.Errorf("source_ref is %d bytes, limit %d", len(k.SourceRef), MaxNoteBytes)
	}
	if !ValidMechanism(k.Mechanism) {
		return fmt.Errorf("mechanism %q is not in the closed vocabulary", clip(string(k.Mechanism), 64))
	}

	if err := oneOf("source", k.Source, AllKeySources(),
		"source is required; a key that does not record where its authority came from cannot be told from one we wrote ourselves"); err != nil {
		return err
	}
	if err := oneOf("difficulty", k.Difficulty, AllDifficulties(),
		"difficulty is required; without it an improving score cannot be told from getting better at the easy head"); err != nil {
		return err
	}
	if err := k.Capabilities.Validate(); err != nil {
		return fmt.Errorf("%w; leave it out to state no tag", err)
	}
	if k.DifficultyLevel != DifficultyLevelUnrated {
		if err := oneOf("difficulty_level", k.DifficultyLevel, AllDifficultyLevels(), ""); err != nil {
			return fmt.Errorf("%w; leave it out to leave the key unrated", err)
		}
		if !DifficultyFits(k.DifficultyLevel, k.Difficulty) {
			return fmt.Errorf("difficulty_level %s with difficulty %s: level 1 (the capture alone) is never %s, levels 2 to 4 always are",
				k.DifficultyLevel, k.Difficulty, DifficultyInferred)
		}
	}
	if err := oneOf("kind", k.Kind, AllItemKinds(), ""); err != nil {
		return err
	}
	if err := shape.validateFacts(k.Facts); err != nil {
		return err
	}

	if k.Kind.requiresBundle() && !shape.IsBundle() {
		return fmt.Errorf("a %s item compares members; name them", k.Kind)
	}
	if k.Kind.requiresFacts() && len(k.Facts) == 0 {
		return fmt.Errorf("a %s key states at least one fact; the facts are what it grades", k.Kind)
	}
	if k.Kind.Axis() == AxisFacts && k.Mechanism != MechUndetermined {
		return errors.New("a facts key asks no cause; its mechanism is undetermined")
	}
	if err := k.validateFurther(shape); err != nil {
		return err
	}
	if err := k.validateAccepts(); err != nil {
		return err
	}
	if err := k.validateMechanismAlternates(); err != nil {
		return err
	}
	if err := k.validateLeadingCauses(shape); err != nil {
		return err
	}
	if err := k.validateExplanation(shape); err != nil {
		return err
	}
	if err := k.validateChain(shape); err != nil {
		return err
	}
	if err := k.validateFixTarget(shape); err != nil {
		return err
	}
	if err := k.validateUpstreamFix(); err != nil {
		return err
	}
	if err := k.validateConfigPlace(); err != nil {
		return err
	}
	if err := k.validatePathPlace(); err != nil {
		return err
	}
	if err := k.validateMustName(); err != nil {
		return err
	}
	if err := k.validatePlaceRoles(); err != nil {
		return err
	}
	if err := k.validateNotRight(shape); err != nil {
		return err
	}
	if !k.Kind.locates(k.Mechanism) {
		return k.namesNoLocation(fmt.Sprintf("a %s key with mechanism %s", k.Kind, k.Mechanism))
	}
	if err := shape.validateLocations("", k.Repaired, k.Reported, k.Adjacent); err != nil {
		return err
	}
	if err := k.checkOutsideNaming(); err != nil {
		return err
	}
	p, err := k.placesOf()
	if err != nil {
		return err
	}
	if err := shape.checkAdjacents(p, "", k.Repaired, k.Adjacent); err != nil {
		return err
	}
	for i, c := range k.LeadingCauses {
		if err := shape.checkAdjacents(p, fmt.Sprintf("leading_causes[%d] ", i), c.Repaired, c.Adjacent); err != nil {
			return err
		}
	}
	return k.checkCausePlaces(p)
}

func (sh Shape) validateLocations(prefix string, repaired, reported LocusRef, adjacent []LocusRef) error {
	if len(adjacent) > MaxAdjacent {
		return fmt.Errorf("%skey has %d adjacent locations, limit %d", prefix, len(adjacent), MaxAdjacent)
	}
	if err := sh.checkRef(prefix+"repaired", repaired); err != nil {
		return err
	}

	seen := map[string]string{fmt.Sprintf("%q", repaired.Coordinates): "repaired"}
	if len(reported.Coordinates) > 0 {
		if err := sh.checkRef(prefix+"reported", reported); err != nil {
			return err
		}
		seen[fmt.Sprintf("%q", reported.Coordinates)] = "reported"
	}
	if err := checkBesideOutside(prefix, repaired, reported, adjacent); err != nil {
		return err
	}
	for i, a := range adjacent {
		field := fmt.Sprintf("%sadjacent[%d]", prefix, i)
		if err := sh.checkRef(field, a); err != nil {
			return err
		}
		id := fmt.Sprintf("%q", a.Coordinates)
		if prior, dup := seen[id]; dup {
			return fmt.Errorf("%s repeats %s", field, prior)
		}
		seen[id] = fmt.Sprintf("adjacent[%d]", i)
	}
	return nil
}

func (sh Shape) checkAdjacents(p places, prefix string, repaired LocusRef, adjacent []LocusRef) error {
	for i, a := range adjacent {
		if err := sh.checkAdjacent(fmt.Sprintf("%sadjacent[%d]", prefix, i), p.canonical(repaired.Coordinates), p.canonical(a.Coordinates)); err != nil {
			return err
		}
	}
	return nil
}

func (sh Shape) checkAdjacent(field string, repaired, adjacent []string) error {
	surface := sh.Surface
	if sh.IsBundle() {
		if len(repaired) == 0 || len(adjacent) == 0 || repaired[0] != adjacent[0] {
			return nil
		}
		s, err := sh.memberSurface(repaired[0])
		if err != nil {
			return nil
		}
		surface, repaired, adjacent = s, repaired[1:], adjacent[1:]
	}
	spec, ok := specAt(surface, sh.Revision)
	if !ok {
		return nil
	}
	for i := range min(len(repaired), len(adjacent)) {
		if repaired[i] != adjacent[i] && !slices.Contains(spec.AdjacentMay, spec.Locus[i]) {
			return fmt.Errorf("%s differs from the repaired location at %s, where a %s adjacent location may not; it may differ only at %v",
				field, spec.Locus[i], surface, spec.AdjacentMay)
		}
	}
	return nil
}

func CheckAuthoredAdjacency(k Key) error {
	if err := CheckAuthoredLayout(k); err != nil {
		return err
	}
	if err := CheckAuthoredCoordinates(k); err != nil {
		return err
	}
	if err := checkAuthoredConfigPlace(k.ConfigPlace); err != nil {
		return err
	}
	if err := CheckAuthoredAlternates(k); err != nil {
		return err
	}
	if err := checkAuthoredFacts(k); err != nil {
		return err
	}
	if err := KeyDefect(k); err != nil {
		return err
	}
	if err := k.checkNotRightCredited(); err != nil {
		return err
	}
	p := k.places()
	for ci, cause := range k.acceptedCauses(currentRules) {
		field := ""
		if ci > 0 {
			field = fmt.Sprintf("leading_causes[%d] ", ci-1)
		}
		r := p.canonical(cause.repaired.Coordinates)
		for i, a := range cause.adjacent {
			if c := p.canonical(a.Coordinates); len(c) < len(r) && slices.Equal(c, r[:len(c)]) {
				return fmt.Errorf("%sadjacent[%d] is coarser than the repaired location: it names only its container", field, i)
			}
		}
		headline := append([]LocusRef{cause.repaired}, cause.besideRefs()...)
		for i, f := range k.Further {
			if f.Mechanism != cause.mechanism {
				continue
			}
			c := p.canonical(f.Repaired.Coordinates)
			for _, h := range headline {
				if nested(c, p.canonical(h.Coordinates)) {
					return fmt.Errorf("further[%d] is the %sheadline's mechanism nested with a place the headline is credited at", i, field)
				}
			}
		}
	}
	return nil
}

func nested(a, b []string) bool {
	n := min(len(a), len(b))
	return n > 0 && commonPrefix(a, b) == n
}

type Finding struct {
	Mechanism Mechanism `json:"mechanism"`
	Repaired  LocusRef  `json:"repaired"`
}

const MaxFurther = 16

const MultiPartRule = "`true` when the question asks for every finding (one per member, or one per failure); `further` then lists every other finding, and an answer must name each."

func (k Key) validateFurther(shape Shape) error {
	if k.MultiPart && len(k.Further) == 0 {
		return errors.New("a multi-part key names its further parts as further findings")
	}
	if len(k.Further) == 0 {
		return nil
	}
	if !(k.Kind == ItemKindRootCause || k.Kind == ItemKindComparison && k.MultiPart) || !IsFault(k.Mechanism) {
		return errors.New("further findings belong to a root-cause key, or a multi-part comparison key, with a primary fault")
	}
	if len(k.Further) > MaxFurther {
		return fmt.Errorf("key has %d further findings, limit %d", len(k.Further), MaxFurther)
	}
	seen := map[string]bool{findingID(k.Mechanism, k.Repaired.Coordinates): true}
	for i, f := range k.Further {
		field := fmt.Sprintf("further[%d]", i)
		if err := shape.validateFinding(field, f.Mechanism, f.Repaired.Coordinates, seen); err != nil {
			return err
		}
		if err := shape.checkRef(field, f.Repaired); err != nil {
			return err
		}
	}
	return nil
}

func (sh Shape) validateFinding(field string, m Mechanism, coords []string, seen map[string]bool) error {
	if !IsFault(m) {
		return fmt.Errorf("%s: mechanism %q is not a fault", field, clip(string(m), 64))
	}
	if len(coords) == 0 {
		return fmt.Errorf("%s names no location", field)
	}
	if err := sh.validateLocus(field, coords); err != nil {
		return err
	}
	id := findingID(m, coords)
	if seen[id] {
		return fmt.Errorf("%s repeats another finding", field)
	}
	seen[id] = true
	return nil
}

func findingID(m Mechanism, coords []string) string { return fmt.Sprintf("%s%q", m, coords) }

const (
	MaxQuestionBytes = 4096
	MaxNoteBytes     = 1024
	MaxAdjacent      = 16
)

func (k Key) namesNoLocation(what string) error {
	if len(k.Repaired.Coordinates) > 0 || len(k.Reported.Coordinates) > 0 || len(k.Adjacent) > 0 {
		return errors.New(what + " must name no location")
	}
	return nil
}

func (k Key) Shape() Shape {
	return Shape{Surface: k.Surface, Members: k.Members, Revision: k.LocusRevision}
}

func CheckAuthoredLayout(k Key) error {
	if want := WrittenRevision(k.Shape()); k.LocusRevision != want {
		return fmt.Errorf("the key is written under locus_revision %d, not %d: a key of its surfaces is written in the levels of revision %d",
			k.LocusRevision, want, want)
	}
	return nil
}
