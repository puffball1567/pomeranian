// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <bit>
#include <cstdint>

struct Key {
  std::int16_t position[2];
  std::uint32_t id;
};
struct Snapshot {
  Key key;
  std::uint8_t lanes[12];
};
struct alignas(4) Words { std::uint32_t values[5]; };
using Bytes = std::array<std::uint8_t, 20>;

extern "C" std::uint64_t referenceBitCast() noexcept {
  const Snapshot value{{{-2, 4660}, 3735928559u},
      {0, 255, 17, 34, 51, 68, 85, 102, 119, 136, 153, 170}};
  const auto bytes = std::bit_cast<Bytes>(value);
  const auto restored = std::bit_cast<Snapshot>(bytes);
  const auto words = std::bit_cast<Words>(restored);
  if (bytes != std::bit_cast<Bytes>(words)) return 0;
  const auto key = std::bit_cast<Key>(std::bit_cast<std::uint64_t>(restored.key));
  const auto allOnes = std::bit_cast<Key>(UINT64_MAX);
  if (key.position[0] != -2 || key.position[1] != 4660 || key.id != 3735928559u ||
      allOnes.position[0] != -1 || allOnes.position[1] != -1 || allOnes.id != UINT32_MAX) {
    return 0;
  }
  std::uint64_t digest = 0;
  std::uint64_t weight = 1;
  for (const auto byte : bytes) {
    digest += byte * weight;
    ++weight;
  }
  return digest;
}

#if __STDC_HOSTED__
#include <iostream>
int main() {
  const auto digest = referenceBitCast();
  std::cout << digest << '\n';
}
#endif
