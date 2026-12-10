// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <bit>
#include <cstdint>
#include <iostream>

struct Key {
  std::int16_t lo;
  std::int16_t hi;
  std::uint32_t id;

  bool operator==(const Key&) const = default;
};

int main() {
  const std::array<Key, 2> keys{{{-2, 4660, 26}, {42, -32768, UINT32_MAX}}};
  const auto words = std::bit_cast<std::array<std::uint32_t, 4>>(keys);
  const auto copy = std::bit_cast<std::array<Key, 2>>(words);
  if (copy != keys) return 1;
  std::uint64_t digest = 0;
  std::uint64_t weight = 1;
  for (const auto word : words) digest += word * weight++;
  std::cout << digest << '\n';
}
