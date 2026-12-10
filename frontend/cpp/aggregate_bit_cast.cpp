// @koichiro file
// @spatial file
// @initcheck file
#include "aggregate_bit_cast.hpp"
#include "arrays.hpp"
#include "layout_queries.hpp"
#include "native_structs.hpp"
#include "scalar_types.hpp"
#include <cstdint>
#include <limits>
#include <stdexcept>

namespace source_frontend {
namespace {
std::uint64_t array_length(const std::string& type) {
  return std::stoull(type.substr(6, type.find(':', 6) - 6));
}

std::uint64_t payload_bytes(const std::string& type) {
  constexpr auto limit = std::numeric_limits<std::uint64_t>::max();
  if (native_struct_type(type)) {
    std::uint64_t total = 0;
    for (const auto& [name, member] : native_struct_fields(type)) {
      (void)name;
      const auto bytes = payload_bytes(member);
      if (bytes == 0 || bytes > limit - total) return 0;
      total += bytes;
    }
    return total;
  }
  const auto element = array_element(type);
  if (element.empty()) return integer_type(type) ? bit_cast_width(type) : 0;
  const auto bytes = payload_bytes(element);
  const auto length = array_length(type);
  return bytes != 0 && length <= limit / bytes ? length * bytes : 0;
}

}

bool check_aggregate_bit_cast(Expression& value) {
  const auto& from = value.arguments.at(0).type;
  const auto& to = value.text;
  if (!native_struct_type(from) && !native_struct_type(to) &&
      array_element(from).empty() && array_element(to).empty()) return false;
  if (bit_cast_width(from) != 0 && bit_cast_width(to) != 0) return false;
  const auto source_bytes = payload_bytes(from);
  const auto result_bytes = payload_bytes(to);
  if (source_bytes == 0 || result_bytes == 0)
    throw std::runtime_error("aggregate bitCast requires fixed-width integers or nonempty arrays and native structs with fixed-width integer members");
  if (source_bytes != result_bytes)
    throw std::runtime_error("aggregate bitCast requires equal payload byte counts");
  value.type = to;
  return true;
}
}
