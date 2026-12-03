#pragma once
#include <cstdint>
#include <cstddef>
#include <array>
namespace inout_test {
inline std::uint64_t calls = 0;
template<class T> void value(T* input, T bias) noexcept {
  ++calls; *input = static_cast<T>(*input / T(2) + bias / T(2));
}
template<class T> void reference(T& input, T bias) noexcept {
  ++calls; input = static_cast<T>(input / T(2) + bias / T(2));
}
template<class T> void buffer(T* input, std::size_t count, T bias) noexcept {
  ++calls;
  for (std::size_t i = 0; i < count; ++i)
    input[i] = static_cast<T>(input[i] / T(2) + bias / T(2));
}
template<class T> void partial(T* input, std::size_t count, T bias) noexcept {
  ++calls;
  if (count != 0) input[0] = static_cast<T>(input[0] / T(2) + bias / T(2));
}
template<class T> void uncounted(T* input, T bias) noexcept {
  ++calls;
  if (input != nullptr) input[0] = static_cast<T>(input[0] / T(2) + bias / T(2));
}
template<class T, std::size_t N> void array_reference(std::array<T, N>& input, T bias) noexcept {
  ++calls;
  for (auto& value : input)
    value = static_cast<T>(value / T(2) + bias / T(2));
}
template<class T> void reversed(T bias, T* input) noexcept {
  ++calls; *input = static_cast<T>(*input / T(2) + bias / T(2));
}
inline void reset() noexcept { calls = 0; }
inline std::uint64_t count() noexcept { return calls; }
}
