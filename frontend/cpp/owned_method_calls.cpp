// @koichiro
#include "owned_method_calls.hpp"
#include "generic_copy_values.hpp"
#include "owned_class_setters.hpp"
#include "owned_values.hpp"
#include "owned_arrays.hpp"
#include "bounded_boxes.hpp"
#include "native_objects.hpp"
#include "generic_types.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "records.hpp"
#include "function_types.hpp"

namespace source_frontend {
// The snapshot owns a concrete copy, rather than a symbolic lifetime or owner.
bool closed_snapshot_copy_type(const std::string& type) {
  if (!generic_copy_value_type(type) || !generic_parameter_name(type).empty()) return false;
  const auto fixed = array_element(type);
  if (!fixed.empty()) return closed_snapshot_copy_type(fixed);
  const auto dynamic = dynamic_array_element(type);
  if (!dynamic.empty()) return closed_snapshot_copy_type(dynamic);
  const auto map = map_shape(type);
  if (!map.first.empty()) return closed_snapshot_copy_type(map.first) && closed_snapshot_copy_type(map.second);
  if (record_type_name(type))
    for (const auto& field : record_fields(type))
      if (!closed_snapshot_copy_type(field.second)) return false;
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    for (const auto& parameter : shape.parameters)
      if (!closed_snapshot_copy_type(parameter)) return false;
    return shape.result == "void" || closed_snapshot_copy_type(shape.result);
  }
  return true;
}

namespace {
bool whole_owner_argument(const Expression& value) {
  if (owned_value_element(value.type).empty() && owned_array_payload(value.type).empty() &&
      !owned_record_type(value.type) && !owned_class_setter_receiver(value.type) &&
      bounded_box_element(value.type).empty() && !native_object_type(value.type)) return false;
  static constexpr const char* kinds[] = {"name", "owned-new", "bounded-new", "dynamic-new",
    "dynamic-append", "dynamic-concat", "dynamic-reversed", "dynamic-slice",
    "record-new", "class-new", "record-merge", "call", "select", "dynamic-box-clone",
    "dynamic-box-clone-range", "dynamic-box-extract-if", "dynamic-box-splice"};
  for (const auto* kind : kinds) if (value.kind == kind) return true;
  return false;
}

bool owner_field_argument(const Expression& value) {
  if (value.kind != "record-field" || value.arguments.size() != 1 ||
      (owned_value_element(value.type).empty() && owned_array_payload(value.type).empty())) return false;
  const auto& root = value.arguments.front();
  return whole_owner_argument(root) &&
      (owned_record_type(root.type) || owned_class_setter_receiver(root.type));
}
}
bool snapshot_owner_argument(const Expression& value) {
  return whole_owner_argument(value) || owner_field_argument(value);
}
void mark_owned_method_snapshots(Expression& call, const checking::Signature& signature) {
  call.snapshot_arguments = false;
  if (!signature.class_member || !signature.value_method || signature.class_getter ||
      signature.class_setter ||
      call.arguments.empty() || call.arguments.size() > signature.parameters.size() ||
      (signature.rest_parameter && call.arguments.size() != signature.parameters.size())) return;
  if (call.type_arguments.size() != signature.type_parameters.size()) return;
  for (const auto& type : call.type_arguments)
    if (!closed_snapshot_copy_type(type)) return;
  const auto& receiver = call.arguments.front();
  if (!owned_class_setter_receiver(receiver.type) ||
      (receiver.kind == "name" ? call.arguments.size() < 2 : !whole_owner_argument(receiver))) return;
  for (std::size_t i = 1; i < call.arguments.size(); ++i)
    if (!generic_copy_value_type(call.arguments.at(i).type) && !whole_owner_argument(call.arguments.at(i)) &&
        !owner_field_argument(call.arguments.at(i))) return;
  call.snapshot_arguments = true;
}

std::map<std::string, std::string> owned_receiver_types(const std::vector<Function>& functions) {
  std::map<std::string, std::string> receivers;
  for (const auto& fn : functions)
    if (fn.class_member && fn.value_method && !fn.parameters.empty() &&
        owned_record_type(fn.parameters.front().type))
      receivers.emplace(fn.name, fn.parameters.front().type);
  bool changed = true;
  while (changed) {
    changed = false;
    for (const auto& fn : functions) {
      if (fn.default_target.empty() || fn.parameters.empty()) continue;
      const auto target = receivers.find(fn.default_target);
      if (target != receivers.end() && fn.parameters.front().type == target->second &&
          receivers.emplace(fn.name, target->second).second) changed = true;
    }
  }
  return receivers;
}
}
// @spatial
// @initcheck
