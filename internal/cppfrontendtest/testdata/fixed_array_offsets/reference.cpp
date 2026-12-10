// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>

struct alignas(16) Sample {
  std::uint8_t tag;
  std::uint16_t words[2];
};
struct Envelope {
  std::uint8_t head;
  std::array<std::array<std::uint32_t, 3>, 2> samples;
};

template<class T> std::uintptr_t address(const T& object) noexcept {
  return reinterpret_cast<std::uintptr_t>(&object);
}

extern "C" std::uint64_t referenceArrayOffsets() noexcept {
  const std::array<std::array<std::uint16_t, 3>, 2> matrix{};
  const std::array<std::array<Sample, 3>, 2> grid{};
  const Envelope envelope{};
  const std::array<Sample, 1> first{};
  const auto matrixOffset = address(matrix[1][2]) - address(matrix);
  const auto rowOffset = address(grid[1]) - address(grid);
  const auto sampleOffset = address(grid[1][2]) - address(grid);
  const auto gridWordOffset = address(grid[1][2].words[1]) - address(grid);
  const auto envelopeOffset = address(envelope.samples[1][2]) - address(envelope);
  const auto firstWordOffset = address(first[0].words[0]) - address(first);
  if (matrixOffset != 10 || rowOffset != 48 || sampleOffset != 80 || gridWordOffset != 84 ||
      envelopeOffset != 24 || firstWordOffset != 2) return 0;
  return matrixOffset + rowOffset + sampleOffset + gridWordOffset + envelopeOffset + firstWordOffset;
}

#if __STDC_HOSTED__
#include <iostream>
int main() {
  std::cout << referenceArrayOffsets() << '\n';
}
#endif
