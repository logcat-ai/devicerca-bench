package rcacontract

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

// IDKind is a list of document-local ids: what a reference to one of its entries names. It is
// the one vocabulary of id kinds; the schema's reference descriptions (a names tag holds the
// list) and every reader's refusals render from it.
type IDKind uint8

const (
	IDMember IDKind = iota + 1
	IDCandidate
	IDTest
	IDFinding
	IDClaim
	IDEvidence
	// IDAbsence is a list no reference names.
	IDAbsence
	// IDAsk is the question's asks: the requester's ids, in no style of the contract's
	// (Prefix is ""), so never renamed.
	IDAsk
	// IDStep is a conclusion's chain, a list no reference names.
	IDStep
	// IDArtifact and IDSubquestion are 0.7.0's lists: artifacts replaces members, and subquestions
	// asks. Neither is in IDKinds, which lists what a 0.x Document holds.
	IDArtifact
	IDSubquestion
)

// idKinds is each kind's entry noun, its list's field name and the id style the contract
// writes its entries in (m1, C1, ...); "" for ids the requester chose.
var idKinds = [...]struct{ noun, list, prefix string }{
	IDMember:    {"member", "members", "m"},
	IDCandidate: {"candidate", "candidates", "C"},
	IDTest:      {"test", "tests", "T"},
	IDFinding:   {"finding", "findings", "F"},
	IDClaim:     {"claim", "claims", "K"},
	IDEvidence:  {"evidence", "evidence", "E"},
	IDAbsence:   {"absence", "absences", "A"},
	IDAsk:       {"ask", "asks", ""},
	IDStep:      {"step", "chain", "S"},

	IDArtifact:    {"artifact", "artifacts", "a"},
	IDSubquestion: {"subquestion", "subquestions", ""},
}

// allIDKinds is every kind a 0.x Document holds, in emission order, and kindOfList every kind by
// its list's name.
var allIDKinds, kindOfList = func() ([]IDKind, map[string]IDKind) {
	all, byList := []IDKind{}, map[string]IDKind{}
	for k := IDMember; int(k) < len(idKinds); k++ {
		byList[idKinds[k].list] = k
		if k <= IDStep {
			all = append(all, k)
		}
	}
	return all, byList
}()

// IDKinds is every kind a 0.x Document holds, in emission order.
func IDKinds() iter.Seq[IDKind] { return slices.Values(allIDKinds) }

// IDKindOfList is the kind whose list has the field name list.
func IDKindOfList(list string) (IDKind, bool) {
	k, ok := kindOfList[list]
	return k, ok
}

func (k IDKind) valid() bool { return k > 0 && int(k) < len(idKinds) }

func (k IDKind) row() struct{ noun, list, prefix string } {
	if !k.valid() {
		panic(fmt.Sprintf("rcacontract: no id kind %d", uint8(k)))
	}
	return idKinds[k]
}

// List is the field name of k's list.
func (k IDKind) List() string { return k.row().list }

// Prefix is the id style the contract writes k's entries in; "" where the requester chose
// them.
func (k IDKind) Prefix() string { return k.row().prefix }

// String is "<noun> id"; an unknown kind names its number.
func (k IDKind) String() string {
	if !k.valid() {
		return fmt.Sprintf("IDKind(%d)", uint8(k))
	}
	return idKinds[k].noun + " id"
}

// Phrase is k with its indefinite article: "a finding id", "an evidence id".
func (k IDKind) Phrase() string {
	s := k.String()
	if strings.ContainsRune("aeiou", rune(s[0])) {
		return "an " + s
	}
	return "a " + s
}
