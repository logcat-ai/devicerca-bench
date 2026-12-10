package rcacontract

import (
	"reflect"
	"testing"
)

// Each id kind's list is a list of the document, at any depth, whose entries carry an id, and
// every such list is a kind: the table and the document cannot drift apart.
func TestEveryIDKindIsAListOfIdentifiedEntries(t *testing.T) {
	kinds := map[string]IDKind{}
	for k := range IDKinds() {
		kinds[k.List()] = k
		if got, ok := IDKindOfList(k.List()); !ok || got != k {
			t.Errorf("%s: its list %q reads back as %v", k, k.List(), got)
		}
	}
	lists := map[string]bool{}
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type)
	walk = func(typ reflect.Type) {
		typ = deref(typ)
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		seen[typ] = true
		for _, f := range fieldsOf(typ).list {
			elem := deref(f.typ)
			if elem.Kind() == reflect.Slice {
				elem = deref(elem.Elem())
				if elem.Kind() != reflect.Struct {
					continue
				}
				if _, ok := fieldsOf(elem).index["id"]; ok {
					lists[f.name] = true
					if _, ok := kinds[f.name]; !ok {
						t.Errorf("the document's %s carry ids, and no id kind names them", f.name)
					}
				}
			}
			walk(elem)
		}
	}
	walk(reflect.TypeFor[Document]())
	if len(lists) != len(kinds) {
		t.Errorf("%d id kinds for %d lists of identified entries", len(kinds), len(lists))
	}
}

// An id kind outside the table refuses visibly, never as an empty word.
func TestAnUnknownIDKindRefuses(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("an unknown id kind named a list")
		}
	}()
	_ = IDKind(0).List()
}
