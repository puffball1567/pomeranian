// @koichiro
#include <algorithm>
#include <cstdint>
#include <iostream>
#include <numeric>

// Widen before arithmetic so the oracle can check representability after
// evaluating the mathematical result, including the largest unsigned LCM.
using Wide = __int128_t;
using UnsignedWide = __uint128_t;

template<class T>
void row(T lower, T upper, T input, T other) {
  const Wide a = input, b = other, minimum = lower, maximum = upper;
  const Wide magnitude = a < 0 ? -a : a;
  const Wide other_magnitude = b < 0 ? -b : b;
  const auto checked = [minimum, maximum](Wide result, bool valid = true) {
    const bool ok = valid && minimum <= result && result <= maximum;
    std::cout << ok << ' ' << (ok ? static_cast<T>(result) : T{}) << ' ';
  };
  checked(b == 0 ? 0 : a / b, b != 0);
  checked(b == 0 ? 0 : a % b, b != 0);
  checked(-a);
  checked(magnitude);
  std::cout << static_cast<T>(std::clamp(-a, minimum, maximum)) << ' '
            << static_cast<T>(std::clamp(magnitude, minimum, maximum)) << ' '
            << static_cast<T>(a + (b - a) / 2) << ' ';
  const auto gcd = std::gcd(static_cast<std::uint64_t>(magnitude),
                            static_cast<std::uint64_t>(other_magnitude));
  checked(gcd);
  const UnsignedWide product = gcd == 0 ? 0 : UnsignedWide(magnitude) * UnsignedWide(other_magnitude) / gcd;
  const bool fits = product <= UnsignedWide(maximum);
  std::cout << fits << ' ' << (fits ? static_cast<T>(product) : T{}) << '\n';
}

template<class T>
bool read_row() {
  T lower{}, upper{}, a{}, b{};
  if (!(std::cin >> lower >> upper >> a >> b)) return false;
  row(lower, upper, a, b);
  return true;
}

int main() {
  std::cout << std::boolalpha;
  char domain{};
  while (std::cin >> domain) {
    if (domain == 'i') {
      if (!read_row<std::int64_t>()) return 1;
    } else {
      if (!read_row<std::uint64_t>()) return 1;
    }
  }
}
