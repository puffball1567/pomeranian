// @koichiro
#include "native_class_templates.hpp"
#include "native_objects.hpp"
#include "native_enums.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "arrays.hpp"
#include "integer_literals.hpp"
#include "function_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool template_type(const std::string& type, unsigned depth = 0) {
  if (depth > 8) return false;
  const auto element = array_element(type);
  if (!element.empty()) return template_type(element, depth + 1);
  return type == "bool" || type == "string" || floating_type(type) ||
      (integer_type(type) && !integer_parameter_type(type)) || (depth == 0 && native_enum_type(type));
}
}
std::string native_class_template_literal(const std::vector<Token>& tokens, std::size_t& position) {
  const bool negative = tokens.at(position).text == "-";
  if (negative) ++position;
  const auto text = tokens.at(position).text;
  if (!negative && (text == "true" || text == "false")) { ++position; return text; }
  const auto magnitude = normalize_integer_literal(text);
  ++position;
  return negative && magnitude != "0" ? "-" + magnitude : magnitude;
}
std::string native_class_template_type(const std::string& header, const std::string& symbol,
    const std::vector<NativeClassTemplateArgument>& arguments) {
  auto result = native_object_type(header, symbol);
  if (arguments.size() > 16) throw std::runtime_error("native class template arguments exceed 16");
  result.pop_back(); result += ",\"templateSpecialization\":[";
  bool first = true;
  for (const auto& arg : arguments) {
    if (arg.kind == "type") {
      if (!arg.value.empty() || !template_type(arg.type))
        throw std::runtime_error("native class template types require closed scalar, string, enum or fixed-array values");
    } else if (arg.kind == "constant") {
      if (arg.type == "bool") {
        if (arg.value != "true" && arg.value != "false") throw std::runtime_error("CppValue<boolean> requires true or false");
      } else {
        if (!integer_type(arg.type) || integer_parameter_type(arg.type))
          throw std::runtime_error("CppValue requires a fixed integer or boolean type");
        check_integer_literal(arg.value, arg.type);
      }
    } else throw std::runtime_error("invalid native class template argument kind");
    if (!first) result += ",";
    first = false;
    result += "{\"kind\":" + json_string(arg.kind) + ",\"type\":" + json_string(arg.type);
    if (arg.kind == "constant") result += ",\"value\":" + json_string(arg.value);
    result += "}";
  }
  return result + "]}";
}
}
// @spatial
// @initcheck
// @koichiro file-wide ownership checking; no declaration follows this marker.
