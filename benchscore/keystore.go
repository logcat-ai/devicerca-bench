// Copyright 2026 the DeviceRCA-Bench maintainers
// SPDX-License-Identifier: Apache-2.0

package benchscore

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"unicode"
)

type Sensitivity string

const (
	SensitivityUnknown Sensitivity = ""

	SensitivityPublic Sensitivity = "public"

	SensitivityPrivate Sensitivity = "private"
)

func AllSensitivities() []Sensitivity {
	return []Sensitivity{SensitivityUnknown, SensitivityPublic, SensitivityPrivate}
}

func (s Sensitivity) Publishable() bool {
	switch s {
	case SensitivityPublic:
		return true
	case SensitivityUnknown, SensitivityPrivate:
		return false
	default:
		return false
	}
}

type StoredKey struct {
	Key
	Sensitivity Sensitivity `json:"sensitivity"`

	ArtifactSHA256 string `json:"artifact_sha256"`

	MemberSHA256 map[string]string `json:"member_sha256,omitempty"`

	ArtifactRef string `json:"artifact_ref,omitempty"`

	MemberRefs map[string]string `json:"member_refs,omitempty"`

	Generation *Generation `json:"generation,omitempty"`
}

func ManifestSHA256(members map[string]string) string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(members)) {
		fmt.Fprintf(h, "%d:%s%d:%s", len(name), name, len(members[name]), members[name])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func ComputeItemID(artifactSHA256 string, k Key) string {
	return itemID(artifactSHA256, k, ";")
}

func itemID(artifactSHA256 string, k Key, countEnd string) string {
	h := sha256.New()
	write := func(parts ...string) {
		for _, p := range parts {
			fmt.Fprintf(h, "%d:%s", len(p), p)
		}
	}
	count := func(label string, n int) { fmt.Fprintf(h, "%s:%d%s", label, n, countEnd) }

	spellings := func(ref LocusRef) {
		if len(ref.Spellings) == 0 {
			return
		}
		count("spellings", len(ref.Spellings))
		for _, list := range ref.Spellings {
			count("s", len(list))
			write(slices.Sorted(slices.Values(list))...)
		}
	}
	write(artifactSHA256, k.Question, string(k.Kind), string(k.Surface), string(k.Mechanism), k.Verdict)
	members := slices.SortedFunc(slices.Values(k.Members), func(a, b Member) int { return strings.Compare(a.Name, b.Name) })
	count("members", len(members))
	for _, m := range members {
		write(m.Name, string(m.Surface))
	}
	facts := slices.SortedFunc(slices.Values(k.Facts), func(a, b Fact) int { return strings.Compare(a.ID, b.ID) })
	count("facts", len(facts))
	for _, f := range facts {
		write(f.ID, string(f.Kind), f.Member, f.Ask, f.Value, f.Tolerance)
		if len(f.Alternates) > 0 {
			count("alternates", len(f.Alternates))
			write(slices.Sorted(slices.Values(f.Alternates))...)
		}
	}
	if len(k.Further) > 0 {
		further := slices.SortedFunc(slices.Values(k.Further), func(a, b Finding) int {
			return strings.Compare(findingID(a.Mechanism, a.Repaired.Coordinates), findingID(b.Mechanism, b.Repaired.Coordinates))
		})
		count("further", len(further))
		for _, f := range further {
			write(string(f.Mechanism))
			count("n", len(f.Repaired.Coordinates))
			write(f.Repaired.Coordinates...)
			spellings(f.Repaired)
		}
	}
	if k.MultiPart {
		count("multi_part", 1)
	}
	if k.LocusRevision != 0 {
		count("locus_revision", k.LocusRevision)
	}
	if len(k.MechanismAlternates) > 0 {
		alternates := slices.Sorted(slices.Values(k.MechanismAlternates))
		count("mechanism_alternates", len(alternates))
		for _, m := range alternates {
			write(string(m))
		}
	}
	if len(k.Accepts) > 0 {
		accepts := slices.Sorted(slices.Values(k.Accepts))
		count("accepts", len(accepts))
		for _, a := range accepts {
			write(string(a))
		}
	}

	ref := func(r LocusRef) {
		count("n", len(r.Coordinates))
		write(r.Coordinates...)
		spellings(r)
		if r.Role != PlaceRoleUnknown {
			count("role", 1)
			write(string(r.Role))
		}
	}

	locations := func(label string, repaired, reported LocusRef, adjacent []LocusRef) {
		adjacent = slices.SortedFunc(slices.Values(adjacent), func(a, b LocusRef) int {
			return slices.Compare(a.Coordinates, b.Coordinates)
		})
		refs := append([]LocusRef{repaired, reported}, adjacent...)
		count(label, len(refs))
		for _, r := range refs {
			ref(r)
		}
	}
	if len(k.LeadingCauses) > 0 {
		leading := sortedLeading(k.LeadingCauses)
		count("leading_causes", len(leading))
		for _, c := range leading {
			write(string(c.Mechanism))
			alternates := slices.Sorted(slices.Values(c.MechanismAlternates))
			count("mechanism_alternates", len(alternates))
			for _, m := range alternates {
				write(string(m))
			}
			locations("leading_refs", c.Repaired, c.Reported, c.Adjacent)
		}
	}
	if len(k.Explanation.Coordinates) > 0 {
		count("explanation", len(k.Explanation.Coordinates))
		write(k.Explanation.Coordinates...)
		spellings(k.Explanation)
	}
	locations("refs", k.Repaired, k.Reported, k.Adjacent)
	if len(k.Chain) > 0 {
		count("chain", len(k.Chain))
		for _, s := range k.Chain {
			write(string(s.Role), string(s.Mechanism))
			ref(s.Locus)
		}
	}
	if t := k.FixTarget; t != nil {
		count("fix_target", 1)
		write(string(t.Kind), t.Before, t.After)
		ref(t.Locus)
	}
	if len(k.UpstreamFix) > 0 {
		fixes := slices.SortedFunc(slices.Values(k.UpstreamFix), func(a, b UpstreamChange) int {
			return cmp.Or(strings.Compare(string(a.Kind), string(b.Kind)), strings.Compare(a.Ref, b.Ref), strings.Compare(a.Codebase, b.Codebase))
		})
		count("upstream_fix", len(fixes))
		for _, u := range fixes {
			write(string(u.Kind), u.Ref, u.Codebase)
		}
	}
	if c := k.ConfigPlace; c != nil {
		count("config_place", 1)
		write(c.Setting, c.Document)
		for _, list := range [][]string{c.Spellings, c.DocumentSpellings} {
			count("s", len(list))
			write(slices.Sorted(slices.Values(list))...)
		}
	}
	if p := k.PathPlace; p != nil {
		count("path_place", 1)
		write(p.From, p.FirstHop, p.Name)
		count("to", len(p.To))
		write(slices.Sorted(slices.Values(p.To))...)
	}
	hashMustNameGroups(write, count, k.MustName, k.MustAlsoName)
	if len(k.MechanismAlternateNames) > 0 {

		alts := slices.SortedFunc(slices.Values(k.MechanismAlternateNames), func(a, b AlternateNames) int {
			return strings.Compare(string(a.Mechanism), string(b.Mechanism))
		})
		count("mechanism_alternate_names", len(alts))
		for _, a := range alts {
			write(string(a.Mechanism))
			hashMustNameGroups(write, count, a.MustName, a.MustAlsoName)
		}
	}
	if len(k.NotRight) > 0 {
		entries := make([]string, len(k.NotRight))
		for i, n := range k.NotRight {
			entries[i] = fmt.Sprintf("%s%q%q", n.Mechanism, n.Place, n.Note)
		}
		count("not_right", len(entries))
		write(slices.Sorted(slices.Values(entries))...)
	}
	if len(k.Capabilities) > 0 {

		tags := slices.SortedFunc(slices.Values(k.Capabilities), func(a, b Capability) int { return capabilityRank(a) - capabilityRank(b) })
		count("capability", len(tags))
		for _, c := range tags {
			write(string(c))
		}
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))[:32]
}

