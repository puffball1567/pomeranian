// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>

union Payload {
  std::uint64_t ticks;
  bool valid;
};

extern "C" std::uint64_t referenceUnionSwitchProbe(std::uint64_t key) noexcept {
  Payload value{.valid = true};
  Payload input{.ticks = 3};
  switch (key) {
    case 0:
      input.ticks = 11;
      [[fallthrough]];
    case 1:
      value.ticks = input.ticks + 7;
      if (key == 0) { { break; } }
      value.ticks += 4;
      break;
    case 2:
      while (value.valid) { value.valid = false; break; }
      switch (input.ticks) { case 3: break; }
      value.ticks = 33;
      break;
    case 3:
      value.valid = false;
      return 43;
    default:
      value.ticks = 55;
  }
  const Payload snapshot = value;
  if (key == 1) {
    value.valid = false;
    return snapshot.ticks + 100;
  }
  return value.ticks + 1;
}

static std::uint64_t continueFromSwitch() noexcept {
  std::uint64_t index = 0;
  std::uint64_t total = 0;
  while (index < 3) {
    [[maybe_unused]] Payload payload{.valid = true};
    ++index;
    switch (index) {
      case 1: continue;
      default: payload.ticks = index; break;
    }
    total += payload.ticks;
  }
  return total;
}

extern "C" std::uint64_t referenceUnionSwitch() noexcept {
  return referenceUnionSwitchProbe(0) + referenceUnionSwitchProbe(1) + referenceUnionSwitchProbe(2) +
      referenceUnionSwitchProbe(3) + referenceUnionSwitchProbe(4) + continueFromSwitch();
}

#if __STDC_HOSTED__
#include <iostream>
int main() { std::cout << referenceUnionSwitch() << '\n'; }
#endif
