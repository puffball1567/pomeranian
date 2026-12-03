#pragma once
#include "scalar_types.hpp"
#include <bit>
#include <charconv>
#include <cstdint>
#include <limits>
#include <stdexcept>
#include <string_view>

namespace source_frontend::constant_integer {
using Bits = std::uint64_t;
inline unsigned width(const std::string& type) {
  if (type == "bool") return 1;
  if (!integer_type(type)) throw std::runtime_error("constant evaluation requires a scalar type");
  return type.substr(1) == "8" ? 8 : type.substr(1) == "16" ? 16 : type.substr(1) == "32" ? 32 : 64;
}
inline Bits mask(const std::string& type) {
  const auto bits = width(type);
  return bits == 64 ? std::numeric_limits<Bits>::max() : (Bits(1) << bits) - 1;
}
inline bool negative(Bits value, const std::string& type) {
  return type.front() == 'i' && (value & (Bits(1) << (width(type) - 1))) != 0;
}
inline Bits extended(Bits value, const std::string& type) {
  return negative(value, type) ? value | ~mask(type) : value;
}
inline std::int64_t signed_value(Bits value, const std::string& type) {
  return std::bit_cast<std::int64_t>(extended(value, type));
}
inline Bits literal_bits(std::string_view text, const std::string& type) {
  if (text.empty()) throw std::runtime_error("invalid typed constant literal");
  const bool neg = text.front() == '-';
  if (neg) text.remove_prefix(1);
  Bits value = 0;
  const auto parsed = std::from_chars(text.data(), text.data() + text.size(), value);
  if (parsed.ec != std::errc{} || parsed.ptr != text.data() + text.size())
    throw std::runtime_error("invalid typed constant literal");
  return (neg ? Bits(0) - value : value) & mask(type);
}
inline Bits magnitude(Bits value, const std::string& type) {
  return negative(value, type) ? (Bits(0) - value) & mask(type) : value;
}
inline Bits division(Bits left, Bits right, const std::string& type, bool remainder) {
  if (right == 0) throw std::runtime_error("module constant division by zero");
  const auto a = magnitude(left, type), b = magnitude(right, type);
  const auto result = remainder ? a % b : a / b;
  const bool negate = remainder ? negative(left, type) : negative(left, type) != negative(right, type);
  return (negate ? Bits(0) - result : result) & mask(type);
}
}
