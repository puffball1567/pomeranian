package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendAtomicIntegerWidthsAndTraits(t *testing.T) {
	var source strings.Builder
	source.WriteString(`type Flag = boolean;
function result(): int64 {
  let flag: Flag = false;
  if (atomicLoad(flag, "acquire")) { return 1; }
  atomicStore(flag, true, "release");
  if (!atomicExchange(flag, false, "seq_cst")) { return 2; }
  const success = atomicCompareExchange(flag, false, true, "acq_rel");
  const mismatch = atomicCompareExchangeWeak(flag, false, false, "acquire");
  if (!success.exchanged || success.observed || mismatch.exchanged || !mismatch.observed || !flag) { return 3; }
  return (atomicIsAlwaysLockFree<Flag>() ? 100 : 0) + atomicRequiredAlignment<Flag>()`)
	integers := []struct{ name, maximum, minimum string }{
		{"int8", "127", "-128"}, {"uint8", "255", "0"},
		{"int16", "32767", "-32768"}, {"uint16", "65535", "0"},
		{"int32", "2147483647", "-2147483648"}, {"uint32", "4294967295", "0"},
		{"int64", "9223372036854775807", "-9223372036854775808"}, {"uint64", "18446744073709551615", "0"},
	}
	for _, integer := range integers {
		fmt.Fprintf(&source, " + Check_%s()", integer.name)
	}
	source.WriteString(";\n}\n")
	for _, integer := range integers {
		fmt.Fprintf(&source, `function Check_%[1]s(): int64 {
  staticAssert(atomicRequiredAlignment<%[1]s>() >= alignOf<%[1]s>());
  let bits: %[1]s = 12;
  if (atomicFetchOr(bits, 3, "relaxed") != %[1]s(12)) { return -1; }
  if (atomicFetchAnd(bits, 10, "acquire") != %[1]s(15)) { return -1; }
  if (atomicFetchXor(bits, %[1]s(bits + 1), "acq_rel") != %[1]s(10)) { return -1; }
  const changed = atomicCompareExchange(bits, 1, 40, "release");
  if (!changed.exchanged || changed.observed != %[1]s(1) || bits != %[1]s(40)) { return -1; }
  let edge: %[1]s = %[2]s;
  const first = atomicFetchAdd(edge, 1, "seq_cst");
  const second = atomicFetchSub(edge, 1, "release");
  if (first != %[1]s(%[2]s) || second != %[1]s(%[3]s) || atomicLoad(edge, "acquire") != first) { return -1; }
  return (atomicIsAlwaysLockFree<%[1]s>() ? 100 : 0) + atomicRequiredAlignment<%[1]s>();
}
`, integer.name, integer.maximum, integer.minimum)
	}
	checkAtomicNativeReference(t, writeSourceModules(t, map[string]string{
		"main.pome": source.String(), "reference.cpp": atomicIntegerWidthsCPP,
	}), "931\n")
}

const atomicIntegerWidthsCPP = `// @koichiro file
// @spatial file
// @initcheck file
#include <atomic>
#include <cstdint>
#include <iostream>
#include <limits>

template<class T> auto traits() {
  static_assert(std::atomic_ref<T>::required_alignment >= alignof(T));
  return (std::atomic_ref<T>::is_always_lock_free ? 100 : 0) +
      static_cast<std::int64_t>(std::atomic_ref<T>::required_alignment);
}

template<class T> std::int64_t check_integer() {
  std::atomic<T> bits{12};
  if (bits.fetch_or(3, std::memory_order_relaxed) != 12) return -1;
  if (bits.fetch_and(10, std::memory_order_acquire) != 15) return -1;
  const auto mask = static_cast<T>(bits.load(std::memory_order_relaxed) + 1);
  if (bits.fetch_xor(mask, std::memory_order_acq_rel) != 10) return -1;
  T expected{1};
  if (!bits.compare_exchange_strong(expected, 40, std::memory_order_release) || expected != 1 || bits.load() != 40) return -1;
  constexpr auto maximum = std::numeric_limits<T>::max();
  std::atomic<T> edge{maximum};
  const auto original = edge.fetch_add(1);
  const auto wrapped = edge.fetch_sub(1, std::memory_order_release);
  if (original != maximum || wrapped != std::numeric_limits<T>::min() || edge.load(std::memory_order_acquire) != original) return -1;
  return traits<T>();
}

int main() {
  std::atomic<bool> flag{false};
  if (flag.load(std::memory_order_acquire)) return 1;
  flag.store(true, std::memory_order_release);
  if (!flag.exchange(false)) return 2;
  bool expected = false;
  if (!flag.compare_exchange_strong(expected, true, std::memory_order_acq_rel) || expected ||
      flag.compare_exchange_weak(expected, false, std::memory_order_acquire) || !expected || !flag.load()) return 3;
  std::cout << traits<bool>() + check_integer<std::int8_t>() + check_integer<std::uint8_t>() +
      check_integer<std::int16_t>() + check_integer<std::uint16_t>() + check_integer<std::int32_t>() +
      check_integer<std::uint32_t>() + check_integer<std::int64_t>() + check_integer<std::uint64_t>() << '\n';
}`

func TestCPPFrontendAtomicIntegerWidthsAndTraitRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, c := range []struct{ name, body, message string }{
		{"boolean add", `let x = false; atomicFetchAdd(x, true, "relaxed");`, "fetch operations require integer"},
		{"boolean bitwise", `let x = false; atomicFetchXor(x, true, "relaxed");`, "fetch operations require integer"},
		{"boolean integer store", `let x = false; atomicStore(x, uint8(1), "release");`, "operand must have the storage type"},
		{"different widths", `let x: uint8 = 1; atomicFetchAnd(x, uint16(1), "acq_rel");`, "operand must have the storage type"},
		{"bitwise order", `let x: uint8 = 1; atomicFetchOr(x, 2, "unordered");`, "memory order requires"},
		{"missing type", `atomicIsAlwaysLockFree();`, "atomic trait requires"},
		{"float query", `atomicRequiredAlignment<float64>();`, "atomic trait requires"},
		{"value argument", `atomicIsAlwaysLockFree<uint8>(uint8(1));`, "atomic trait requires"},
		{"static runtime access", `let x: boolean = true; staticAssert(atomicLoad(x, "relaxed"));`, "requires a boolean constant/layout expression"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, diagnostic, err := invoke(t, frontend, "function result(): int64 {"+c.body+"return 0;}")
			if err == nil || !strings.Contains(diagnostic, c.message) {
				t.Fatalf("got %v %q, want %q", err, diagnostic, c.message)
			}
		})
	}
}
