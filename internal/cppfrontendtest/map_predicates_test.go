package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendMapPredicates(t *testing.T) {
	checkArrayEditFixture(t, "map_predicates", "map-partition", 828, "1 1 1 1 1 1 2 1 7 10 20 90 90 90 2 0 30 0 40 50 90 90 90 42\n")
}

func TestCPPFrontendMapPredicateRejections(t *testing.T) {
	for _, tc := range []struct{ expression, diagnostic string }{
		{`table.filter()`, "one callback"},
		{`mapPartition(1, (v: int64): boolean => v > 0)`, "requires Map<K,V>"},
		{`table.filter((v: uint64): boolean => v > 0)`, "(value[, key]) => boolean"},
		{`table.partition((v: int64, k: int64): boolean => v > k)`, "(value[, key]) => boolean"},
		{`table.filter((v: int64): int64 => v)`, "(value[, key]) => boolean"},
		{`table.filter((v: int64, k: string, n: int64): boolean => v > n)`, "(value[, key]) => boolean"},
		{`table.partition(table2.get("unset").value)`, "proven non-null callback"},
		{`mapFilter<int64>(table, (v: int64): boolean => v > 0)`, "without type arguments"},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			const prefix = `function result():int64{
				const table = new Map<string,int64>();
				const table2 = new Map<string,(value:int64)=>boolean>();`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.expression+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid Map predicate accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
