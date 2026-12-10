// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <atomic>
#include <bit>
#include <cstdint>
#include <cstdio>
#include <limits>
#include <type_traits>

#define DECLARE_CAS(type, suffix)                                            \
  extern "C" std::uint8_t cas_##suffix(type, type, type, std::uint8_t, type, \
                                       type, std::uint8_t) noexcept
DECLARE_CAS(std::int8_t, i8);
DECLARE_CAS(std::int16_t, i16);
DECLARE_CAS(std::int32_t, i32);
DECLARE_CAS(std::int64_t, i64);
DECLARE_CAS(std::uint8_t, u8);
DECLARE_CAS(std::uint16_t, u16);
DECLARE_CAS(std::uint32_t, u32);
DECLARE_CAS(std::uint64_t, u64);
DECLARE_CAS(std::uint8_t, boolean);
#undef DECLARE_CAS

extern "C" std::uint32_t floatBits32(std::uint32_t) noexcept;
extern "C" std::uint64_t floatBits64(std::uint64_t) noexcept;
extern "C" std::uint8_t floatByte32(std::uint32_t, std::uint8_t) noexcept;
extern "C" std::uint8_t floatByte64(std::uint64_t, std::uint8_t) noexcept;
extern "C" std::uint8_t booleanBits(std::uint8_t) noexcept;
extern "C" std::uint8_t casEvaluatedDesired(std::int64_t) noexcept;

namespace {
template<class T> struct CasInput {
  T initial;
  T expected;
  T desired;
};

template<class T, class Invoke>
std::uint32_t check_cas(const CasInput<T>& input, Invoke invoke) {
  alignas(std::atomic_ref<T>::required_alignment) T storage = input.initial;
  const std::atomic_ref<T> ref(storage);
  for (std::uint8_t mode = 0; mode != 5; ++mode) {
    ref.store(input.initial);
    T expected = input.expected;
    bool changed = false;
    switch (mode) {
      case 0: changed = ref.compare_exchange_strong(expected, input.desired); break;
      case 1: changed = ref.compare_exchange_strong(expected, input.desired, std::memory_order_release); break;
      case 2: changed = ref.compare_exchange_strong(expected, input.desired, std::memory_order_acq_rel,
                                                     std::memory_order_consume); break;
      case 3: changed = ref.compare_exchange_weak(expected, input.desired, std::memory_order_acquire,
                                                   std::memory_order_relaxed); break;
      case 4: changed = ref.compare_exchange_strong(expected, expected, std::memory_order_acquire); break;
    }
    if (invoke(input.initial, input.expected, input.desired, mode, expected, ref.load(), changed) != 1) return 0;
  }
  return 5;
}

template<class T, class Invoke>
std::uint32_t check_type(Invoke invoke) {
  const T low = std::numeric_limits<T>::min();
  const T high = std::numeric_limits<T>::max();
  const CasInput<T> inputs[] = {
    {low, low, high}, {low, high, high}, {high, high, low},
    {high, T{0}, low}, {T{1}, T{1}, T{0}}, {T{1}, T{0}, high},
  };
  std::uint32_t count = 0;
  for (const auto& input : inputs) count += check_cas(input, invoke);
  return count;
}

bool check_evaluated_desired(std::int64_t initial) {
  alignas(std::atomic_ref<std::int64_t>::required_alignment) std::int64_t storage = initial;
  const std::atomic_ref<std::int64_t> ref(storage);
  std::int64_t expected = initial + 1;
  const auto changed = ref.compare_exchange_strong(expected, ref.fetch_add(1) + 2);
  return changed && expected == initial + 1 && ref.load() == initial + 2;
}

template<class Float, class UInt, class Bits, class Byte, std::size_t N>
std::uint32_t check_bits(const std::array<UInt, N>& inputs, Bits get_bits, Byte get_byte) {
  std::uint32_t count = 0;
  for (const auto input : inputs) {
    const auto value = std::bit_cast<Float>(input);
    const auto bytes = std::bit_cast<std::array<std::uint8_t, sizeof(Float)>>(value);
    if (get_bits(input) != std::bit_cast<UInt>(value)) return 0;
    ++count;
    for (std::uint8_t index = 0; index < bytes.size(); ++index) {
      if (get_byte(input, index) != bytes.at(index)) return 0;
      ++count;
    }
  }
  return count;
}
}

int main() {
  auto cas = check_type<std::int8_t>(cas_i8) + check_type<std::int16_t>(cas_i16) +
             check_type<std::int32_t>(cas_i32) + check_type<std::int64_t>(cas_i64) +
             check_type<std::uint8_t>(cas_u8) + check_type<std::uint16_t>(cas_u16) +
             check_type<std::uint32_t>(cas_u32) + check_type<std::uint64_t>(cas_u64);
  for (const auto input : {CasInput<bool>{false, false, true}, {false, true, true},
                          {true, true, false}, {true, false, false}}) {
    cas += check_cas(input, cas_boolean);
  }
  if (check_evaluated_desired(7) && casEvaluatedDesired(7) == 1) ++cas;
  const std::array<std::uint32_t, 8> inputs32{
    0, 0x80000000U, 1, 0x007fffffU, 0x7f800000U, 0xff800000U, 0x7fc01234U, 0x7f7fffffU,
  };
  const std::array<std::uint64_t, 8> inputs64{
    0, 0x8000000000000000ULL, 1, 0x000fffffffffffffULL, 0x7ff0000000000000ULL,
    0xfff0000000000000ULL, 0x7ff8123456789abcULL, 0x7fefffffffffffffULL,
  };
  const auto bits = check_bits<float>(inputs32, floatBits32, floatByte32) +
                    check_bits<double>(inputs64, floatBits64, floatByte64);
  if (cas != 261 || bits != 112 ||
      booleanBits(0) != std::bit_cast<std::uint8_t>(false) ||
      booleanBits(1) != std::bit_cast<std::uint8_t>(true)) return 1;
  std::printf("%u atomic cases and %u representation checks match C++\n", cas, bits + 2);
}
