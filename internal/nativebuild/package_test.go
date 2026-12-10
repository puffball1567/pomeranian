package nativebuild

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPackageChecksConfiguredUnitBeforeBuild(t *testing.T) {
	for _, mode := range []string{"accepted", "red", "checker-mutates"} {
		t.Run(mode, func(t *testing.T) {
			o, calls := fixture(t)
			o.Source.Library = "sample"
			tools := PackageTools{CMake: o.CXX, Ninja: o.CXX}
			t.Setenv("POMEC_NATIVE_CASE", mode)
			var log bytes.Buffer
			err := Package(context.Background(), o, tools, &log)
			want := []string{"frontend", "configure", "control", "check"}
			if mode == "accepted" {
				want = append(want, "build", "install")
				if err != nil {
					t.Fatal(err, log.String())
				}
				if info, err := os.Stat(o.Output); err != nil || !info.IsDir() {
					t.Fatal("accepted package did not publish its prefix")
				}
			} else {
				if err == nil {
					t.Fatal("failed gate was accepted")
				}
				if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
					t.Fatal("failed check published a prefix")
				}
			}
			if got := phases(t, calls); !reflect.DeepEqual(got, want) {
				t.Fatalf("phases = %v, want %v", got, want)
			}
			staging, err := filepath.Glob(filepath.Join(filepath.Dir(o.Output), ".pomec-package-*"))
			if err != nil || len(staging) != 0 {
				t.Fatal("package staging remained on disk", staging, err)
			}
		})
	}
}

func TestPackageRejectsUnqualifiedDependencyTargets(t *testing.T) {
	for _, value := range []string{"fmt", "fmt=fmt", "fmt=fmt::fmt;bad", "fmt)=fmt::fmt", "fmt=fmt::fmt\n"} {
		if _, err := parseTargets([]string{value}); err == nil {
			t.Fatalf("accepted %q", value)
		}
	}
	targets, err := parseTargets([]string{"fmt=fmt::fmt"})
	if err != nil || len(targets) != 1 || !strings.HasPrefix(targets[0].Target, "fmt::") {
		t.Fatalf("discarded valid dependency target: %v %v", targets, err)
	}
}
