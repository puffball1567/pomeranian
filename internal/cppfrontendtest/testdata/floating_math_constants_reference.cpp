// @koichiro file
#include <array>
#include <bit>
#include <cmath>
#include <cstddef>
#include <cstdint>
#include <iostream>
#include <limits>

template<class T, class UInt>
T neighbor(T value, T target) {
  if (std::isnan(value) || std::isnan(target)) {
    return std::numeric_limits<T>::quiet_NaN();
  }
  if (value == target) {
    return target;
  }
  if (value == T{0}) {
    return std::copysign(std::numeric_limits<T>::denorm_min(), target);
  }
  const UInt bits = std::bit_cast<UInt>(value);
  const bool increase_bits = (value < target) == (value > T{0});
  return std::bit_cast<T>(increase_bits ? bits + UInt{1} : bits - UInt{1});
}

template<class T, class UInt>
void write_row(UInt a, UInt b, UInt canonical_nan) {
  const T value = std::bit_cast<T>(a);
  const T target = std::bit_cast<T>(b);
  constexpr T infinity = std::numeric_limits<T>::infinity();
  const std::array results{
      std::fabs(value), std::floor(value), std::ceil(value),
      std::trunc(value), std::round(value), std::copysign(value, target),
      neighbor<T, UInt>(value, target), neighbor<T, UInt>(value, infinity),
      neighbor<T, UInt>(value, -infinity)};
  for (std::size_t i = 0; i < results.size(); ++i) {
    if (i != 0) {
      std::cout << ' ';
    }
    const T result = results[i];
    std::cout << (std::isnan(result) ? canonical_nan : std::bit_cast<UInt>(result));
  }
  std::cout << '\n';
}

int main() {
  unsigned width = 0;
  std::uint64_t a = 0;
  std::uint64_t b = 0;
  while (std::cin >> width >> a >> b) {
    if (width == 32) {
      write_row<float, std::uint32_t>(
          static_cast<std::uint32_t>(a), static_cast<std::uint32_t>(b), 0x7fc00000);
    } else if (width == 64) {
      write_row<double, std::uint64_t>(a, b, 0x7ff8000000000000ULL);
    } else {
      return 1;
    }
  }
}
