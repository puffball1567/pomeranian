package kir

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkArrayForeignDifferential(t *testing.T, m Module, oracleFile string, selectors int, seed int64, libraries ...string) {
	t.Helper()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(cpp)
	cpp = append(cpp, []byte("\n#include <cstdio>\nstatic void report(std::uint32_t v){std::printf(\"%u %u %u\\n\",v,void_calls::trace(),void_calls::calls());}\nint main(){report(kir_result());unsigned s,m;while(std::scanf(\"%u %u\",&s,&m)==2)report(v_evaluate(s,m));}\n")...)
	values := []uint32{0, 1, 2, 3, 7, 15, 31, 127, 128, 255, 256, 65535, 65536, 2147483647, 2147483648, 4294967295}
	rng := rand.New(rand.NewSource(seed))
	for i := 0; i < 64; i++ {
		values = append(values, rng.Uint32())
	}
	var input strings.Builder
	for _, v := range values {
		for mode := 0; mode < selectors; mode++ {
			fmt.Fprintf(&input, "%d %d\n", v, mode)
		}
	}
	oracle := filepath.Join(t.TempDir(), "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, oracleFile).CombinedOutput(); err != nil {
		t.Fatalf("oracle: %v %s", err, out)
	}
	want, stderr, err := foreignRun(t, oracle, input.String())
	if err != nil || bytes.Count(want, []byte("\n")) != len(values)*selectors+1 {
		t.Fatalf("oracle count/execution: %v %s", err, stderr)
	}
	runForeignNativeMatrix(t, cpp, input.String(), want, append([]string{"testdata/void_calls.cpp"}, libraries...)...)
	t.Logf("%d inputs plus entry; array evaluation order, state, rolling trace and call count; KIR %s; C++ sha256:%x", len(values)*selectors, summary.Digest, digest)
}
