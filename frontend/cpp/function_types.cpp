// @koichiro
#include "function_types.hpp"
#include "owned_values.hpp"
#include "native_objects.hpp"
#include "bounded_boxes.hpp"
#include "shared_boxes.hpp"
#include "tasks.hpp"
#include "safe_references.hpp"
#include <stdexcept>

namespace source_frontend {
std::string json_string(const std::string& value) {
  std::string out = "\"";
  for (char c : value) {
    if (c == '\\' || c == '"') out += '\\';
    out += c;
  }
  return out + "\"";
}
bool is_function_type(const std::string& type) { return type.rfind("function:", 0) == 0; }
std::string function_type(const std::vector<std::string>& parameters, const std::string& result) {
  if (!task_element(result).empty()) throw std::runtime_error("Task function values are not connected");
  for (const auto& parameter : parameters)
    if (!task_element(parameter).empty()) throw std::runtime_error("Task function values are not connected");
  if (shared_reference_type(result)) throw std::runtime_error("shared/weak function values are not connected");
  for (const auto& parameter : parameters)
    if (shared_reference_type(parameter)) throw std::runtime_error("shared/weak function values are not connected");
  if (!bounded_box_element(result).empty()) throw std::runtime_error("bounded Box function values require an ownership signature");
  for (const auto& parameter : parameters)
    if (!bounded_box_element(parameter).empty()) throw std::runtime_error("bounded Box function values require an ownership signature");
  if (native_object_type(result)) throw std::runtime_error("native owner function values require an ownership signature");
  for (const auto& parameter : parameters)
    if (native_object_type(parameter)) throw std::runtime_error("native owner function values require an ownership signature");
  if (!reference_element(result).empty()) throw std::runtime_error("Ref function values require a lifetime signature");
  for (const auto& parameter : parameters)
    if (!reference_element(parameter).empty()) throw std::runtime_error("Ref function values require a lifetime signature");
  if (!owned_value_element(result).empty() || owned_record_type(result)) throw std::runtime_error("Box function values require an ownership signature");
  for (const auto& parameter : parameters)
    if (!owned_value_element(parameter).empty() || owned_record_type(parameter)) throw std::runtime_error("Box function values require an ownership signature");
  std::string out = "function:{\"parameters\":[";
  for (std::size_t i = 0; i < parameters.size(); ++i) {
    if (i != 0) out += ",";
    out += json_string(parameters.at(i));
    if (out.size() > 65536) throw std::runtime_error("function type encoding limit exceeded");
  }
  out += "],\"result\":" + json_string(result) + "}";
  if (out.size() > 65536) throw std::runtime_error("function type encoding limit exceeded");
  return out;
}
FunctionShape function_shape(const std::string& type) {
  // Only canonical compiler-produced types reach this decoder.
  std::size_t pos = 0;
  const auto expect = [&](const std::string& text) {
    if (type.compare(pos, text.size(), text) != 0) throw std::runtime_error("invalid function type");
    pos += text.size();
  };
  const auto quoted = [&]() {
    expect("\""); std::string value;
    while (pos < type.size()) {
      char c = type.at(pos++);
      if (c == '"') return value;
      if (c == '\\') {
        if (pos == type.size()) throw std::runtime_error("invalid function type escape");
        c = type.at(pos++);
        if (c != '\\' && c != '"') throw std::runtime_error("invalid function type escape");
      }
      value += c;
    }
    throw std::runtime_error("unterminated function type");
  };
  expect("function:{\"parameters\":[");
  FunctionShape shape;
  if (pos < type.size() && type.at(pos) != ']') {
    while (true) {
      shape.parameters.push_back(quoted());
      if (pos >= type.size() || type.at(pos) != ',') break;
      ++pos;
    }
  }
  expect("],\"result\":"); shape.result = quoted(); expect("}");
  if (pos != type.size()) throw std::runtime_error("trailing function type content");
  return shape;
}
}

// @spatial
// @initcheck
