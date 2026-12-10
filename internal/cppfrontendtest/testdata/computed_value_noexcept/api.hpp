#pragma once
// @koichiro file
// @spatial file
// @initcheck file

#include <array>
#include <cstdint>
#include <string_view>

namespace computed_values {
inline constexpr bool nonthrowing = POME_VALUES_NOTHROW == 1;

class Packet {
  std::uint64_t value_;

public:
  explicit Packet(std::uint64_t value) noexcept : value_(value) {}
  Packet(const Packet&) = delete;
  Packet(Packet&&) noexcept = default;
  Packet& operator=(Packet&&) noexcept = default;

  static const std::uint64_t& read(const Packet& packet) noexcept(nonthrowing) {
    return packet.value_;
  }

  template<class T>
  static std::uint64_t size(const T&) noexcept { return 1000; }
  static std::uint64_t size(const Packet& packet) noexcept(nonthrowing) { return packet.value_; }

  template<class T>
  std::uint64_t tag(const T&) const & noexcept { return 1000; }
  std::uint64_t tag(const std::uint64_t& salt) const & noexcept(nonthrowing) { return value_ ^ salt; }
};

inline Packet make(std::uint64_t value) noexcept(nonthrowing) { return Packet(value); }

inline std::uint64_t sum(const std::array<std::uint64_t, 2>& values) noexcept(nonthrowing) {
  return values[0] + values[1];
}

template<class T>
std::uint64_t length(T) noexcept { return 1000; }
inline std::uint64_t length(std::string_view text) noexcept(nonthrowing) { return text.size(); }
}
