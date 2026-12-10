// @koichiro
#include "owning_optional_calls.hpp"
#include "owning_bound_methods.hpp"

namespace source_frontend {
bool owning_optional_target(const std::string& target,
    const checking::Signatures& signatures) {
  const auto found = signatures.find(target);
  if (found == signatures.end()) return false;
  if (owning_bound_method(found->second)) return true;
  if (target.rfind("$default_", 0) != 0) return false;
  for (const auto& [name, signature] : signatures)
    if (owning_bound_method(signature) &&
        default_adapter_name(name, found->second.parameters.size()) == target)
      return true;
  return false;
}
}
// @spatial
// @initcheck
