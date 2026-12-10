// @koichiro
#pragma once
#include <array>
#include <cstddef>
#include <cstdint>
#include <span>
#include <string>
#include <utility>

namespace mutable_span {
void reset() noexcept;
std::uint64_t calls() noexcept;
std::uint64_t next() noexcept;
void tick() noexcept;

template<class T, std::size_t Extent>
void rotate(std::span<T, Extent> values) noexcept {
  tick();
  if (values.size() < 2) return;
  T first = std::move(values.front());
  for (std::size_t i = 1; i < values.size(); ++i)
    values[i - 1] = std::move(values[i]);
  values.back() = std::move(first);
}
template<class T, std::size_t Extent>
void first(std::span<T, Extent> values, const T& value) noexcept {
  tick();
  if (!values.empty()) values.front() = value;
}
void ordered(std::uint64_t bias, std::span<std::uint8_t, 3> values,
             const std::uint8_t* input, std::size_t count) noexcept;
}
