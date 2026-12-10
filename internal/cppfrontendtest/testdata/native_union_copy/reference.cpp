// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>

union alignas(64) Payload {
  std::int16_t code;
  std::uint64_t timestamp;
  bool ready;
};

static std::uint64_t input(std::uint64_t seed) noexcept { return seed + 1; }

static std::uint64_t exercise(bool mode) noexcept {
  Payload original{.timestamp = input(40)};
  const Payload saved = original;
  original.code = -7;
  Payload peer;
  peer = original;
  const Payload distinct = peer;
  peer.timestamp = 77;

  Payload joined;
  if (mode) {
    original.ready = true;
    joined = original;
  } else {
    original.ready = false;
    joined = original;
  }

  Payload fromBlock;
  { fromBlock = saved; }
  return saved.timestamp + static_cast<std::uint64_t>(-static_cast<std::int64_t>(distinct.code)) +
      peer.timestamp + fromBlock.timestamp + (joined.ready ? 1 : 0);
}

extern "C" std::uint64_t referenceUnionCopy() noexcept {
  return exercise(true) * 10 + exercise(false);
}

#if __STDC_HOSTED__
#include <iostream>
int main() {
  std::cout << referenceUnionCopy() << '\n';
}
#endif
