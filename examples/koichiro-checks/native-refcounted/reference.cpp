// @koichiro file
// @spatial file
// @initcheck file
#include <array>
#include <cstddef>
#include <cstdint>
#include <iostream>
#include <memory>

std::uint64_t read_value(const std::shared_ptr<const std::uint64_t>& source, bool empty) {
  const std::shared_ptr<const std::uint64_t> share = source;
  return empty ? 0 : *share;
}

template <std::size_t N>
std::uint64_t read_buffer(const std::array<std::uint64_t, N>& input) {
  if constexpr (N == 0) {
    return 0;
  } else {
    return read_value(std::make_shared<const std::uint64_t>(input.front()), N == 1);
  }
}

int main() {
  const auto regular = read_buffer(std::array<std::uint64_t, 2>{42, 99});
  const auto singleton = read_buffer(std::array<std::uint64_t, 1>{13});
  const auto empty = read_buffer(std::array<std::uint64_t, 0>{});
  std::cout << (singleton == 0 && empty == 0 ? regular : 0) << '\n';
}
