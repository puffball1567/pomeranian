// @koichiro
#include "shared_boxes.hpp"
#include "owned_values.hpp"
#include "native_enums.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
std::string shared_box_type(const std::string& element, bool weak) {
  if (!managed_scalar_payload_type(element) && !native_enum_type(element))
    throw std::runtime_error("SharedBox/WeakBox requires a concrete fixed-width integer, boolean, floating or scoped native enum payload");
  return (weak ? "weak:" : "shared:") + element;
}
std::string shared_box_element(const std::string& type) { return type.rfind("shared:",0)==0 ? type.substr(7) : ""; }
std::string weak_box_element(const std::string& type) { return type.rfind("weak:",0)==0 ? type.substr(5) : ""; }
bool shared_reference_type(const std::string& type) { return !shared_box_element(type).empty() || !weak_box_element(type).empty(); }

void check_shared_box(Expression& value, const std::string& expected) {
  if (!value.type_arguments.empty()) throw std::runtime_error("shared/weak builtins use contextual payloads, not type arguments");
  const auto count = value.kind == "shared-equal" || value.kind == "weak-equal" ? 2U : 1U;
  if (value.arguments.size() != count) throw std::runtime_error("shared/weak operation has incorrect argument count");
  const auto& first = value.arguments.at(0);
  if (value.kind == "shared-new") {
    value.type = shared_box_type(first.type);
    if (!expected.empty() && expected != value.type) throw std::runtime_error("sharedBox payload does not match its contextual SharedBox type");
  } else if (value.kind == "weak-new") {
    const auto element = shared_box_element(first.type);
    if (element.empty() || first.kind != "name") throw std::runtime_error("weakBox requires a SharedBox variable");
    value.type = shared_box_type(element,true);
  } else {
    const bool weak = value.kind == "weak-read" || value.kind == "weak-equal";
    const auto element = weak ? weak_box_element(first.type) : shared_box_element(first.type);
    if (element.empty()) throw std::runtime_error("shared/weak operation requires the matching handle type");
    if (count == 2 && value.arguments.at(1).type != first.type) throw std::runtime_error("shared/weak identity requires matching handle types");
    value.type = value.kind == "shared-read" || value.kind == "weak-read" ? record_type({{"ok","bool"},{"value",element}}) : "bool";
  }
  value.text.clear();
}
namespace {
bool expression_uses(const Expression& e) {
  if (shared_reference_type(e.type)) return true;
  for (const auto& a : e.arguments) if (expression_uses(a)) return true;
  return false;
}
bool body_uses(const std::vector<Statement>& body) {
  for (const auto& s : body) {
    if (shared_reference_type(s.type) || expression_uses(s.value) || expression_uses(s.index) || body_uses(s.body) || body_uses(s.alternative)) return true;
    for (const auto& i : s.indices) if (expression_uses(i)) return true;
    for (const auto& p : s.path) if (expression_uses(p.index)) return true;
    for (const auto& c : s.cases) if (expression_uses(c.value) || body_uses(c.body)) return true;
  }
  return false;
}
}
bool functions_use_shared_boxes(const std::vector<Function>& functions) {
  for (const auto& f : functions) {
    if (shared_reference_type(f.result_type) || body_uses(f.body)) return true;
    for (const auto& p : f.parameters) if (shared_reference_type(p.type) || expression_uses(p.default_value)) return true;
  }
  return false;
}
}

// @spatial
// @initcheck
