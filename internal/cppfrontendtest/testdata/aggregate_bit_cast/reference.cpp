// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <bit>
#include <cstdint>

using Matrix = std::array<std::array<std::uint16_t, 3>, 2>;
using Payload = std::array<Matrix, 4>;
using Words = std::array<std::uint32_t, 12>;
using Bytes = std::array<std::uint8_t, 48>;

extern "C" std::uint64_t referenceBitCast() noexcept {
  const Payload data{{
      {{{1, 258, 65535}, {65280, 0, 42}}},
      {{{255, 256, 257}, {4096, 513, 512}}},
      {{{3, 9, 27}, {81, 243, 729}}},
      {{{65534, 300, 12345}, {54321, 150, 400}}},
  }};
  const auto words = std::bit_cast<Words>(data);
  const auto bytes = std::bit_cast<Bytes>(words);
  if (std::bit_cast<Payload>(bytes) != data) return 0;
  const auto signedValues = std::bit_cast<std::array<std::int32_t, 1>>(UINT32_MAX);
  if (signedValues.front() != -1 || std::bit_cast<std::uint32_t>(signedValues) != UINT32_MAX) return 0;

  std::uint64_t digest = 0;
  std::uint64_t weight = 1;
  for (const auto byte : bytes) digest += byte * weight++;
  return digest;
}

#if __STDC_HOSTED__
#include <iostream>
int main() {
  std::cout << referenceBitCast() << '\n';
}
#endif
