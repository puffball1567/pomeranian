package cppfrontendtest

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"testing"
)

func goUTF8ReplacementSize(bytes, needle, replacement, matches, capacity uint64) (bool, uint64) {
	removed := new(big.Int).Mul(new(big.Int).SetUint64(needle), new(big.Int).SetUint64(matches))
	input := new(big.Int).SetUint64(bytes)
	if removed.Cmp(input) > 0 {
		return false, 0
	}
	size := new(big.Int).Sub(input, removed)
	size.Add(size, new(big.Int).Mul(new(big.Int).SetUint64(replacement), new(big.Int).SetUint64(matches)))
	if size.Cmp(new(big.Int).SetUint64(capacity)) > 0 {
		return false, 0
	}
	return true, size.Uint64()
}

func TestCPPFrontendTextUTF8ReplaceSize(t *testing.T) {
	cpp, _ := dynamicAlgorithmTraceCPP(t, utf8ReplaceEffects)
	harness := `
#include <iostream>
int main() {
  std::uint64_t bytes=0, needle=0, replacement=0, matches=0, capacity=0;
  while (std::cin >> bytes >> needle >> replacement >> matches >> capacity) {
    std::uint64_t size=123;
    const bool ok=kir_utf8_replacement_size(bytes,needle,replacement,matches,capacity,size);
    std::cout << ok << ' ' << size << '\n';
  }
}
`
	edges := []uint64{0, 1, 2, 127, math.MaxInt64, math.MaxInt64 + 1, math.MaxUint64 - 1, math.MaxUint64}
	var input, want strings.Builder
	count := 0
	for _, bytes := range edges {
		for _, needle := range edges {
			for _, replacement := range edges {
				for _, matches := range edges {
					for _, capacity := range edges {
						fmt.Fprintln(&input, bytes, needle, replacement, matches, capacity)
						ok, total := goUTF8ReplacementSize(bytes, needle, replacement, matches, capacity)
						status := 0
						if ok {
							status = 1
						}
						fmt.Fprintln(&want, status, total)
						count++
					}
				}
			}
		}
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, harness...)), input.String(), want.String(),
		[]string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("%d bounded-size cases match arbitrary-precision Go arithmetic", count)
}
