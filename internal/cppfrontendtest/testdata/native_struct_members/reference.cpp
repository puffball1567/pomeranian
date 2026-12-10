// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>
#include <iostream>

struct Header { std::uint8_t mode; std::uint64_t stamp; };
struct Meta { Header header; bool valid; float sample; };
struct Frame { std::uint8_t code; Meta meta; Header spare; };

Frame rewrite(Frame frame, std::uint64_t stamp) {
  frame.meta.header.stamp = stamp;
  frame.meta.valid = true;
  return frame;
}

std::uint64_t result() {
  const Frame original{
    .code = 254,
    .meta = {.header = {.mode = 3, .stamp = UINT64_MAX}, .sample = -1.25f},
  };
  Frame updated = rewrite(original, 23);
  const Frame empty{};
  if (empty.meta.valid || empty.meta.header.stamp != 0 || empty.meta.sample != 0 ||
      original.meta.valid || original.meta.header.stamp != UINT64_MAX ||
      !updated.meta.valid || updated.meta.sample != -1.25f) {
    return 0;
  }
  updated.spare = updated.meta.header;
  updated.meta.header.mode = 9;
  const Header saved = updated.meta.header;
  updated.meta.header = {.stamp = 2};
  const auto temporary = rewrite({.meta = {.header = {.stamp = 77}}}, 19).meta.header.stamp;
  return updated.code + updated.spare.mode + updated.spare.stamp +
    saved.mode + saved.stamp + updated.meta.header.stamp + temporary +
    sizeof(Frame) + alignof(Frame) + offsetof(Frame, meta.header.stamp) + offsetof(Frame, spare.mode);
}

int main() { std::cout << result() << '\n'; }
