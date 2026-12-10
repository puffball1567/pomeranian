// @koichiro
#include <cmath>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <limits>
#include <locale>

std::int64_t mark(const char* text, std::int64_t value) {
  std::cout << text;
  return value;
}

int main() {
  std::cout.imbue(std::locale::classic());
  std::cout << std::boolalpha << 42 << '\n' << true << ' ' << false << '\n';
  std::cout << +INT8_MIN << ' ' << INT16_MIN << ' ' << INT32_MIN << ' ' << INT64_MIN << '\n';
  std::cout << +UINT8_MAX << ' ' << UINT16_MAX << ' ' << UINT32_MAX << ' ' << UINT64_MAX << '\n';
  const auto inf = std::numeric_limits<double>::infinity();
  std::cout << "float " << 0.1f << ' ' << std::setprecision(17) << 1.2345678901234567 << ' '
            << -0.0 << ' ' << inf << ' ' << -inf << ' ' << std::numeric_limits<double>::quiet_NaN() << '\n';
  std::cout << "generic " << +std::uint8_t{255} << '\n' << "generic " << 1.25f << '\n';
  std::cout.write("raw\x00\xff%", 6);
  std::cout << " 9 ;\n";
  const auto first = mark("A", 1);
  const auto second = mark("B", 2);
  std::cout << "order " << first << ' ' << second << '\n';
  std::cout << "saved string writer\nlocal " << 41 + 1 << '\n';
  std::cerr << "warning %s " << std::boolalpha << true << '\n';
  const auto third = mark("C", 7);
  const auto fourth = mark("D", 8);
  const bool written = static_cast<bool>(std::cerr << "status " << third << ' ' << fourth << '\n');
  std::cout << "written: " << written << '\n';
}

// @spatial
// @initcheck
