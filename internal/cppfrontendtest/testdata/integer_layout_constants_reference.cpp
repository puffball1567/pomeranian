// @koichiro file
#include <algorithm>
#include <bit>
#include <cmath>
#include <cstdint>
#include <iostream>
#include <string>

using Wide = __int128_t;
using UnsignedWide = __uint128_t;

Wide integer(const std::string& text) {
  return text.starts_with('-') ? Wide(std::stoll(text)) : Wide(std::stoull(text));
}

void print(Wide value) {
  if (value < 0) std::cout << static_cast<std::int64_t>(value);
  else std::cout << static_cast<std::uint64_t>(value);
}

void checked(bool ok, Wide value) {
  std::cout << ok << ' ';
  print(ok ? value : 0);
}

void alignment(std::uint64_t value, std::uint64_t boundary, std::uint64_t maximum) {
  UnsignedWide ceiling = 1;
  while (ceiling < value) ceiling *= 2;
  const bool ceiling_fits = ceiling <= maximum;
  checked(ceiling_fits, ceiling_fits ? static_cast<Wide>(ceiling) : 0);
  std::cout << ' ';
  unsigned factors = 0;
  for (auto remaining = boundary; remaining != 0; remaining /= 2) factors += remaining % 2;
  if (factors != 1) {
    std::cout << "false 0 false 0 false\n";
    return;
  }
  const UnsignedWide down = UnsignedWide(value / boundary) * boundary;
  const UnsignedWide up = down == value ? down : down + boundary;
  checked(up <= maximum, static_cast<Wide>(up));
  std::cout << ' ';
  checked(true, static_cast<Wide>(down));
  std::cout << ' ' << (down == value) << '\n';
}

void floating(long double input, Wide minimum, Wide maximum) {
  const auto truncated = std::trunc(input);
  const bool fits = std::isfinite(truncated) && truncated >= static_cast<long double>(minimum) &&
      truncated <= static_cast<long double>(maximum);
  checked(fits, fits ? static_cast<Wide>(truncated) : 0);
  std::cout << '\n';
}

int main() {
  std::cout << std::boolalpha;
  char mode{};
  while (std::cin >> mode) {
    if (mode == 'a') {
      std::uint64_t value{}, boundary{}, maximum{};
      if (!(std::cin >> value >> boundary >> maximum)) return 1;
      alignment(value, boundary, maximum);
      continue;
    }
    std::string low, high, input;
    if (!(std::cin >> low >> high >> input)) return 1;
    const auto minimum = integer(low), maximum = integer(high);
    if (mode == 'i') {
      const auto value = integer(input);
      checked(minimum <= value && value <= maximum, value);
      std::cout << ' ';
      print(std::clamp(value, minimum, maximum));
      std::cout << '\n';
    } else if (mode == 'f') {
      floating(std::bit_cast<float>(static_cast<std::uint32_t>(std::stoull(input))), minimum, maximum);
    } else if (mode == 'd') {
      floating(std::bit_cast<double>(static_cast<std::uint64_t>(std::stoull(input))), minimum, maximum);
    } else {
      return 1;
    }
  }
}
