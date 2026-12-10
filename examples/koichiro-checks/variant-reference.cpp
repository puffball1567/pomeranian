// @koichiro file
// @spatial file
// @initcheck file
#include <bit>
#include <cstdint>
#include <iostream>
#include <limits>
#include <type_traits>
#include <vector>

template<class T> struct Read { bool ok; T value; };

template<class T, class Index>
static Read<T> read(const std::vector<T>& values, Index index) {
  if constexpr (std::is_signed_v<Index>) {
    if (index < 0) return {};
  }
  const auto position = static_cast<std::uint64_t>(index);
  if (position >= values.size()) return {};
  return {true, values.at(static_cast<std::size_t>(position))};
}

int main() {
  const std::vector<std::int64_t> values{0, 42};
  const std::vector<bool> flags{false, true};
  const std::vector<double> samples{-0.0, 1.5};
  const std::vector<std::int64_t> empty;
  const auto hit = read(values, 1);
  const auto zero = read(values, 0);
  const auto negative = read(values, -1);
  const auto huge = read(values, std::numeric_limits<std::uint64_t>::max());
  const auto absent = read(empty, 0);
  const auto off = read(flags, std::uint8_t{0});
  const auto missing = read(flags, std::uint8_t{2});
  const auto signedZero = read(samples, 0);
  const auto missingSample = read(samples, 2);
  const auto answer = hit.ok && zero.ok && zero.value == 0
    && !negative.ok && negative.value == 0
    && !huge.ok && huge.value == 0 && !absent.ok && absent.value == 0
    && off.ok && !off.value && !missing.ok && !missing.value
    && signedZero.ok && std::bit_cast<std::uint64_t>(signedZero.value) == (std::uint64_t{1} << 63)
    && !missingSample.ok && std::bit_cast<std::uint64_t>(missingSample.value) == 0
    ? hit.value : 0;
  std::cout << answer << '\n';
}
