// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstddef>
#include <cstdint>

struct alignas(32) Boundary { std::uint8_t tag; };
union alignas(std::array<Boundary, 2>) Payload {
  alignas(std::uint64_t) std::int16_t code;
  std::uint64_t timestamp;
};
union MemberAligned {
  alignas(16) std::int16_t code;
  std::uint64_t timestamp;
};
struct alignas(Payload) Packet { std::uint16_t value; };

static_assert(alignof(Payload) == 32 && sizeof(Payload) == 32);
static_assert(alignof(MemberAligned) == 16 && sizeof(MemberAligned) == 16);
static_assert(alignof(Packet) == 32 && sizeof(Packet) == 32);
static_assert(offsetof(Payload, code) == 0 && offsetof(Payload, timestamp) == 0);

extern "C" std::uint64_t referenceUnionAlignment() noexcept {
  const Payload empty{};
  if (empty.code != 0) return 0;
  Payload payload{.timestamp = 42};
  const auto before = payload.timestamp;
  payload.code = -7;
  const auto magnitude = static_cast<std::uint64_t>(-static_cast<std::int64_t>(payload.code));
  payload.timestamp = before + 5;
  MemberAligned member;
  member.code = 6;
  return alignof(Payload) + sizeof(Payload) + alignof(MemberAligned) + sizeof(MemberAligned) +
      alignof(Packet) + sizeof(Packet) + before + magnitude + payload.timestamp + member.code;
}

#if __STDC_HOSTED__
#include <iostream>
int main() {
  std::cout << referenceUnionAlignment() << '\n';
}
#endif
