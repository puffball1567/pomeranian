// @koichiro
#include "classes.hpp"
#include "records.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "function_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool class_type_name(const std::string& type) { return type.rfind("class:", 0) == 0; }
std::string class_storage_type(const std::string& type) {
  if (!class_type_name(type)) return type;
  const auto end = type.find(':', 6);
  if (end == std::string::npos) throw std::runtime_error("invalid canonical class type");
  return type.substr(end + 1);
}
std::string class_type(const std::string& name, const std::string& storage) {
  const auto result = "class:" + name + ":" + storage;
  if (result.size() > 65536) throw std::runtime_error("class type encoding limit exceeded");
  return result;
}
std::string erase_class_types(const std::string& input) {
  if (input.find("class:") == std::string::npos) return input;
  const auto type = class_storage_type(input);
  if (record_type_name(type)) {
    auto fields = record_fields(type);
    for (auto& field : fields) field.second = erase_class_types(field.second);
    return record_type(fields);
  }
  const auto element = array_element(type);
  if (!element.empty()) return array_type(type.substr(6, type.find(':', 6) - 6), erase_class_types(element));
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return dynamic_array_type(erase_class_types(dynamic));
  const auto map = map_shape(type);
  if (!map.first.empty()) return map_type(erase_class_types(map.first), erase_class_types(map.second));
  if (is_function_type(type)) {
    auto shape = function_shape(type);
    for (auto& parameter : shape.parameters) parameter = erase_class_types(parameter);
    return function_type(shape.parameters, erase_class_types(shape.result));
  }
  return type;
}
namespace {
void erase_expression(Expression& expression) {
  expression.type = erase_class_types(expression.type);
  for (auto& type_argument : expression.type_arguments)
    type_argument = erase_class_types(type_argument);
  if (expression.kind == "class-new") expression.kind = "record-new";
  if (expression.kind == "layout-size" || expression.kind == "layout-align" || expression.kind == "layout-offset" || expression.kind == "convert")
    expression.text = erase_class_types(expression.text);
  for (auto& argument : expression.arguments) erase_expression(argument);
}
void erase_statements(std::vector<Statement>& body) {
  for (auto& statement : body) {
    statement.type = erase_class_types(statement.type);
    erase_expression(statement.value); erase_expression(statement.index);
    for (auto& index : statement.indices) erase_expression(index);
    for (auto& step : statement.path) erase_expression(step.index);
    erase_statements(statement.body); erase_statements(statement.alternative);
    for (auto& branch : statement.cases) { erase_expression(branch.value); erase_statements(branch.body); }
  }
}
}
void erase_class_types(std::vector<Function>& functions) {
  for (auto& function : functions) {
    function.result_type = erase_class_types(function.result_type);
    for (auto& parameter : function.parameters) {
      parameter.type = erase_class_types(parameter.type); erase_expression(parameter.default_value);
    }
    erase_expression(function.constant_value); erase_statements(function.body);
  }
}
}

// @spatial
// @initcheck
