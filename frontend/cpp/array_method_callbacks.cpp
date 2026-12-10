// @koichiro
#include "array_method_callbacks.hpp"
#include "array_callback_overloads.hpp"
#include "array_method_overload_inference.hpp"
#include "arrays.hpp"
#include "class_getters.hpp"
#include "collection_access.hpp"
#include "generic_copy_values.hpp"
#include "method_overloads.hpp"
#include "records.hpp"
#include "owned_class_setters.hpp"
#include "owning_bound_methods.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
void lower_array_method_callback(Expression& value, const checking::Scope& scope,
    checking::Signatures& signatures, const CheckOverloadArgument& check) {
  const auto arity = array_algorithm_arity(value.kind);
  if (value.arguments.size() != arity) return;
  auto& access = value.arguments.at(1);
  if (access.kind != "record-field") return;
  if (access.arguments.size() != 1) throw std::runtime_error("invalid array method receiver");
  auto& receiver = access.arguments.front();
  check(receiver, "");
  if (lower_class_getter_read(access, signatures)) return;
  bool property = false;
  if (record_type_name(receiver.type))
    for (const auto& field : record_fields(receiver.type)) property = property || field.first == access.text;
  Expression checked{"checked-value", "", {}, receiver.type};
  checked.arguments.push_back(std::move(receiver));
  receiver = std::move(checked);
  if (property || lower_collection_property(access)) return;
  const bool borrowed = owned_class_setter_receiver(receiver.type);
  if (!generic_copy_value_type(receiver.type) && !borrowed)
    throw std::runtime_error("array method callbacks require an independent copyable or retained owning receiver");
  if (borrowed && receiver.arguments.at(0).kind != "name")
    throw std::runtime_error("temporary owning array callbacks require a saved const method binding");
  const auto candidates = value_method_candidates(access.text, receiver.type, scope, signatures, access.method_lookup);
  bool generic_group = false;
  for (const auto& target : candidates) {
    const auto& signature = signatures.at(target);
    if (candidates.size() == 1 && signature.rest_parameter)
      throw std::runtime_error("rest method callbacks require an explicit adapter");
    generic_group = generic_group || !signature.type_parameters.empty();
  }
  auto types = std::move(access.type_arguments);
  auto snapshot = std::move(receiver);
  access = Expression{"name", candidates.front(), {}};
  access.type_arguments = std::move(types);
  // Append only after replacing the callback: growing the argument vector
  // invalidates references into it. The receiver is a synchronous environment
  // snapshot, evaluated after the input and before an eager seed.
  value.arguments.push_back(std::move(snapshot));
  if (candidates.size() > 1) {
    if (generic_group) select_inferred_array_method_overload(value, candidates, signatures, check);
    else select_array_callback_candidates(value, candidates, 1, signatures, check);
  }
  if (borrowed) {
    const auto& selected = signatures.at(value.arguments.at(1).text);
    if (!owning_bound_method(selected))
      throw std::runtime_error("owning array callbacks require a nonconsuming class method");
    // The common callback inference pass freezes type arguments before
    // constructing the borrowed direct-target descriptor.
  }
}
}

// @spatial
// @initcheck
