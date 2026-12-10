#include "generic_method_receivers.hpp"
#include "generic_types.hpp"

namespace source_frontend {
bool method_receiver_matches(const checking::Signature& signature,
    const std::string& receiver_type) {
  if (signature.parameters.empty()) return false;
  const auto& formal = signature.parameters.front().type;
  if (signature.type_parameters.empty()) return formal == receiver_type;
  std::map<std::string, std::string> inferred;
  if (!infer_type_parameters(formal, receiver_type, inferred)) return false;
  std::vector<std::string> arguments(signature.type_parameters.size());
  for (std::size_t i = 0; i < arguments.size(); ++i) {
    const auto found = inferred.find(signature.type_parameters.at(i));
    if (found == inferred.end()) continue;
    if (!satisfies_generic_constraint(found->second, signature.type_parameter_constraints.at(i))) return false;
    arguments.at(i) = found->second;
  }
  // Inference may leave an unrelated parameter unresolved. Exact receiver
  // substitution still rejects container-shape and repeated-parameter mismatches.
  return specialize_type(formal, signature, arguments) == receiver_type;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
