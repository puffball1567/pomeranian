// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>

union Payload {
  std::uint64_t count;
  bool ready;
};

static std::uint64_t exercise(std::uint64_t limit) noexcept {
  Payload value{.count = 0};
  [[maybe_unused]] Payload scratch{.ready = false};
  while (value.count < limit) {
    scratch.ready = true;
    { value.count = value.count + 1; }
    if (value.count == 1) continue;
    scratch.count = value.count;
  }
  switch (value.count) {
    case 4:
      value.count = value.count + 8;
      [[fallthrough]];
    case 0:
      scratch.ready = true;
      value.count = value.count + 1;
      break;
    default:
      scratch.count = value.count;
      break;
  }
  const Payload snapshot = value;
  switch (value.count) {
    case 13:
      value.ready = true;
      break;
  }
  return snapshot.count;
}

extern "C" std::uint64_t referenceUnionRegions() noexcept {
  return exercise(4) * 100 + exercise(0);
}

#if __STDC_HOSTED__
#include <iostream>
int main() { std::cout << referenceUnionRegions() << '\n'; }
#endif
