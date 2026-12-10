// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>
#include <cstdint>
#include <iostream>

struct Payload {
  std::uint8_t tag;
  std::uint64_t words[3];
  bool flags[3];
  std::uint16_t totals[4];
  std::uint8_t trailer;
};
struct Frame { std::uint8_t epoch; Payload block; std::uint32_t retire; };

Frame update(Frame frame, std::int64_t index, std::uint64_t word) {
  frame.block.words[static_cast<std::uint64_t>(index) % 3] = word;
  frame.block.flags[2] = true;
  return frame;
}

std::uint64_t readWord(Frame frame, std::int64_t index) {
  return frame.block.words[static_cast<std::uint64_t>(index) % 3];
}
std::uint64_t writeValue() { std::cout << "301\n"; return 41; }
std::int64_t writeIndex() { std::cout << "302\n"; return 1; }
Frame returnedFrame(Frame frame) { std::cout << "303\n"; return frame; }
std::int64_t readIndex() { std::cout << "304\n"; return 2; }

std::uint64_t result() {
  const Frame original{
    .epoch = 7,
    .block = {.tag = 2, .words = {UINT64_MAX, 11}, .flags = {true}, .totals = {}, .trailer = 13},
    .retire = 21,
  };
  const Frame empty{};
  Frame copy = update(original, 1, 23);
  copy.block.words[static_cast<std::uint64_t>(writeIndex()) % 3] = writeValue();
  copy.block.words[0] = 17;
  copy.block.totals[3] = 65535;
  const auto temporary = returnedFrame(update(original, 2, 19)).block.words[static_cast<std::uint64_t>(readIndex()) % 3];
  if (original.block.words[0] != UINT64_MAX || original.block.words[1] != 11 ||
      original.block.words[2] != 0 || original.block.flags[2] || !copy.block.flags[0] ||
      copy.block.flags[1] || !copy.block.flags[2] || empty.block.flags[0] ||
      empty.block.words[2] != 0 || original.block.totals[3] != 0) {
    return 0;
  }
  std::cout << sizeof(Frame) << '\n' << alignof(Frame) << '\n' << offsetof(Frame, block.words) << '\n'
            << offsetof(Frame, block.flags) << '\n' << offsetof(Frame, block.trailer) << '\n';
  return copy.block.words[0] + readWord(copy, 1) + temporary + copy.block.totals[3] +
    copy.block.tag + copy.block.trailer + copy.retire + copy.epoch;
}

int main() { std::cout << result() << '\n'; }
