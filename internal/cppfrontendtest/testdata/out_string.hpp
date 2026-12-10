// @koichiro
#pragma once
#include <cstddef>
#include <cstdint>
#include <string>

namespace out_string {
void fill(std::string& text, const std::string& input, bool* flags,
          std::size_t count, std::string& copy, std::uint32_t* written,
          bool& ready, std::int32_t mode) noexcept;
template<class S>
S read(std::string& text, const std::string& input, bool* flags,
       std::size_t count, std::string& copy, std::uint32_t* written,
       bool& ready, S code, std::int32_t mode) noexcept {
  fill(text, input, flags, count, copy, written, ready, mode);
  return code;
}
void reset() noexcept;
std::uint64_t calls() noexcept;
std::uint64_t next() noexcept;
}
