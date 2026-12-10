// @koichiro
#include "generic_argument_context.hpp"
#include "generic_types.hpp"
#include "type_parameter_defaults.hpp"
#include <stdexcept>

namespace source_frontend {
std::map<std::string, std::string> generic_argument_evidence(
    const checking::Signature& signature, const std::vector<Expression>& arguments,
    std::size_t count, const std::vector<std::string>& supplied) {
  if (supplied.size() > signature.type_parameters.size() ||
      count > arguments.size() || count > signature.parameters.size())
    throw std::runtime_error("invalid generic argument evidence metadata");
  std::map<std::string, std::string> inferred;
  for (std::size_t i = 0; i < supplied.size(); ++i)
    inferred.emplace(signature.type_parameters.at(i), supplied.at(i));
  for (std::size_t i = 0; i < count; ++i)
    if (!infer_type_parameters(signature.parameters.at(i).type, arguments.at(i).type, inferred))
      throw std::runtime_error("generic type inference found incompatible earlier arguments");
  return inferred;
}
std::string generic_argument_context(const checking::Signature& signature,
    const std::vector<Expression>& arguments, std::size_t index,
    const std::vector<std::string>& supplied) {
  const auto inferred = generic_argument_evidence(signature, arguments, index, supplied);
  std::vector<std::string> selected;
  for (const auto& name : signature.type_parameters) {
    const auto found = inferred.find(name);
    selected.push_back(found == inferred.end() ? "" : found->second);
  }
  // Only an empty final rest pack keeps its established default selection.
  // Ordinary operands supply evidence before remaining defaults are applied.
  if (signature.rest_parameter && index + 1 == signature.parameters.size() &&
      empty_rest_arguments(arguments.at(index)))
    selected = resolve_generic_arguments(signature, supplied, inferred, true);
  const auto& formal = signature.parameters.at(index).type;
  if (!generic_type_arguments_available(formal, signature, selected)) return {};
  return specialize_type(formal, signature, selected);
}
}

// @spatial
// @initcheck
