// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstddef>
#include <cstdint>

struct alignas(32) Boundary { std::uint8_t tag; };
struct alignas(0) alignas(4) alignas(std::array<Boundary, 3>) alignas(16) Packet {
  std::uint8_t tag;
  alignas(1) alignas(std::uint64_t) alignas(2) std::uint32_t lanes[2];
  alignas(0) alignas(0) std::uint16_t tail;
};
struct alignas(64) alignas(Boundary) alignas(8) Reverse { std::uint8_t tag; };
struct alignas(0) alignas(0) Default { std::uint64_t value; };

static_assert(alignof(Packet) == 32 && sizeof(Packet) == 32);
static_assert(offsetof(Packet, lanes) == 8 && offsetof(Packet, tail) == 16);
static_assert(alignof(Reverse) == 64 && alignof(Default) == alignof(std::uint64_t));

extern "C" std::uint64_t referenceMultipleAlignments() noexcept {
  const Packet packet{1, {7, 19}, 2};
  return alignof(Packet) + sizeof(Packet) + offsetof(Packet, lanes) + offsetof(Packet, tail) +
      alignof(Reverse) + alignof(Default) + packet.tag + packet.lanes[1] + packet.tail;
}

#if __STDC_HOSTED__
#include <iostream>
int main() {
  std::cout << referenceMultipleAlignments() << '\n';
}
#endif
