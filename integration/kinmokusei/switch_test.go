package kirbridge

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestSourceBridgeSwitchDifferential(t *testing.T) {
	checkNativeDifferential(t, "switch.km", "switch_oracle.go", "int64", controlBoundaryValues(9811), 20)
}

func TestBridgeSwitchBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64 { switch(int64(0)) { default {} default {} } return 0; }`,
		`function result():int64 { switch(int64(0)) { case 0 {} case 0 {} } return 0; }`,
		`function result():int64 { switch(int8(0)) { case 128 {} } return 0; }`,
		`function result():int64 { switch(uint8(0)) { case -1 {} } return 0; }`,
		`function result():int64 { switch(int64(0)) { case true {} } return 0; }`,
		`function result():int64 { switch(int64(0)) { default { fallthrough; } } return 0; }`,
		`function result():int64 { switch(int64(0)) { case 0 { return 1; fallthrough; } default { return 2; } } }`,
		`function result():int64 { switch(int64(0)) { default { continue; } } return 0; }`,
		`function result():int64 { switch(int64(0)) { default { break; return 2; } } return 0; }`,
		`function result():int64 { switch(int64(0)) { case 0 { let x:int64=1; } default { return x; } } return 0; }`,
		`function result():int64 { switch(int64(0)) { default { break; } } }`,
		`function result():int64 { switch(int64(0)) { case 0 { return 1; } } }`,
		`function result():int64 { switch(0) { default { return 1; } } }`,
	} {
		rejectControlSource(t, source)
	}
}

// Stable boundary sets are shared test data, not production lowering rules.
func controlBoundaryValues(seed int64) []int64 {
	values := []int64{0, 1, -1, 2, 3, 4, 7, 8, 15, 16, 31, 32, 127, 128, -128, 255, 256, 32767, -32768, 65535, 65536, 2147483647, -2147483648, 4294967295, 4294967296, 9223372036854775807, -9223372036854775808}
	rng := rand.New(rand.NewSource(seed))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	return values
}

func rejectControlSource(t *testing.T, source string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "invalid.km")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := CheckAndLower([]string{path}, "result")
	if err == nil || len(m.Functions) != 0 {
		t.Fatalf("invalid control source accepted: %s; %v", source, err)
	}
}
