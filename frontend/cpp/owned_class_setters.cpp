// @koichiro
#include "owned_class_setters.hpp"
#include "classes.hpp"
#include "generic_copy_values.hpp"
#include "owned_values.hpp"
#include <utility>

namespace source_frontend {
bool owned_class_setter_receiver(const std::string& type) {
  return class_type_name(type) && owned_record_type(class_storage_type(type));
}
namespace {
Expression checked(Expression value) {
  Expression result{"checked-value", "", {}, value.type};
  result.arguments.push_back(std::move(value));
  return result;
}
bool stable_projection(const Expression& value) {
  if (value.kind == "checked-value" && value.arguments.size() == 1)
    return stable_projection(value.arguments.front());
  if (value.kind == "name") return true;
  return value.kind == "record-field" && value.arguments.size() == 1 &&
      stable_projection(value.arguments.front());
}
}
void finish_owned_class_setter_write(Statement& statement,
    const checking::Binding& receiver, const std::string& target,
    std::size_t& ordinal,
    const std::function<void(Expression&, const std::string&)>& check_argument) {
  Expression root = checked(Expression{"name", receiver.symbol, {}, receiver.type});
  Statement invoke; invoke.kind = "discard";
  if (generic_copy_value_type(statement.value.type) || !stable_projection(statement.value)) {
    // Finish getters, arithmetic and fresh-owner construction before borrowing
    // the receiver mutably. A named owner is not staged into a consuming local.
    Statement value;
    value.kind = generic_copy_value_type(statement.value.type) ? "const" : "let";
    value.name = "$owned_setter_value_" + std::to_string(ordinal++);
    value.value = checked(std::move(statement.value));
    invoke.value = Expression{"call", target,
        {std::move(root), Expression{"name", value.name, {}}}, "void"};
    Statement block; block.kind = "block";
    block.body.push_back(std::move(value));
    block.body.push_back(std::move(invoke));
    statement = std::move(block);
  } else {
    invoke.value = Expression{"call", target,
        {std::move(root), checked(std::move(statement.value))}, "void"};
    check_argument(invoke.value, "void");
    statement = std::move(invoke);
  }
}
}
// @spatial
// @initcheck
