package kir

import (
	"strings"
	"testing"
)

func TestCPPListSnapshotAndProof(t *testing.T) {
	f := cppBorrowScalarFunction()
	f.CPPList = &CPPListContract{NodeType: "Cell", Link: "tail", Head: "first"}
	const native = `inline std::int64_t checked_borrow_weighted(std::int64_t bias,
  const std::int64_t* input, std::size_t count, std::int64_t scale,
  bool negative) noexcept {
  struct Cell {
    std::int64_t score;
    Cell* tail;
  };
  Cell *first = nullptr, *active = nullptr, *successor = nullptr;
  std::int64_t score = 0;
  for (active = first; active != nullptr; active = successor) {
    successor = active->tail;
    score += active->score;
    std::free(active);
  }
  return score;
}
`
	alias := f
	alias.Name = "alias"
	snapshot, err := cppListSnapshot(native, []Function{f, alias})
	if err != nil || strings.Count(snapshot, "/* @drains(first) */ for") != 1 ||
		strings.Count(snapshot, "// @list Cell { link: tail }") != 1 {
		t.Fatalf("expected one annotated drain and type declaration: %v\n%s", err, snapshot)
	}
	for _, rewrite := range []string{"successor = nullptr;", "active = successor;", "std::free(successor);", "break;"} {
		changed := strings.Replace(native, "score += active->score;", rewrite, 1)
		if _, err := cppListSnapshot(changed, []Function{f}); err == nil {
			t.Errorf("accepted altered drain: %s", rewrite)
		}
	}

	evidence := *f.CPPList
	f.koichiroBorrow = &cppBorrowProof{binding: cppBorrowBinding(f), evidence: CPPBorrowEvidence{List: &evidence}}
	module := Module{Functions: []Function{f}}
	if !module.NeedsSourceKoichiro() {
		t.Fatal("the list contract must require a generated-source check")
	}
	records, err := CPPImportEvidence(module)
	if err != nil || len(records) != 1 || *records[0].List != evidence {
		t.Fatalf("wrong list evidence: %v %v", records, err)
	}
	records[0].List.Link = "different"
	if f.koichiroBorrow.evidence.List.Link != "tail" {
		t.Fatal("an evidence response can mutate private evidence")
	}
	f.CPPList.Link = "different"
	if validateCPPBorrowProof(f) == nil {
		t.Fatal("changed link field reused an earlier verification")
	}
}

func TestCPPListTypeCollision(t *testing.T) {
	f := cppBorrowScalarFunction()
	f.CPPList = &CPPListContract{NodeType: "Cell", Link: "tail", Head: "first"}
	g := cppBorrowScalarFunction()
	g.CPPList = f.CPPList
	g.ForeignCPP.Symbol = "different"
	if validateCPPListBindings([]Function{f, g}) == nil {
		t.Fatal("two adapters registered the same native node type")
	}
}
