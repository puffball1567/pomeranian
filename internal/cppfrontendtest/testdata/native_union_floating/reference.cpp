// @koichiro file
// @spatial file
// @initcheck file
#include <bit>
#include <cstddef>
#include <cstdint>
#include <iostream>

union alignas(32) Sample {
  float narrow;
  double wide;
  std::uint64_t code;
};

static std::uint64_t result() {
  const Sample empty{};
  Sample sample{.narrow = std::bit_cast<float>(std::uint32_t{0x80000000})};
  const Sample snapshot = sample;
  sample.wide = std::bit_cast<double>(std::uint64_t{0x7ff8000000001234});
  Sample peer;
  peer = sample;
  sample.code = 29;

  std::uint64_t checks = 0;
  if (std::bit_cast<std::uint32_t>(empty.narrow) == 0) checks += 1;
  if (std::bit_cast<std::uint32_t>(snapshot.narrow) == 0x80000000) checks += 2;
  if (std::bit_cast<std::uint64_t>(peer.wide) == 0x7ff8000000001234) checks += 4;
  try {
    peer.wide = 0.5;
    throw std::int64_t{8};
  } catch (std::int64_t code) {
    if (peer.wide == 0.5) checks += static_cast<std::uint64_t>(code);
  }
  if (peer.wide == 0.5) checks += 16;
  return checks * 10000 + sample.code + sizeof(Sample) * 100 +
      alignof(Sample) + offsetof(Sample, wide);
}

int main() { std::cout << result() << '\n'; }
