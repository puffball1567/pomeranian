#pragma once
#include <array>
#include <cstdint>
#include <string>

namespace string_inout {
inline std::uint64_t calls = 0;

inline void append(std::string& value, const std::string& suffix) noexcept {
  ++calls;
  value += suffix;
}

inline void append_words(std::array<std::string, 3>& words, const std::string& suffix) noexcept {
  ++calls;
  for (auto& word : words) word += suffix;
}

inline void partial_words(std::array<std::string, 3>& words, const std::string& suffix) noexcept {
  ++calls;
  words[0] += suffix;
}

inline void empty_words(std::array<std::string, 0>& words, const std::string& suffix) noexcept {
  ++calls;
  for (auto& word : words) word += suffix;
}

inline void reset() noexcept { calls = 0; }
inline std::uint64_t count() noexcept { return calls; }
}
