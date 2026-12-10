// @koichiro
// @spatial
// @initcheck
#include <array>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <map>
#include <string>
#include <vector>

using Table = std::map<std::int64_t, std::vector<std::string>>;
struct Bundle {
  Table table;
  std::vector<std::int64_t> nums;
  std::vector<bool> flags;
};

static Bundle pack(std::int64_t seed) {
  const std::string prefix("payload-01234567890123456789\0\xff", 30);
  const auto value = prefix + std::to_string(seed);
  return {{{seed, {value}}, {seed + 1, {"tail"}}}, {seed, seed + 2}, {seed % 2 == 0, true}};
}

static void number(std::uint64_t value) { std::cout << value << ' '; }

static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

static void evaluate(std::int64_t seed) {
  const auto data = pack(seed);
  auto rest = data.table;
  const auto value = rest.at(seed);
  number(rest.erase(seed) == 1);
  bytes(value.at(0));
  number(rest.size());
  number(data.table.size());
  number(static_cast<std::uint64_t>(data.nums.at(0)));
  number(data.flags.at(0));
  const std::array<Bundle, 2> both{pack(seed), pack(seed + 1)};
  number(static_cast<std::uint64_t>(both.at(1).nums.at(0)));

  auto first = std::vector<std::int64_t>{seed};
  const auto second = first;
  first.at(0) = 42;
  number(static_cast<std::uint64_t>(first.at(0)));
  number(static_cast<std::uint64_t>(second.at(0)));
  const auto later = pack(seed);
  const auto saved = later.table;
  number(saved.size());
  number(later.table.contains(seed));
  number(Table{}.size());
  number(saved.contains(seed));
}

int main() {
  for (std::int64_t seed = -192; seed < 192; ++seed) evaluate(seed);
  std::cout << 42 << '\n';
}
