// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>

union Payload {
  std::uint64_t ticks;
  bool ready;
};

static std::uint64_t restored(std::uint64_t limit) noexcept {
  Payload current{.ticks = 0};
  while (current.ticks < limit) {
    const auto next = current.ticks + 1;
    current.ready = true;
    switch (next) {
      case 2: current.ticks = next; continue;
    }
    if (next == 4) { current.ticks = next; break; }
    const Payload saved{.ticks = next};
    current = saved;
  }
  return current.ticks;
}

static std::uint64_t changed(std::uint64_t key) noexcept {
  Payload current{.ticks = 3};
  while (true) {
    switch (key) {
      case 0: current.ready = false; break;
      default: current.ready = true; break;
    }
    if (key == 2) return 17;
    break;
  }
  const Payload saved = current;
  if (saved.ready) return 7;
  return 3;
}

static std::uint64_t counted(std::uint64_t limit) noexcept {
  Payload current{.ticks = 0};
  for (std::uint64_t i = 0; i < limit; ++i) {
    const auto progress = current.ticks + 1;
    current.ready = true;
    if (i == 0) { current.ticks = progress; continue; }
    current.ticks = progress + 1;
  }
  while (false) { current.ready = true; break; }
  return current.ticks;
}

static std::uint64_t repeated(std::uint64_t limit) noexcept {
  Payload current{.ticks = 1};
  do {
    const auto next = current.ticks + 1;
    current.ready = true;
    current.ticks = next;
  } while (current.ticks < limit);
  return current.ticks;
}

extern "C" std::uint64_t referenceUnionLoops() noexcept {
  return restored(0) + restored(3) + restored(9) + changed(0) + changed(1) +
      changed(2) + counted(0) + counted(3) + repeated(3);
}

#if __STDC_HOSTED__
#include <iostream>
int main() { std::cout << referenceUnionLoops() << '\n'; }
#endif