func hashMustNameGroups(write func(...string), count func(string, int), must []string, also [][]string) {
	if len(must) > 0 {
		count("must_name", len(must))
		write(slices.Sorted(slices.Values(must))...)
	}
	if len(also) == 0 {
		return
	}
	lists := make([][]string, len(also))
	for i, list := range also {
		lists[i] = slices.Sorted(slices.Values(list))
	}
	slices.SortFunc(lists, slices.Compare)
	count("must_also_name", len(lists))
	for _, list := range lists {
		count("s", len(list))
		write(list...)
	}
}

func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func BuildRevision() (rev string, modified bool) {
	bi, _ := debug.ReadBuildInfo()
	rev, m := RevisionOf(bi)
	return rev, m == "true"
}

var ErrOverLimit = errors.New("over its size limit")

func ReadFileLimited(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadLimited(f, filepath.Base(path), limit)
}

func ReadPrivateSecret(path string, min, max int) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("%s is not a regular file readable by its owner alone", path)
	}
	secret, err := ReadFileLimited(path, int64(max))
	if err != nil {
		return nil, err
	}
	if len(secret) < min {
		return nil, fmt.Errorf("%s holds %d bytes, under %d", path, len(secret), min)
	}
	return secret, nil
}

func ReadLimited(r io.Reader, name string, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = fmt.Errorf("%s is over %d bytes: %w", name, limit, ErrOverLimit)
	}
	return b, err
}

