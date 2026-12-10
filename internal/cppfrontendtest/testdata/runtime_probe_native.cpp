// @koichiro
#include <array>
#include <cstdint>
#include <string>

static std::uint64_t EvaluateInteger(std::int64_t n, std::uint64_t x) {
  std::uint64_t sum = 0;
  for (std::int64_t i = 0; i < n; ++i) {
    x ^= x << 13; x ^= x >> 7; x ^= x << 17;
    if ((x & 7) == 0) sum += x * 3;
    else sum ^= x + static_cast<std::uint64_t>(i);
  }
  return sum ^ x;
}

struct Packet {
  std::string data;
  std::uint64_t size;
  std::array<std::uint64_t, 4> rows;
  Packet(const std::string& s, std::uint64_t x) {
    const auto adjusted = x + 17;
    data = s + ((x & 1) == 0 ? "!" : "??");
    size = data.size();
    rows = {x, size, adjusted, size ^ x};
  }
};

static std::uint64_t EvaluateText(std::int64_t n, std::uint64_t x, const std::string& s) {
  std::uint64_t sum = 0;
  for (std::int64_t i = 0; i < n; ++i) {
    x ^= x << 13; x ^= x >> 7; x ^= x << 17;
    const Packet p(s, x);
    auto copy = p;
    copy.data += "?"; copy.rows[0] ^= x;
    const auto index = x % p.size;
    const auto slot = x & 3;
    sum += static_cast<unsigned char>(p.data[index]) + static_cast<unsigned char>(copy.data.back()) + p.size + copy.data.size() + p.rows[slot] + copy.rows[0];
  }
  return sum ^ x;
}

#define PROBE_INTEGER EvaluateInteger
#define PROBE_TEXT EvaluateText
#include "runtime_probe_driver.hpp"
