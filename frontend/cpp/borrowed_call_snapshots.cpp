#include "borrowed_call_snapshots.hpp"
#include "owned_method_calls.hpp"
#include "owned_class_setters.hpp"
#include "generic_copy_values.hpp"

namespace source_frontend {
void mark_borrowed_call_snapshots(Expression& call,
                                  const checking::Signature& signature) {
  if (call.snapshot_arguments || call.arguments.size() < 2 ||
      call.arguments.size() > signature.parameters.size() ||
      call.type_arguments.size() != signature.type_parameters.size()) return;
  for (const auto& type : call.type_arguments)
    if (!closed_snapshot_copy_type(type)) return;
  bool borrowed = false;
  for (std::size_t i = 0; i < call.arguments.size(); ++i) {
    const auto& argument = call.arguments.at(i);
    if (signature.parameters.at(i).no_consume) {
      if (argument.kind != "name" || !owned_class_setter_receiver(argument.type)) return;
      borrowed = true;
    } else if (!closed_snapshot_copy_type(argument.type) &&
               !snapshot_owner_argument(argument)) return;
  }
  call.snapshot_arguments = borrowed;
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