func CopyHashed(src, dst string, perm os.FileMode, size int64) (sum string, err error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	if size < 0 {
		info, err := in.Stat()
		switch {
		case err != nil:
			return "", err
		case !info.Mode().IsRegular():
			return "", fmt.Errorf("%s is not a regular file", src)
		}
		size = info.Size()
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(dst)
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(in, size+1))
	if err == nil && n != size {
		err = fmt.Errorf("%s changed size while it was copied (%d bytes, not %d)", filepath.Base(src), n, size)
	}
	if err = errors.Join(err, out.Close()); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

const MaxKeyFileBytes = 1 << 20

func SaveKey(dir string, sk StoredKey) error {
	_, err := SaveKeyPinned(dir, sk)
	return err
}

func SaveKeyPinned(dir string, sk StoredKey) (string, error) {
	if err := ValidateStoredKey(sk); err != nil {
		return "", err
	}
	if err := CheckAuthoredAdjacency(sk.Key); err != nil {
		return "", err
	}
	if err := CheckAsksStateNoValue(sk.Key); err != nil {
		return "", err
	}
	switch frozen, err := Frozen(dir); {
	case err != nil:
		return "", err
	case frozen:
		return "", ErrFrozen
	}
	blob, err := StoredKeyBytes(sk)
	if err != nil {
		return "", err
	}
	if err := WritePrivate(dir, KeyFilename(sk.ItemID), blob); err != nil {
		return "", err
	}
	return BytesSHA256(blob), nil
}

func StoredKeyBytes(sk StoredKey) ([]byte, error) {
	blob, err := json.MarshalIndent(sk, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(blob, '\n'), nil
}

var ErrFrozen = errors.New("the key set is frozen; a write now would change what the baseline is graded against")

func Frozen(dir string) (bool, error) {
	switch _, err := os.Stat(filepath.Join(dir, FreezeManifest)); {
	case err == nil:
		return true, nil
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	default:
		return false, fmt.Errorf("could not tell whether the key set is frozen: %w", err)
	}
}

func BytesSHA256(blob []byte) string {
	sum := sha256.Sum256(blob)
	return hex.EncodeToString(sum[:])
}

func WritePrivate(dir, name string, blob []byte) error {
	return writePrivate(dir, name, blob, os.Rename)
}

func WritePrivateOnce(dir, name string, blob []byte) error {
	return writePrivate(dir, name, blob, os.Link)
}

var ErrOtherContent = errors.New("already holds other content")

func WritePrivateSame(dir, name string, blob []byte) error {
	err := WritePrivateOnce(dir, name, blob)
	if err == nil || !errors.Is(err, fs.ErrExist) {
		return err
	}
	have, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return err
	}
	if !bytes.Equal(have, blob) {
		return fmt.Errorf("%s %w", filepath.Join(dir, name), ErrOtherContent)
	}
	return nil
}

func writePrivate(dir, name string, blob []byte, place func(from, to string) error) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+name+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(blob); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return place(tmp.Name(), filepath.Join(dir, name))
}

func DecodeStrict(r io.Reader, v any) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("trailing data after the JSON value")
	}
	return nil
}

type LoadedKey struct {
	StoredKey
	FileSHA256 string
}

func LoadKeys(dir string) ([]StoredKey, error) {
	loaded, err := LoadKeysPinned(dir)
	if err != nil {
		return nil, err
	}
	return Unpinned(loaded), nil
}

func Unpinned(loaded []LoadedKey) []StoredKey {
	out := make([]StoredKey, len(loaded))
	for i, k := range loaded {
		out[i] = k.StoredKey
	}
	return out
}

func LoadKeysPinned(dir string) ([]LoadedKey, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []LoadedKey
	for _, e := range entries {

		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}

		k, err := loadKeyFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}

		if e.Name() != KeyFilename(k.ItemID) {
			return nil, fmt.Errorf("%s: holds item %s, whose file is %s", e.Name(), k.ItemID, KeyFilename(k.ItemID))
		}
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b LoadedKey) int { return strings.Compare(a.ItemID, b.ItemID) })
	return out, nil
}

