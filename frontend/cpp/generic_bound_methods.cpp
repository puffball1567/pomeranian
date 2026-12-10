#include "generic_bound_methods.hpp"
#include "generic_function_values.hpp"
#include "generic_types.hpp"
#include "type_parameter_defaults.hpp"
#include "function_types.hpp"
#include "owning_bound_methods.hpp"
#include <stdexcept>

namespace source_frontend {
checking::Signature specialize_callable_signature(const checking::Signature& signature,
    const std::vector<std::string>& arguments) {
  const auto types = resolve_generic_arguments(signature, arguments);
  auto concrete = signature;
  for (auto& parameter : concrete.parameters)
    parameter.type = specialize_type(parameter.type, signature, types);
  concrete.result = specialize_type(signature.result, signature, types);
  return concrete;
}
checking::Signature specialize_bound_method_signature(const checking::Signature& signature,
    std::vector<std::string>& arguments, const std::string& annotation,
    const std::string& receiver_type) {
  if (signature.parameters.empty()) throw std::runtime_error("bound method requires a receiver");
  auto visible = signature;
  visible.parameters.erase(visible.parameters.begin());
  Expression reference{"name", "bound method", {}};
  arguments = resolve_generic_prefix(signature, arguments);
  reference.type_arguments = arguments;
  if (arguments.size() < signature.type_parameters.size()) {
    std::map<std::string, std::string> inferred;
    for (std::size_t i = 0; i < arguments.size(); ++i)
      inferred.emplace(signature.type_parameters.at(i), arguments.at(i));
    if (!infer_type_parameters(signature.parameters.front().type, receiver_type, inferred))
      throw std::runtime_error("bound method receiver has conflicting type arguments");
    if (is_function_type(annotation)) {
      const auto shape = function_shape(annotation);
      if (shape.parameters.size() != visible.parameters.size())
        throw std::runtime_error("bound method annotation has incompatible arity");
      for (std::size_t i = 0; i < shape.parameters.size(); ++i)
        if (!infer_type_parameters(visible.parameters.at(i).type, shape.parameters.at(i), inferred))
          throw std::runtime_error("bound method annotation conflicts with receiver type arguments");
      if (!infer_type_parameters(visible.result, shape.result, inferred))
        throw std::runtime_error("bound method result conflicts with receiver type arguments");
    }
    reference.type_arguments = resolve_generic_arguments(signature, arguments, inferred);
  }
  // Visible annotations omit the frozen receiver. Ordinary reference checking
  // proves copyability, constraints and the complete selected visible shape.
  if (owning_bound_method(signature)) {
    // A scope-local identity is not an escaping function value. Preserve the
    // concrete signature and ordinary constraints, including owning slots;
    // invocation will undergo the normal KIR ownership/instantiation checks.
    arguments = resolve_generic_arguments(signature, reference.type_arguments);
  } else {
    specialize_function_reference(reference, visible, annotation);
    arguments = reference.type_arguments;
  }
  auto concrete = specialize_callable_signature(signature, arguments);
  if (concrete.parameters.front().type != receiver_type)
    throw std::runtime_error("bound method receiver type argument mismatch");
  return concrete;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
