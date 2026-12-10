package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendAtomicCompareExchangeAndFences(t *testing.T) {
	root := writeSourceModules(t, map[string]string{
		"main.pome": `function result(): int64 {
  let counter: int32 = 20;
  const initial = atomicCompareExchange(counter, 20, 21, "acq_rel");
  if (!initial.exchanged || initial.observed != int32(20)) { return 1; }
  atomicThreadFence("release");
  const staged = atomicCompareExchange(counter, atomicFetchAdd(counter, 1, "relaxed") + 2,
      atomicFetchAdd(counter, 1, "relaxed") + 20, "release");
  if (!staged.exchanged || staged.observed != int32(23)) { return 2; }
  atomicSignalFence("seq_cst");
  const failed = atomicCompareExchange(counter, 0, 99, "relaxed", "seq_cst");
  const weak = atomicCompareExchangeWeak(counter, 0, 99, "acq_rel", "acquire");
  if (failed.exchanged || failed.observed != int32(42) || weak.exchanged || weak.observed != int32(42)) { return 3; }
  let wide: uint64 = 18446744073709551615;
  const changed = atomicCompareExchange(wide, uint64(18446744073709551615), uint64(42), "seq_cst");
  if (!changed.exchanged || changed.observed != uint64(18446744073709551615)) { return 4; }
  return int64(atomicLoad(counter, "acquire")) + int64(atomicLoad(wide, "relaxed"));
}`,
		"reference.cpp": `// @koichiro file
// @spatial file
// @initcheck file
#include <atomic>
#include <cstdint>
#include <iostream>
#include <limits>

int main() {
  std::atomic<std::int32_t> counter{20};
  std::int32_t expected = 20;
  if (!counter.compare_exchange_strong(expected, 21, std::memory_order_acq_rel) || expected != 20) return 1;
  std::atomic_thread_fence(std::memory_order_release);
  expected = counter.fetch_add(1, std::memory_order_relaxed) + 2;
  auto desired = counter.fetch_add(1, std::memory_order_relaxed) + 20;
  if (!counter.compare_exchange_strong(expected, desired, std::memory_order_release) || expected != 23) return 2;
  std::atomic_signal_fence(std::memory_order_seq_cst);
  expected = 0;
  if (counter.compare_exchange_strong(expected, 99, std::memory_order_relaxed, std::memory_order_seq_cst) || expected != 42) return 3;
  expected = 0;
  if (counter.compare_exchange_weak(expected, 99, std::memory_order_acq_rel, std::memory_order_acquire) || expected != 42) return 3;
  constexpr auto maximum = std::numeric_limits<std::uint64_t>::max();
  std::atomic<std::uint64_t> wide{maximum};
  auto wide_expected = maximum;
  if (!wide.compare_exchange_strong(wide_expected, 42) || wide_expected != maximum) return 4;
  std::cout << counter.load(std::memory_order_acquire) + wide.load(std::memory_order_relaxed) << '\n';
}`,
	})
	checkAtomicNativeReference(t, root, "84\n")
}

func TestCPPFrontendAtomicCompareExchangeAndFenceRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, c := range []struct{ name, body, message string }{
		{"release failure", `atomicCompareExchange(x,1,2,"seq_cst","release");`, "failure order requires"},
		{"acq-rel failure", `atomicCompareExchangeWeak(x,1,2,"seq_cst","acq_rel");`, "failure order requires"},
		{"mixed compare type", `atomicCompareExchange(x,uint32(1),2,"seq_cst");`, "operand must have the storage type"},
		{"excess orders", `atomicCompareExchange(x,1,2,"seq_cst","acquire","relaxed");`, "up to two memory orders"},
		{"dynamic fence order", `const order = "acquire"; atomicThreadFence(order);`, "string literal"},
		{"fence arity", `atomicSignalFence("seq_cst","acquire");`, "exactly one memory order"},
		{"void fence value", `const fence = atomicThreadFence("seq_cst");`, "void call cannot be used as a value"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, diagnostics, err := invoke(t, frontend, "function result(): int64 {let x: int64 = 1;"+c.body+"return x;}")
			if err == nil || !strings.Contains(diagnostics, c.message) {
				t.Fatalf("got %v %q, want %q", err, diagnostics, c.message)
			}
		})
	}
}
