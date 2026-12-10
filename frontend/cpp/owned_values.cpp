// @koichiro
#include "owned_values.hpp"
#include "owned_arrays.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "records.hpp"
#include "safe_references.hpp"
#include "native_objects.hpp"
#include "native_enums.hpp"
#include <stdexcept>

namespace source_frontend {
std::string owned_value_element(const std::string& type) {
  return type.rfind("owned:", 0) == 0 ? type.substr(6) : "";
}
bool owned_record_type(const std::string& type) {
  if (!record_type_name(type)) return false;
  for (const auto& field : record_fields(type))
    if (!owned_value_element(field.second).empty() || !owned_array_payload(field.second).empty()) return true;
  return false;
}
bool managed_scalar_payload_type(const std::string& element) {
  return element == "bool" || floating_type(element) || (integer_type(element) && !integer_parameter_type(element));
}
std::string owned_value_type(const std::string& element) {
  if (element != "string" && !managed_scalar_payload_type(element) && !native_enum_type(element))
    throw std::runtime_error("Box requires a concrete fixed-width integer, boolean, floating, string or scoped native enum payload");
  return "owned:" + element;
}
void check_owned_value(Expression& value, const std::string& expected) {
  if (!value.type_arguments.empty())
    throw std::runtime_error("box, boxRead and boxWrite use inferred or contextual types, not type arguments");
  if (value.kind == "owned-write") {
    if (value.arguments.size() != 2) throw std::runtime_error("boxWrite requires exactly two arguments");
    const auto element = owned_value_element(value.arguments.at(0).type);
    if (element.empty()) throw std::runtime_error("boxWrite requires a Box value");
    const auto& owner = value.arguments.at(0);
    const bool stable_field = owner.kind == "record-field" && owner.arguments.size() == 1 &&
      owner.arguments.front().kind == "name" && owned_record_type(owner.arguments.front().type);
    if (owner.kind != "name" && !stable_field)
      throw std::runtime_error("boxWrite requires a Box variable or field of an existing owning record");
    if (element != value.arguments.at(1).type) throw std::runtime_error("boxWrite payload type mismatch");
    value.type = "void"; value.text.clear(); return;
  }
  if (value.arguments.size() != 1)
    throw std::runtime_error("box and boxRead require exactly one argument");
  if (value.kind == "owned-new") {
    value.type = owned_value_type(value.arguments.front().type);
    if (!expected.empty() && expected != value.type)
      throw std::runtime_error("box payload does not match its contextual Box type");
  } else {
    value.type = owned_value_element(value.arguments.front().type);
    if (value.type.empty()) throw std::runtime_error("boxRead requires a Box value");
  }
  value.text.clear();
}
namespace {
bool bounded_type(const std::string& type) {return type.rfind("bounded:",0)==0;}
bool uses_expression(const Expression& value) {
  if (bounded_type(value.type) || native_object_type(value.type) || !owned_value_element(value.type).empty() || owned_record_type(value.type) || !reference_element(value.type).empty()) return true;
  for (const auto& argument : value.arguments) if (uses_expression(argument)) return true;
  return false;
}
bool uses_body(const std::vector<Statement>& body) {
  for (const auto& statement : body) {
    if (bounded_type(statement.type) || native_object_type(statement.type) || !owned_value_element(statement.type).empty() || owned_record_type(statement.type) || !reference_element(statement.type).empty() || uses_expression(statement.value) ||
        uses_expression(statement.index) || uses_body(statement.body) || uses_body(statement.alternative)) return true;
    for (const auto& index : statement.indices) if (uses_expression(index)) return true;
    for (const auto& step : statement.path) if (uses_expression(step.index)) return true;
    for (const auto& branch : statement.cases)
      if (uses_expression(branch.value) || uses_body(branch.body)) return true;
  }
  return false;
}
}
bool functions_use_owned_values(const std::vector<Function>& functions) {
  for (const auto& function : functions) {
    if (bounded_type(function.result_type) || native_object_type(function.result_type) || !owned_value_element(function.result_type).empty() || owned_record_type(function.result_type) || !reference_element(function.result_type).empty() || uses_body(function.body)) return true;
    for (const auto& parameter : function.parameters)
      if (bounded_type(parameter.type) || native_object_type(parameter.type) || !owned_value_element(parameter.type).empty() || owned_record_type(parameter.type) || !reference_element(parameter.type).empty() || uses_expression(parameter.default_value)) return true;
  }
  return false;
}
}

// @spatial
// @initcheck
