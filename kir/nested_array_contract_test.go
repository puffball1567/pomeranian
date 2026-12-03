package kir

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNestedArrayForeignHeaderContract(t *testing.T) {
	m := nestedArrayForeignModule()
	if _, err := EmitGo(m, "main"); err == nil || !strings.Contains(err.Error(), "C ABI") {
		t.Fatalf("foreign array bypassed Go C ABI boundary: %v", err)
	}
	for _, compiler := range []string{"c++", "clang++"} {
		if _, err := exec.LookPath(compiler); err != nil {
			t.Skipf("%s unavailable", compiler)
		}
		for _, tc := range []struct {
			name, signature string
			accepted        bool
		}{
			{"exact", "Matrix change(Matrix, std::uint32_t) noexcept;", true},
			{"overload", "Matrix change(Matrix, std::uint32_t) noexcept; Matrix change(Matrix, std::uint64_t) noexcept;", true},
			{"reference parameter", "Matrix change(const Matrix&, std::uint32_t) noexcept;", false},
			{"mutable reference", "Matrix change(Matrix&, std::uint32_t) noexcept;", false},
			{"reference result", "Matrix& change(Matrix, std::uint32_t) noexcept;", false},
			{"throwing", "Matrix change(Matrix, std::uint32_t);", false},
			{"wrong dimension", "Matrix change(std::array<std::array<std::uint32_t,2>,3>, std::uint32_t) noexcept;", false},
			{"wrong leaf", "Matrix change(std::array<std::array<std::uint64_t,3>,2>, std::uint32_t) noexcept;", false},
			{"wrong result", "std::array<std::uint32_t,6> change(Matrix, std::uint32_t) noexcept;", false},
		} {
			t.Run(compiler+"/"+tc.name, func(t *testing.T) {
				cpp, err := EmitCPP(m)
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				header := "#pragma once\n#include <array>\n#include <cstdint>\nnamespace nested_arrays {using Matrix=std::array<std::array<std::uint32_t,3>,2>;Matrix make(std::uint32_t) noexcept;" + tc.signature + "}\n"
				if err := os.WriteFile(filepath.Join(dir, "nested_arrays.hpp"), []byte(header), 0600); err != nil {
					t.Fatal(err)
				}
				source := filepath.Join(dir, "generated.cpp")
				if err := os.WriteFile(source, cpp, 0600); err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				out, err := exec.CommandContext(ctx, compiler, "-std=c++20", "-fsyntax-only", "-Itestdata", source).CombinedOutput()
				if ctx.Err() != nil {
					t.Fatal(ctx.Err())
				}
				if (err == nil) != tc.accepted {
					t.Fatalf("accepted=%v want=%v: %v %s", err == nil, tc.accepted, err, out)
				}
			})
		}
	}
}
