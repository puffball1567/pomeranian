package kir

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestSharedBoxesKoichiro(t *testing.T) {
	binary := os.Getenv("KIR_KOICHIRO")
	if binary == "" {
		t.Skip("KIR_KOICHIRO not configured; frontend integration requires its own mandatory gate")
	}
	cpp, err := EmitCPP(sharedTestModule())
	if err != nil {
		t.Fatal(err)
	}
	cpp = append([]byte("// @koichiro\n"), cpp...)
	cpp = append(cpp, []byte(`
struct Snapshot {bool ok;std::int64_t value;};
int main(){auto a=kir_make_shared<std::int64_t>(7);auto b=alias(a);auto w=observe(b);
const auto present=kir_shared_read<Snapshot>(a);const auto same=kir_shared_equal(a,b);
a={};b={};const auto expired=kir_weak_read<Snapshot>(w);
return present.ok&&same&&!expired.ok?0:1;}
`)...)
	path := filepath.Join(t.TempDir(), "shared.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, binary, "--format=json", path, "--", "-std=c++20").Output()
	var report struct {
		Findings []json.RawMessage `json:"findings"`
		Coverage struct {
			UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
		} `json:"coverage"`
	}
	if err != nil || json.Unmarshal(out, &report) != nil || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
		t.Fatalf("shared Koichiro contracts: %v %s", err, out)
	}
}
