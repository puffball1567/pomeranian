// @koichiro
// @spatial
// @initcheck
#include <array>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <string>
#include <vector>

static void number(std::uint64_t value) { std::cout << value << ' '; }

static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

static std::vector<std::string> piece(std::uint64_t mark, const std::string& value) {
  number(mark);
  return {value};
}

static std::vector<bool> bits(std::int64_t seed) {
  return {seed % 2 == 0, seed % 3 == 0};
}

static void evaluate(std::int64_t seed) {
  const std::string prefix("owned-01234567890123456789\0\xff", 28);
  const std::vector<std::string> words{prefix + std::to_string(seed), std::string("A\0\xff", 3)};
  const std::array<std::string, 1> fixed{"fixed"};
  const auto middle = piece(1, "computed");
  const auto tail = piece(2, "tail");
  auto joined = words;
  for (const auto& word : middle) joined.push_back(word);
  joined.push_back(fixed.at(0));
  for (const auto& word : tail) joined.push_back(word);
  number(joined.size());
  for (const auto& word : joined) bytes(word);

  auto spread = words;
  spread.push_back(fixed.at(0));
  for (const auto& word : words) spread.push_back(word);
  auto changed = spread;
  changed.at(0) = "changed";
  bytes(changed.at(0));
  bytes(spread.at(0));
  bytes(words.at(0));

  auto flags = bits(seed);
  flags.push_back(true);
  for (bool flag : bits(seed + 1)) flags.push_back(flag);
  number(flags.size());
  for (bool flag : flags) number(flag);

  const std::vector<std::vector<std::string>> rows{{"tail"}, {}, words};
  number(rows.size());
  bytes(rows.at(2).at(0));

  const std::vector<std::int64_t> generic{seed, 42, 17};
  number(generic.size());
  number(generic.at(2));
}

int main() {
  for (std::int64_t seed = -64; seed < 64; ++seed) evaluate(seed);
  std::cout << 42 << '\n';
}
