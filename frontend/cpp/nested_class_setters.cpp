// @koichiro
#include "nested_class_setters.hpp"
#include "arrays.hpp"
#include "classes.hpp"
#include "class_field_access.hpp"
#include "records.hpp"
#include "tuple_types.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
bool setter_property(const std::string& type, const std::string& field,
                     const checking::Signatures& signatures) {
  if (field.empty() || !class_type_name(type)) return false;
  for (const auto& [name, signature] : signatures)
    if (signature.class_setter && !signature.parameters.empty() &&
        signature.parameters.front().type == type && signature.value_method_name == field) return true;
  return false;
}
Expression checked_index(Expression value) {
  Expression checked{"checked-value", "", {}, value.type};
  checked.arguments.push_back(std::move(value));
  return checked;
}
}

bool lower_nested_class_setter(Statement& statement, const checking::Binding& root,
    const checking::Signatures& signatures, std::size_t& ordinal,
    const std::function<void(Expression&)>& check_index) {
  if (statement.path.size() < 2) return false;
  auto path = statement.path;
  auto type = root.type;
  // Validate the writable storage path before creating any replacement. A
  // getter result is a value snapshot, not a reference into its source object.
  for (std::size_t i = 0; i + 1 < path.size(); ++i) {
    auto& step = path.at(i);
    if (!step.field.empty()) {
      if (setter_property(type, step.field, signatures))
        throw std::runtime_error("cannot write through a setter property result");
      check_class_field_write(type, step.field, signatures);
      type = record_field_type(type, step.field);
    } else {
      check_index(step.index);
      if (positional_tuple_type(type)) {
        step.field = tuple_index_field(type, step.index);
        step.index = Expression{};
        type = record_field_type(type, step.field);
      } else {
        check_array_index(type, step.index);
        type = array_element(type);
      }
    }
  }
  if (!setter_property(type, path.back().field, signatures)) return false;

  Statement block; block.kind = "block";
  Expression read{"name", statement.name, {}};
  for (std::size_t i = 0; i + 1 < path.size(); ++i) {
    auto& step = path.at(i);
    if (!step.field.empty()) {
      read = Expression{"record-field", step.field, {std::move(read)}};
    } else {
      Statement index; index.kind = "const";
      index.name = "$setter_index_" + std::to_string(ordinal++);
      index.value = checked_index(std::move(step.index));
      step.index = Expression{"name", index.name, {}};
      block.body.push_back(std::move(index));
      read = Expression{"array-index", "", {std::move(read), step.index}};
    }
  }
  Statement receiver; receiver.kind = "let";
  receiver.name = "$setter_receiver_" + std::to_string(ordinal++);
  receiver.value = std::move(read);

  Statement update = statement;
  update.name = receiver.name;
  update.path = {path.back()};

  Statement writeback; writeback.kind = "value-set";
  writeback.name = statement.name;
  path.pop_back(); writeback.path = std::move(path);
  writeback.value = Expression{"name", receiver.name, {}};
  block.body.push_back(std::move(receiver));
  block.body.push_back(std::move(update));
  block.body.push_back(std::move(writeback));
  statement = std::move(block);
  return true;
}
}
// @spatial
// @initcheck
