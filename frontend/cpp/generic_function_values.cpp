// @koichiro
#include "generic_function_values.hpp"
#include "generic_types.hpp"
#include "generic_callbacks.hpp"
#include "type_parameter_defaults.hpp"
#include "function_types.hpp"
#include "borrowed_captures.hpp"
#include <stdexcept>

namespace source_frontend {
void specialize_function_reference(Expression& value, const checking::Signature& signature,
    const std::string& expected) {
  if (checking::borrowed_capture_signature(signature))
    throw std::runtime_error("borrowed owning callables require a direct local invocation");
  std::map<std::string, std::string> inferred;
  value.type_arguments = resolve_generic_prefix(signature, value.type_arguments);
  if (value.type_arguments.size() < signature.type_parameters.size() && is_function_type(expected)) {
    for (std::size_t i = 0; i < value.type_arguments.size(); ++i)
      inferred.emplace(signature.type_parameters.at(i), value.type_arguments.at(i));
    const auto shape = function_shape(expected);
    if (shape.parameters.size() != signature.parameters.size())
      throw std::runtime_error("generic function value context has incompatible arity: " + value.text);
    for (std::size_t i = 0; i < shape.parameters.size(); ++i)
      if (!infer_type_parameters(signature.parameters.at(i).type, shape.parameters.at(i), inferred))
        throw std::runtime_error("generic function value context has conflicting type arguments: " + value.text);
    if (!infer_type_parameters(signature.result, shape.result, inferred))
      throw std::runtime_error("generic function value context has conflicting result: " + value.text);
  }
  value.type_arguments = resolve_generic_arguments(signature, value.type_arguments, inferred);
  for (std::size_t i = 0; i < value.type_arguments.size(); ++i) {
    const auto& type = value.type_arguments.at(i);
    bool symbolic = false;
    for (const auto& prefix : {"parameter:", "parameter-integer:", "parameter-signed-integer:", "parameter-unsigned-integer:", "parameter-comparable:", "parameter-ordered:", "parameter-number:", "parameter-floating:"})
      symbolic = symbolic || type.find(prefix) != std::string::npos;
    if (symbolic && !generic_callback_value_type(type))
      throw std::runtime_error("generic function values require provably copyable type arguments: " + value.text);
    if (!satisfies_generic_constraint(type, signature.type_parameter_constraints.at(i)))
      throw std::runtime_error("generic function value type argument violates its constraint: " + value.text);
  }
  std::vector<std::string> parameters;
  for (const auto& parameter : signature.parameters)
    parameters.push_back(specialize_type(parameter.type, signature, value.type_arguments));
  value.type = function_type(parameters, specialize_type(signature.result, signature, value.type_arguments));
  if (!signature.type_parameters.empty() && !expected.empty() && value.type != expected)
    throw std::runtime_error("generic function value context has an incompatible signature: " + value.text);
  value.kind = "function-ref";
}
}

// @spatial
// @initcheck
