// @koichiro
#include "maps.hpp"
#include "dynamic_array_elements.hpp"
#include "scalar_types.hpp"
#include "native_enums.hpp"
#include <stdexcept>

namespace source_frontend {
bool map_key_type(const std::string& type) {
  return integer_type(type) || type == "bool" || type == "string" || native_enum_type(type);
}

std::pair<std::string, std::string> map_shape(const std::string& type) {
  if (type.rfind("map:", 0) != 0) return {};
  for (const auto& prefix : {"parameter:", "parameter-integer:",
      "parameter-signed-integer:", "parameter-unsigned-integer:"}) {
    const auto start = std::string("map:") + prefix;
    if (type.rfind(start, 0) != 0) continue;
    const auto separator = type.find(':', start.size());
    if (separator == std::string::npos) return {};
    return {type.substr(4, separator - 4), type.substr(separator + 1)};
  }
  if (type.rfind("map:cpp-enum:{", 0) == 0) {
    // A native enum descriptor is a flat JSON object. Colons and braces in
    // quoted fields are data, not separators between the key and payload.
    bool quoted = false, escaped = false;
    for (std::size_t i = 13; i < type.size(); ++i) {
      const char c = type.at(i);
      if (quoted) {
        if (escaped) escaped = false;
        else if (c == '\\') escaped = true;
        else if (c == '"') quoted = false;
      } else if (c == '"') quoted = true;
      else if (c == '{') {
        if (i != 13) return {};
      } else if (c == '}') {
        if (i + 1 >= type.size() || type.at(i + 1) != ':') return {};
        return {type.substr(4, i - 3), type.substr(i + 2)};
      }
    }
    return {};
  }
  const auto separator = type.find(':', 4);
  if (separator == std::string::npos) return {};
  return {type.substr(4, separator - 4), type.substr(separator + 1)};
}

std::string map_type(const std::string& key, const std::string& value) {
  if (!map_key_type(key))
    throw std::runtime_error("Map keys require an integer-constrained parameter or a concrete integer, boolean, string or scoped native enum");
  if (!dynamic_array_value_element(value))
    throw std::runtime_error("Map values require recursively copyable scalar, array, record or function values without capabilities");
  return "map:" + key + ":" + value;
}
}

// @koichiro
// @spatial
// @initcheck
