// @koichiro
#include "source_type_exports.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "function_types.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include "native_enums.hpp"
#include "native_objects.hpp"
#include "native_structs.hpp"
#include "native_unions.hpp"
#include "owned_values.hpp"
#include "safe_references.hpp"
#include "shared_boxes.hpp"
#include "bounded_boxes.hpp"
#include "tagged_unions.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
void check_type(const std::string& type, unsigned depth = 0) {
  if (depth > 32) throw std::runtime_error("exported type nesting exceeds 32");
  if (native_enum_type(type) || is_tagged_union_type(type)) return;
  const auto owner_payload = owned_value_element(type);
  if (!owner_payload.empty()) { owned_value_type(owner_payload); return; }
  // Publishing an alias creates no reference value or longer lifetime. Keep
  // aggregate/callable embedding excluded; use sites retain lexical checks.
  const auto reference_payload = reference_element(type);
  if (depth == 0 && !reference_payload.empty()) {
    reference_type(reference_payload);
    return;
  }
  // Handle aliases publish a type, not a retained allocation or a pool slot.
  // Validate their concrete payload and keep structural embedding excluded.
  if (depth == 0) {
    const auto shared_payload = shared_box_element(type);
    if (!shared_payload.empty()) { shared_box_type(shared_payload); return; }
    const auto weak_payload = weak_box_element(type);
    if (!weak_payload.empty()) { shared_box_type(weak_payload, true); return; }
    const auto bounded_payload = bounded_box_element(type);
    if (!bounded_payload.empty()) { bounded_box_type(bounded_payload); return; }
  }
  // A standalone native owner alias carries no storage or lifetime of its own.
  // Its use still passes ordinary move/borrow validation; embedding owners in
  // exported structural aliases remains outside this publication profile.
  if (depth == 0 && native_object_type(type)) return;
  if (depth == 0 && (native_union_type(type) || native_struct_type(type) || native_struct_array_type(type))) return;
  if (type == "bool" || type == "string" || numeric_type(type) || complex_type(type)) return;
  const auto element = array_element(type);
  if (!element.empty()) { check_type(element, depth + 1); return; }
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) { check_type(dynamic, depth + 1); return; }
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type)) check_type(field.second, depth + 1);
    return;
  }
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& parameter : shape.parameters) check_type(parameter, depth + 1);
    if (shape.result != "void") check_type(shape.result, depth + 1);
    return;
  }
  const auto map = map_shape(type);
  if (!map.first.empty()) { check_type(map.first, depth + 1); check_type(map.second, depth + 1); return; }
  throw std::runtime_error("source type exports require concrete value types or standalone native owners");
}
}
void publish_source_type(const std::string& name, const std::string& type, const std::string& origin,
    const std::map<std::string, std::string>& value_exports,
    SourceTypeExports& type_exports) {
  check_type(type);
  if (origin.empty() || value_exports.count(name) || type_exports.types.count(name) || type_exports.origins.count(name))
    throw std::runtime_error("duplicate or conflicting source type export: " + name);
  type_exports.types.emplace(name, type);
  type_exports.origins.emplace(name, origin);
}
void publish_local_source_type(const std::string& local, const std::string& published,
    const ParsedSource& parsed, const std::map<std::string, std::string>& imported_origins,
    const std::string& origin_prefix, const std::map<std::string, std::string>& value_exports,
    SourceTypeExports& type_exports) {
  const auto type = parsed.source_types.find(local);
  if (type == parsed.source_types.end()) throw std::runtime_error("local source type is not declared: " + local);
  const auto origin = parsed.declared_types.count(local) ? origin_prefix + local : imported_origins.at(local);
  publish_source_type(published, type->second, origin, value_exports, type_exports);
}
}

// @spatial
// @initcheck
