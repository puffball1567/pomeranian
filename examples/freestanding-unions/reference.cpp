// @koichiro file
// @spatial file
// @initcheck file
// @typecheck file
#include <cstdint>
#include <cstdio>

extern "C" std::uint64_t source_fn_0() noexcept;

namespace {
struct Reading {
  unsigned char tag;
  union { std::int16_t left; std::uint64_t right; } payload;
};

struct Flag {
  unsigned char tag;
  union { bool left; bool right; } payload;
};

Reading choose(bool use_left, std::int16_t left, std::uint64_t right) {
  if (use_left) return Reading{1, {.left = left}};
  return Reading{2, {.right = right}};
}

// @variant(item->payload.left: item->tag == 1)
std::int16_t read_left(const Reading* item, bool& present) {
  present = false;
  if (item->tag == 1) {
    present = true;
    return item->payload.left;
  }
  return 0;
}

// @variant(item->payload.right: item->tag == 2)
std::uint64_t read_right(const Reading* item, bool& present) {
  present = false;
  if (item->tag == 2) {
    present = true;
    return item->payload.right;
  }
  return 0;
}

// @variant(item->payload.right: item->tag == 2)
bool read_flag(const Flag* item, bool& present) {
  present = false;
  if (item->tag == 2) {
    present = true;
    return item->payload.right;
  }
  return false;
}

std::uint64_t reference() {
  Reading reading = choose(true, INT16_MIN, 0);
  bool first = false, second = false;
  const auto signed_value = read_left(&reading, first);
  const auto inactive_right = read_right(&reading, second);
  if (reading.tag != 1 || !first || signed_value != INT16_MIN || second || inactive_right != 0) return 1;
  const Reading saved = reading;
  reading = choose(false, 0, UINT64_MAX);
  const auto unsigned_value = read_right(&reading, second);
  const auto inactive_left = read_left(&reading, first);
  if (reading.tag == 1 || !second || unsigned_value != UINT64_MAX || first || inactive_left != 0) return 2;
  if (read_left(&saved, first) != INT16_MIN) return 3;
  const Flag flag{2, {.right = false}};
  const bool flag_value = read_flag(&flag, second);
  if (!second || flag_value) return 4;
  return 42;
}
}

int main() {
  const auto result = reference();
  if (result != 42 || source_fn_0() != result) return 1;
  std::puts("Tagged unions match handwritten C++");
}
