// @koichiro
#include "safe_references.hpp"
#include "owned_values.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
std::string reference_element(const std::string& type) {
  return type.rfind("ref:", 0) == 0 ? type.substr(4) : "";
}
std::string reference_type(const std::string& element) {
  // Read-only observations use the same concrete payload contract as Box.
  // String reads return independent values rather than a view into storage.
  owned_value_type(element);
  return "ref:" + element;
}
void check_reference(Expression& value) {
  if (!value.type_arguments.empty()) throw std::runtime_error("reference operations use inferred types, not type arguments");
  if (value.kind == "ref-nil") {
    if (reference_element(value.type).empty() || !value.arguments.empty()) throw std::runtime_error("null reference requires a contextual Ref type");
    return;
  }
  const auto count = value.kind == "ref-equal" ? 2U : 1U;
  if (value.arguments.size() != count) throw std::runtime_error("reference operation has incorrect argument count");
  const auto& first = value.arguments.at(0);
  if (value.kind == "ref-new") {
    const auto element = owned_value_element(first.type);
    const bool stable_field = first.kind == "record-field" && first.arguments.size() == 1 &&
      first.arguments.front().kind == "name" && owned_record_type(first.arguments.front().type);
    if (element.empty() || (first.kind != "name" && !stable_field))
      throw std::runtime_error("boxRef requires a Box variable or stable Box field; not a temporary or selected projection");
    value.type = reference_type(element);
  } else {
    const auto element = reference_element(first.type);
    if (element.empty()) throw std::runtime_error("reference operation requires a Ref value");
    if (value.kind == "ref-equal" && first.type != value.arguments.at(1).type)
      throw std::runtime_error("refEqual requires matching Ref payloads");
    value.type = value.kind == "ref-read" ? record_type({{"ok", "bool"}, {"value", element}}) : "bool";
  }
  value.text.clear();
}
}

// @spatial
// @initcheck