func loadKeyFile(path string) (LoadedKey, error) {
	var k LoadedKey
	f, err := os.Open(path)
	if err != nil {
		return k, err
	}
	defer f.Close()
	h := sha256.New()
	if err := DecodeLimited(io.TeeReader(f, h), MaxKeyFileBytes, "key file", &k.StoredKey); err != nil {
		return k, err
	}
	k.FileSHA256 = hex.EncodeToString(h.Sum(nil))
	return k, ValidateStoredKey(k.StoredKey)
}

const FreezeManifest = "freeze/manifest.json"

const MaxArtifactRefBytes = 128

func ValidateStoredKey(sk StoredKey) error {
	if err := ValidateKey(sk.Key); err != nil {
		return err
	}
	if err := oneOf("sensitivity", sk.Sensitivity, AllSensitivities(),
		"sensitivity is required; an item that never declared whether it may be published is not publishable, and saying so explicitly is what stops a private key being published by omission"); err != nil {
		return err
	}
	if !isSHA256Hex(sk.ArtifactSHA256) {
		return fmt.Errorf("artifact_sha256 is not a 64-character lowercase hex digest; without it a key can be pointed at different bytes than it was authored against")
	}
	if !validRef(sk.ArtifactRef) {
		return fmt.Errorf("artifact_ref must be an identifier of at most %d bytes, never a path", MaxArtifactRefBytes)
	}

	if want := ComputeItemID(sk.ArtifactSHA256, sk.Key); want != sk.ItemID {
		return fmt.Errorf("item_id is %s but its content hashes to %s — an item is identified BY its content, so an edited item takes its new id", clip(sk.ItemID, MaxItemIDBytes), want)
	}
	if err := sk.validateMembers(); err != nil {
		return err
	}
	if sk.Generation != nil {
		if err := sk.Generation.validate(); err != nil {
			return err
		}
	}
	return nil
}

func validRef(ref string) bool {
	return len(ref) <= MaxArtifactRefBytes && !strings.ContainsAny(ref, "/\\") &&
		!strings.ContainsFunc(ref, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) &&
		strings.TrimSpace(ref) == ref
}

func (sk StoredKey) validateMembers() error {
	if len(sk.Members) == 0 {
		if len(sk.MemberSHA256) > 0 || len(sk.MemberRefs) > 0 {
			return errors.New("member_sha256 or member_refs is set on a single-artifact key")
		}
		return nil
	}
	if len(sk.MemberSHA256) != len(sk.Members) {
		return fmt.Errorf("member_sha256 pins %d members, the key names %d; every member's bytes are pinned or the bundle can be re-paired underneath its key", len(sk.MemberSHA256), len(sk.Members))
	}
	if len(sk.MemberRefs) != len(sk.Members) {
		return fmt.Errorf("member_refs locates %d members, the key names %d; every member needs a reference a runner can find it by", len(sk.MemberRefs), len(sk.Members))
	}
	for _, m := range sk.Members {
		if !isSHA256Hex(sk.MemberSHA256[m.Name]) {
			return fmt.Errorf("member_sha256[%q] is not a 64-character hex digest", clip(m.Name, 64))
		}
		if ref := sk.MemberRefs[m.Name]; ref == "" || !validRef(ref) {
			return fmt.Errorf("member_refs[%q] must be an identifier of at most %d bytes, never a path", clip(m.Name, 64), MaxArtifactRefBytes)
		}
	}
	if want := ManifestSHA256(sk.MemberSHA256); sk.ArtifactSHA256 != want {
		return fmt.Errorf("artifact_sha256 is not the manifest digest of member_sha256 (want %s)", want)
	}
	return nil
}

func isSHA256Hex(s string) bool { return len(s) == 64 && isLowerHex(s) }

func IsSHA256Hex(s string) bool { return isSHA256Hex(s) }

func IsItemID(s string) bool {
	hex, ok := strings.CutPrefix(s, "sha256:")
	return ok && len(hex) == 32 && isLowerHex(hex)
}

func isLowerHex(s string) bool {
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func PublicKeys(all []StoredKey) []StoredKey {
	var out []StoredKey
	for _, sk := range all {
		if sk.Sensitivity.Publishable() {
			out = append(out, sk)
		}
	}
	return out
}

func KeyFilename(itemID string) string { return KeyStem(itemID) + ".json" }

func KeyStem(itemID string) string { return strings.ReplaceAll(itemID, ":", "-") }

func UnansweredStem(itemID string) string { return "unanswered-" + KeyStem(itemID) }
