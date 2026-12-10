// @koichiro
#include "tasks.hpp"
#include "channels.hpp"
#include "function_types.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "records.hpp"
#include "arrays.hpp"
#include "copied_data.hpp"
#include "shared_atomics.hpp"
#include <stdexcept>

namespace source_frontend {
std::string task_element(const std::string& type) {
  return type.rfind("task:", 0) == 0 ? type.substr(5) : "";
}
std::string task_type(const std::string& result) {
  if (!copied_data_type(result))
    throw std::runtime_error("Task requires a concrete fixed-width integer or boolean result, float32/float64, or a fixed array/record containing only such values");
  return "task:" + result;
}
void check_task(Expression& value, const std::string& expected) {
  if (!value.type_arguments.empty()) throw std::runtime_error("task builtins use inferred types, not type arguments");
  if (value.kind == "task-start") {
    if (value.arguments.size() != 2) throw std::runtime_error("startTask requires a direct scalar function and argument");
    const auto& worker = value.arguments.at(0);
    if (worker.kind != "function-ref" || !is_function_type(worker.type))
      throw std::runtime_error("startTask requires a direct function reference");
    const auto shape = function_shape(worker.type);
    if (shape.parameters.size() != 1) throw std::runtime_error("task worker requires one scalar parameter");
    if (channel_element(shape.parameters.at(0)).empty() && shared_atomic_element(shape.parameters.at(0)).empty())
      task_type(shape.parameters.at(0));
    if (value.arguments.at(1).type != shape.parameters.at(0)) throw std::runtime_error("task argument type mismatch");
    value.type = task_type(shape.result);
    if (!expected.empty() && value.type != expected) throw std::runtime_error("task result does not match contextual Task type");
  } else {
    if (value.arguments.size() != 1) throw std::runtime_error("task observation requires one Task handle");
    const auto element = task_element(value.arguments.at(0).type);
    if (element.empty()) throw std::runtime_error("task observation requires a Task handle");
    value.type = value.kind == "task-join" ? record_type({{"ok","bool"},{"value",element}}) : "bool";
  }
  value.text.clear();
}
namespace {
bool expression_uses(const Expression& e) {
  if (!task_element(e.type).empty()) return true;
  for (const auto& a : e.arguments) if (expression_uses(a)) return true;
  return false;
}
bool body_uses(const std::vector<Statement>& body) {
  for (const auto& s : body) {
    if (!task_element(s.type).empty() || expression_uses(s.value) || expression_uses(s.index) || body_uses(s.body) || body_uses(s.alternative)) return true;
    for (const auto& i : s.indices) if (expression_uses(i)) return true;
    for (const auto& p : s.path) if (expression_uses(p.index)) return true;
    for (const auto& c : s.cases) if (expression_uses(c.value) || body_uses(c.body)) return true;
  }
  return false;
}
}
bool functions_use_tasks(const std::vector<Function>& functions) {
  for (const auto& f : functions) {
    if (!task_element(f.result_type).empty() || body_uses(f.body)) return true;
    for (const auto& p : f.parameters) if (!task_element(p.type).empty() || expression_uses(p.default_value)) return true;
  }
  return false;
}
}

// @spatial
// @initcheck
