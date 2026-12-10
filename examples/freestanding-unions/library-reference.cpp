// @koichiro file
// @spatial file
// @initcheck file
// @typecheck file
#include <cstdint>
#include <cstdio>

extern "C" std::uint64_t unionValue(std::uint8_t arm, std::int16_t left, std::uint64_t right) noexcept;

namespace {
struct Reading {
  unsigned char tag;
  union { std::int16_t left; std::uint64_t right; } payload;
};

// @variant(item->payload.left: item->tag == 1)
// @variant(item->payload.right: item->tag == 2)
std::uint64_t read(const Reading* item) {
  if (item->tag == 1) return static_cast<std::uint64_t>(item->payload.left);
  if (item->tag == 2) return item->payload.right;
  return 0;
}

bool agrees(std::uint8_t arm, std::int16_t left, std::uint64_t right) {
  const auto value = arm == 1 ? Reading{1, {.left = left}} : Reading{2, {.right = right}};
  return unionValue(arm, left, right) == read(&value);
}
}

int main() {
  if (!agrees(1, INT16_MIN, UINT64_MAX) || !agrees(1, INT16_MAX, 0) ||
      !agrees(1, 0, 42) || !agrees(1, -1, 42) || !agrees(0, -1, UINT64_MAX) ||
      !agrees(2, -1, 0) || !agrees(255, INT16_MIN, 42) || !agrees(0, INT16_MAX, 128)) {
    return 1;
  }
  std::puts("Runtime union inputs match handwritten C++");
}
