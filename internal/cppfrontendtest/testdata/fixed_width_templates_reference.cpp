// @koichiro
#include <cstdint>
#include <iostream>
#include <limits>
#include <type_traits>

template<class T>
T wrapping_add(T left, T right) {
  using Unsigned = std::make_unsigned_t<T>;
  using Work = std::common_type_t<unsigned, Unsigned>;
  const auto sum = Work(Unsigned(left)) + Work(Unsigned(right));
  return static_cast<T>(sum);
}

int main() {
  const auto i8 = wrapping_add<std::int8_t>(std::numeric_limits<std::int8_t>::max(), 1);
  const auto i16 = wrapping_add<std::int16_t>(std::numeric_limits<std::int16_t>::max(), 1);
  const auto i32 = wrapping_add<std::int32_t>(std::numeric_limits<std::int32_t>::max(), 1);
  const auto i64 = wrapping_add<std::int64_t>(std::numeric_limits<std::int64_t>::max(), 1);
  const auto u8 = wrapping_add<std::uint8_t>(std::numeric_limits<std::uint8_t>::max(), 2);
  const auto u16 = wrapping_add<std::uint16_t>(std::numeric_limits<std::uint16_t>::max(), 2);
  const auto u32 = wrapping_add<std::uint32_t>(std::numeric_limits<std::uint32_t>::max(), 2);
  const auto u64 = wrapping_add<std::uint64_t>(std::numeric_limits<std::uint64_t>::max(), 2);
  std::cout << std::int64_t(i8) << ' ' << std::int64_t(i16) << ' ' << std::int64_t(i32) << ' ' << i64 << '\n'
            << std::uint64_t(u8) << ' ' << std::uint64_t(u16) << ' ' << std::uint64_t(u32) << ' ' << u64 << '\n'
            << std::boolalpha << (wrapping_add<std::int64_t>(-2, 1) < 0) << ' '
            << (0.5f + 0.5f == 1.0f) << ' ' << (true == true) << '\n';
}
