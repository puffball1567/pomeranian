package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
)

func TestScalarUpdatesLowerCheckedSource(t *testing.T) {
	profile, err := loadTargetProfile(writeTargetProfile(t, targetProfileV3JSON(freestandingRuntimeJSON)))
	if err != nil {
		t.Fatal(err)
	}
	result, diagnostics := compileDir(filepath.Join("testdata", "p0_freestanding_cpp_updates"), &profile.Profile)
	if len(diagnostics) != 0 {
		t.Fatal(formatDiagnostics(diagnostics))
	}
	var inventory FreestandingIRModule
	if err := json.Unmarshal(result.FreestandingIR, &inventory); err != nil {
		t.Fatal(err)
	}
	if _, err := lowerKIR(inventory); err != nil {
		t.Fatal(err)
	}
}

func TestScalarUpdateNormalization(t *testing.T) {
	for _, tc := range []struct{ update, ordinary string }{
		{"x += 7", "x = x + 7"}, {"x -= 7", "x = x - 7"},
		{"x *= 7", "x = x * 7"}, {"x /= -1", "x = x / -1"}, {"x %= -1", "x = x % -1"},
		{"x &= 7", "x = x & 7"}, {"x |= 7", "x = x | 7"}, {"x ^= 7", "x = x ^ 7"},
		{"x &^= 7", "x = x &^ 7"}, {"x <<= uint8(33)", "x = x << uint8(33)"},
		{"x >>= uint8(33)", "x = x >> uint8(33)"}, {"x++", "x = x + 1"}, {"x--", "x = x - 1"},
	} {
		t.Run(tc.update, func(t *testing.T) {
			for _, scope := range []string{"%s; return x", "if %s; x > 0 { return x }; return x", "{ x := x; %s; if x != 0 { return x } }; return x"} {
				a, ok := checkedConditionalBody(t, fmt.Sprintf(scope, tc.update))
				if !ok {
					t.Fatalf("update rejected: %s", scope)
				}
				b, ok := checkedConditionalBody(t, fmt.Sprintf(scope, tc.ordinary))
				if !ok {
					t.Fatal("ordinary equivalent rejected")
				}
				left, err := json.Marshal(a)
				if err != nil {
					t.Fatal(err)
				}
				right, err := json.Marshal(b)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(left, right) {
					t.Fatalf("normalization differs:\n%s\n%s", left, right)
				}
				if scope == "%s; return x" {
					function := FreestandingIRFunction{Results: []FreestandingIRValue{{Type: "i32"}}, Body: a}
					_, err := directCFunctionBody(function, map[string]string{"x": "p0"}, map[string]string{"x": "i32"}, nil)
					if strings.Contains(tc.update, "&^=") {
						if err == nil || !strings.Contains(err.Error(), "operator &^ is unsupported") {
							t.Fatalf("Direct C bit-clear boundary changed: %v", err)
						}
					} else if err != nil {
						t.Fatalf("Direct C rejected normalized arithmetic: %v", err)
					}
				}
			}
		})
	}
}

func TestScalarUpdatesRejectAddressableAndNonIntegerTargets(t *testing.T) {
	for _, tc := range []struct{ parameters, body string }{
		{"a [1]int32", "a[0]++; return a[0]"},
		{"a [1]int32", "a[0] += 1; return a[0]"},
		{"p *int32", "*p++; return *p"},
		{"s struct{ v int32 }", "s.v += 1; return s.v"},
		{"f float32", "f++; return int32(f)"},
		{"s string", "s += \"y\"; return int32(len(s))"},
	} {
		if _, ok := checkedFunctionBody(t, tc.parameters, tc.body); ok {
			t.Fatalf("unsupported shape accepted: %s", tc.body)
		}
	}
}

func TestKIRScalarUpdateSourceDifferential(t *testing.T) {
	values := []uint64{0, 1, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1<<63 - 1, 1 << 63, ^uint64(0)}
	// Every width, exact-width and oversized shift, plus randomized operands.
	for _, shift := range []uint64{7, 8, 15, 16, 31, 32, 63, 64, 65, 255} {
		values = append(values, shift<<56|0x0081800180018081, shift<<56|0x0001000100010001)
	}
	rng := rand.New(rand.NewSource(12019))
	for i := 0; i < 64; i++ {
		values = append(values, rng.Uint64())
	}
	var input strings.Builder
	for _, value := range values {
		for path := 0; path < 8*13; path++ {
			fmt.Fprintf(&input, "%d %d\n", value, path)
		}
	}
	goHarness := "\nfunc main() { r:=bufio.NewReader(os.Stdin); w:=bufio.NewWriter(os.Stdout); defer w.Flush(); for { var v uint64; var p uint32; if _,err:=fmt.Fscan(r,&v,&p);err!=nil{return}; fmt.Fprintln(w,Evaluate(v,p)) } }\n"
	cppHarness := func(symbol string) string {
		return fmt.Sprintf("\n#include <cstdio>\nint main() { unsigned long long v; unsigned p; while (std::scanf(\"%%llu %%u\", &v, &p)==2) std::printf(\"%%llu\\n\", static_cast<unsigned long long>(%s(static_cast<std::uint64_t>(v),p))); }\n", symbol)
	}
	runKIRSourceDifferential(t, "p0_freestanding_cpp_updates", "cppupdates", input.String(), goHarness, cppHarness)
}
