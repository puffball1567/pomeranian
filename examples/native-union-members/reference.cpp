// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>
#include <cstdio>

extern "C" std::uint64_t source_fn_0() noexcept;

namespace {
union Payload {
  std::uint64_t timestamp;
  std::int16_t errorCode;
};

std::uint64_t reference() {
  Payload payload{.errorCode = -1};
  const auto initial = payload.errorCode;
  payload.timestamp = 42;
  Payload delayed;
  delayed.timestamp = 41;
  const Payload zeroed{};
  if (initial != -1 || delayed.timestamp != 41 || zeroed.timestamp != 0 ||
      offsetof(Payload, timestamp) != 0 || offsetof(Payload, errorCode) != 0 ||
      sizeof(Payload) != sizeof(std::uint64_t) ||
      alignof(Payload) != alignof(std::uint64_t)) return 0;
  return payload.timestamp;
}
}

int main() {
  const auto expected = reference();
  if (expected != 42 || source_fn_0() != expected) return 1;
  std::puts("Native union layout and member access match handwritten C++");
}
