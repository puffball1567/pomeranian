package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendMapCheckedWrites(t *testing.T) {
	checkArrayEditFixture(t, "map_checked_write", "map-exchange", 1077, "70 80 90 0 0 2 1 42 70 80 90 42\n")
}

func TestCPPFrontendMapCheckedWriteRejections(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{`table.insertIfAbsent(1)`, "a Map, a key and a value"},
		{`table.exchange(1, 2, 3)`, "a Map, a key and a value"},
		{`table.replace(uint8(1), 2)`, "Map key type mismatch"},
		{`table.exchange(1, false)`, "Map value type mismatch"},
		{`mapExchange(0, 1, 2)`, "requires Map<K,V>"},
		{`mapReplace<int64>(table, 1, 2)`, "without type arguments"},
		{`table.insertIfAbsent?.(1, 2)`, "optional source call requires a callable target"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			const prefix = `function result():int64{const table = new Map<int64,int64>();`
			data, diagnostic, err := invoke(t, buildFrontend(t), prefix+tc.source+`;return 42;}`)
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("invalid Map write accepted or misdiagnosed: %v %s %s", err, diagnostic, data)
			}
		})
	}
}
