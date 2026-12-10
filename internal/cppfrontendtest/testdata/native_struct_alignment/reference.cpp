// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>

struct alignas(64) Packet {
  std::uint8_t tag;
  alignas(16) std::uint16_t items[2];
  std::uint32_t count;
};

struct Frame {
  std::uint8_t prefix;
  Packet packets[2];
  alignas(32) std::uint8_t tail;
};

struct alignas(32) Empty {};
struct Ordinary { std::uint64_t value; };

static_assert(sizeof(Packet) == 64 && alignof(Packet) == 64);
static_assert(offsetof(Packet, items) == 16 && offsetof(Packet, count) == 20);
static_assert(sizeof(Frame) == 256 && alignof(Frame) == 64);
static_assert(offsetof(Frame, packets[1].items[1]) == 146 && offsetof(Frame, tail) == 192);
static_assert(sizeof(Empty) == 32 && alignof(Ordinary) == alignof(std::uint64_t));

static Packet update(Packet packet, std::uint64_t index) noexcept {
  if (index < 2) packet.items[index] = 37;
  return packet;
}

extern "C" std::uint64_t referenceAlignment() noexcept {
  const Frame original{.prefix = 0, .packets = {{.tag = 0, .items = {5, 0}, .count = 0}}, .tail = 0};
  auto copy = original;
  copy.packets[1] = update(original.packets[0], 1);
  if (original.packets[0].items[1] != 0 || original.packets[0].count != 0 ||
      copy.packets[1].items[0] != 5 || copy.tail != 0) {
    return 0;
  }
  return std::uint64_t{copy.packets[1].items[1]} + original.packets[0].items[0];
}

#if __STDC_HOSTED__
#include <iostream>
int main() {
  const auto value = referenceAlignment();
  std::cout << value << '\n';
}
#endif
