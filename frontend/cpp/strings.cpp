// @koichiro
#include "strings.hpp"
#include "text_processing.hpp"
#include "text_transforms.hpp"
#include "text_hex.hpp"
#include "text_base64.hpp"
#include "text_utf8.hpp"
#include "text_sizing.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "function_types.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
int hex_digit(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  throw std::runtime_error("invalid hexadecimal string escape");
}
bool type_uses_strings(const std::string& type) {
  if (type == "string") return true;
  const auto map = map_shape(type);
  if (!map.first.empty()) return type_uses_strings(map.first) || type_uses_strings(map.second);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return type_uses_strings(dynamic);
  const auto element = array_element(type);
  if (!element.empty()) return type_uses_strings(element);
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    if (type_uses_strings(shape.result)) return true;
    for (const auto& parameter : shape.parameters) if (type_uses_strings(parameter)) return true;
  }
  if (record_type_name(type))
    for (const auto& field : record_fields(type)) if (type_uses_strings(field.second)) return true;
  return false;
}
bool expression_uses_strings(const Expression& e) {
  if (type_uses_strings(e.type)) return true;
  for (const auto& type : e.type_arguments) if (type_uses_strings(type)) return true;
  for (const auto& a : e.arguments) if (expression_uses_strings(a)) return true;
  return false;
}
bool body_uses_strings(const std::vector<Statement>& body) {
  for (const auto& s : body) {
    if (type_uses_strings(s.type) || expression_uses_strings(s.value) || expression_uses_strings(s.index) ||
        body_uses_strings(s.body) || body_uses_strings(s.alternative)) return true;
    for (const auto& i : s.indices) if (expression_uses_strings(i)) return true;
    for (const auto& p : s.path) if (expression_uses_strings(p.index)) return true;
    for (const auto& c : s.cases) if (expression_uses_strings(c.value) || body_uses_strings(c.body)) return true;
  }
  return false;
}
}
std::string string_literal_hex(const std::string& token, bool template_text) {
  std::string result;
  static constexpr char digits[] = "0123456789abcdef";
  for (std::size_t i = 1; i + 1 < token.size(); ++i) {
    auto c = static_cast<unsigned char>(token.at(i));
    if (c == '\\') {
      if (++i + 1 >= token.size()) throw std::runtime_error("incomplete string escape");
      c = static_cast<unsigned char>(token.at(i));
      if (c == 'n') c = '\n';
      else if (c == 'r') c = '\r';
      else if (c == 't') c = '\t';
      else if (c == '0') c = 0;
      else if (c == 'x') {
        if (i + 3 >= token.size()) throw std::runtime_error("incomplete hexadecimal string escape");
        c = static_cast<unsigned char>(hex_digit(token.at(i+1)) * 16 + hex_digit(token.at(i+2))); i += 2;
      } else if (c != '\\' && c != '"' && c != '\'' && !(template_text && (c == '`' || c == '$')))
        throw std::runtime_error("unsupported string escape");
    }
    result += digits[(c >> 4) & 15]; result += digits[c & 15];
    if (result.size() > 131072) throw std::runtime_error("string literal exceeds 65536 bytes");
  }
  return result;
}
std::string string_literal_value(const std::string& token) {
  if (token.size() < 2 || (token.front() != '"' && token.front() != '\''))
    throw std::runtime_error("expected quoted string");
  const auto hex = string_literal_hex(token);
  std::string value;
  for (std::size_t i = 0; i < hex.size(); i += 2)
    value += static_cast<char>(hex_digit(hex.at(i)) * 16 + hex_digit(hex.at(i + 1)));
  return value;
}
void check_string_operation(Expression& e) {
  if (check_text_utf8(e)) return;
  if (check_text_base64(e)) return;
  if (check_text_hex(e)) return;
  if (check_text_sizing(e)) return;
  if (check_text_transform(e)) return;
  if (check_text_processing(e)) return;
  if (e.kind == "string-from-integer" || e.kind == "string-parse-integer") {
    if (!e.type_arguments.empty()) throw std::runtime_error("integer text conversion does not accept additional type arguments");
    if (e.arguments.empty() || e.arguments.size() > 2) throw std::runtime_error("integer text conversion requires a value and optional radix");
    if (e.arguments.size() == 2 && !integer_type(e.arguments.at(1).type)) throw std::runtime_error("integer radix requires a fixed-width integer");
    if (e.kind == "string-from-integer") {
      if (!integer_type(e.arguments.at(0).type)) throw std::runtime_error("formatInteger requires a fixed-width integer");
      e.type = "string";
    } else {
      if (!integer_type(e.type) || e.arguments.at(0).type != "string") throw std::runtime_error("parseInteger requires an integer target and a string");
      e.type = record_type({{"ok", "bool"}, {"value", e.type}});
    }
    e.text.clear(); return;
  }
  if (e.kind == "string-from-bytes" || e.kind == "string-to-bytes") {
    if (e.arguments.size() != 1 || !e.type_arguments.empty())
      throw std::runtime_error("string byte conversion requires one argument without type arguments");
    if (e.kind == "string-from-bytes") {
      const auto& input = e.arguments.at(0).type;
      if (array_element(input) != "u8" && dynamic_array_element(input) != "u8")
        throw std::runtime_error("stringFromBytes requires a fixed or owning uint8 array");
      e.type = "string";
    } else {
      if (e.arguments.at(0).type != "string" ||
          (array_element(e.type) != "u8" && dynamic_array_element(e.type) != "u8"))
        throw std::runtime_error("stringToBytes requires a string and a fixed or owning uint8 result");
    }
    e.text.clear(); return;
  }
  const bool search = e.kind == "string-find" || e.kind == "string-find-last" ||
      e.kind == "string-includes" || e.kind == "string-prefix" || e.kind == "string-suffix";
  if (search) {
    if ((e.arguments.size() != 2 && e.arguments.size() != 3) ||
        e.arguments.at(0).type != "string" || e.arguments.at(1).type != "string")
      throw std::runtime_error("string search requires two strings and an optional int64 position");
    if (e.arguments.size() == 3 && e.arguments.at(2).type != "i64")
      throw std::runtime_error("string search position must be int64");
    e.type = e.kind == "string-find" || e.kind == "string-find-last" ? "i64" : "bool";
    e.text.clear(); return;
  }
  const bool replacement = e.kind == "string-replace" || e.kind == "string-replace-all";
  const auto n = e.kind == "string-len" ? 1u : (e.kind == "string-slice" || replacement) ? 3u : 2u;
  if (e.arguments.size() != n || e.arguments.at(0).type != "string") throw std::runtime_error("string operation argument mismatch");
  if (e.kind == "string-len") e.type = "i64";
  else if (e.kind == "string-index" || e.kind == "string-slice") {
    for (std::size_t i = 1; i < n; ++i)
      if (!integer_type(e.arguments.at(i).type)) throw std::runtime_error("string index requires an integer byte offset");
    e.type = e.kind == "string-index" ? "u8" : "string";
  } else {
    for (std::size_t i = 1; i < n; ++i)
      if (e.arguments.at(i).type != "string") throw std::runtime_error("string operation requires matching string operands");
    e.type = e.kind == "string-concat" || replacement ? "string" : (e.kind == "string-find" || e.kind == "string-find-last") ? "i64" : "bool";
  }
  e.text.clear();
}
bool functions_use_strings(const std::vector<Function>& functions) {
  for (const auto& f : functions) {
    if (type_uses_strings(f.result_type) || body_uses_strings(f.body)) return true;
    for (const auto& p : f.parameters) if (type_uses_strings(p.type) || expression_uses_strings(p.default_value)) return true;
  }
  return false;
}
}

// @spatial
// @initcheck
