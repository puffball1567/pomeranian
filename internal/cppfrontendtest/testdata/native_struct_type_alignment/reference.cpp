// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstddef>
#include <cstdint>

struct alignas(32) Boundary { std::uint8_t tag; };
struct alignas(Boundary) Carrier { std::uint8_t tag; };
struct alignas(std::array<Carrier, 4>) Packet {
  std::uint8_t tag;
  alignas(std::uint64_t) std::uint16_t words[2];
};

static_assert(alignof(Packet) == alignof(Boundary));
static_assert(sizeof(Packet) == alignof(Boundary));
static_assert(offsetof(Packet, words) == alignof(std::uint64_t));

extern "C" std::uint64_t referenceTypeAlignment() noexcept {
  const Packet packet{7, {3, 52}};
  return alignof(Packet) + sizeof(Packet) + offsetof(Packet, words[1]) + packet.tag + packet.words[1];
}

#if __STDC_HOSTED__
#include <iostream>

int main() {
  std::cout << referenceTypeAlignment() << '\n';
}
#endif
