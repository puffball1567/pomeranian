// @koichiro
#include "out_string.hpp"

namespace out_string {
namespace { std::uint64_t counter = 0; }
void reset() noexcept { counter = 0; }
std::uint64_t calls() noexcept { return counter; }
std::uint64_t next() noexcept { return ++counter; }
void fill(std::string& text, const std::string& input, bool* flags,
          std::size_t count, std::string& copy, std::uint32_t* written,
          bool& ready, std::int32_t mode) noexcept {
  ++counter;
  if (mode == 0) {
    text = input + std::string("\0\xff!", 3);
    copy = input + ":copy";
    *written = static_cast<std::uint32_t>(text.size());
    ready = true;
    for (std::size_t i = 0; i < count; ++i) flags[i] = true;
  } else if (mode == 2) {
    text = input;
    *written = static_cast<std::uint32_t>(text.size());
    if (count != 0) flags[count - 1] = true;
  }
}
}
