// @koichiro file
// @spatial file
// @initcheck file

#define POME_VALUES_NOTHROW 1
#include "api.hpp"
#include <cstdio>
#include <string>

int main() {
  const auto packet = computed_values::make(11);
  const std::string label = "pomeranian-native-ok";
  const std::array<std::uint64_t, 2> numbers{4, 5};
  const auto value = computed_values::Packet::read(packet);
  const auto size = computed_values::Packet::size(packet);
  const std::uint64_t salt = 9;
  const auto tag = packet.tag(salt);
  const auto total = computed_values::sum(numbers);
  const auto length = computed_values::length(std::string_view(label));
  if (value != 11 || size != value || tag != 2 || total != 9 || length != 20) {
    return 1;
  }
  std::printf("%llu\n", static_cast<unsigned long long>(value + total + length + tag));
}
