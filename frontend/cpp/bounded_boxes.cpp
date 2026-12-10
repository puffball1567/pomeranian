// @koichiro
#include "bounded_boxes.hpp"
#include "owned_values.hpp"
#include "native_enums.hpp"
#include "records.hpp"
#include <stdexcept>
namespace source_frontend {
std::string bounded_box_type(const std::string& element) {
  if (!managed_scalar_payload_type(element) && !native_enum_type(element))
    throw std::runtime_error("BoundedBox requires a concrete fixed-width integer, boolean, floating or scoped native enum payload");
  return "bounded:" + element;
}
std::string bounded_box_element(const std::string& type) {
  return type.rfind("bounded:", 0) == 0 ? type.substr(8) : "";
}
void check_bounded_box(Expression& value, const std::string& expected) {
  if (!value.type_arguments.empty()) throw std::runtime_error("bounded Box operations use inferred or contextual types, not type arguments");
  if (value.kind == "bounded-new") {
    if (value.arguments.size() != 1) throw std::runtime_error("tryBox requires one scalar value");
    value.type = bounded_box_type(value.arguments.at(0).type);
    if (!expected.empty() && expected != value.type) throw std::runtime_error("tryBox payload does not match its contextual BoundedBox type");
  } else {
    const auto count = value.kind == "bounded-write" ? 2U : 1U;
    if (value.arguments.size() != count) throw std::runtime_error("bounded Box operation has incorrect argument count");
    const auto& owner = value.arguments.at(0);
    const auto element = bounded_box_element(owner.type);
    if (element.empty()) throw std::runtime_error("bounded Box observation or update requires a BoundedBox value");
    if (value.kind == "bounded-write" && owner.kind != "name") throw std::runtime_error("bounded Box update requires a variable");
    if (value.kind == "bounded-write" && value.arguments.at(1).type != element) throw std::runtime_error("bounded Box write payload mismatch");
    value.type = value.kind == "bounded-read" ? record_type({{"ok","bool"},{"value",element}}) : "bool";
  }
  value.text.clear();
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
