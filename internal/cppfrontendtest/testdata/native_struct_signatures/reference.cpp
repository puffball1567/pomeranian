// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

namespace types {
struct Packet { std::uint8_t tag; std::uint64_t timestamp; bool ready; };

Packet shift(Packet packet, std::uint64_t step) {
  packet.timestamp += step;
  packet.ready = true;
  return packet;
}

Packet empty() { return {}; }

std::uint64_t timestampOf(Packet packet) { return packet.timestamp; }
}

struct Packet { std::uint8_t tag; std::uint64_t timestamp; bool ready; };

types::Packet forward(types::Packet packet) { return types::shift(packet, 2); }

std::uint64_t calculate(std::uint8_t tag, std::uint64_t timestamp) {
  const types::Packet original{.tag = tag, .timestamp = timestamp};
  types::Packet updated = forward(original);
  if (original.ready || !updated.ready || types::timestampOf(original) != timestamp || types::empty().tag != 0) {
    return 0;
  }
  const auto direct = types::shift({.tag = tag, .timestamp = timestamp}, 1).timestamp;
  updated = types::shift(updated, 3);
  types::empty();
  const Packet local{.tag = tag};
  return direct ^ updated.timestamp ^ local.tag;
}

int main() { std::cout << (calculate(255, 0) ^ (calculate(0, UINT64_MAX) * 5)) << '\n'; }
