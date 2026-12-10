// @koichiro
#include "borrowed_array_callbacks.hpp"
#include "arrays.hpp"
#include "generic_bound_methods.hpp"
#include "function_types.hpp"
#include "owned_method_calls.hpp"
#include "owning_bound_methods.hpp"
#include <stdexcept>

namespace source_frontend {
void prepare_borrowed_array_callback(Expression& algorithm, Expression& call,
    const checking::Signature& signature) {
  if (algorithm.kind.rfind("array-", 0) != 0)
    throw std::runtime_error("borrowed callbacks require a synchronous copy-value array algorithm");
  const auto concrete = specialize_callable_signature(signature, call.arguments.at(0).type_arguments);
  const auto captures = call.arguments.size() - 1;
  if (captures > concrete.parameters.size())
    throw std::runtime_error("borrowed array callback capture count mismatch");
  std::vector<std::string> visible;
  for (std::size_t i = captures; i < concrete.parameters.size(); ++i) {
    if (!closed_snapshot_copy_type(concrete.parameters.at(i).type))
      throw std::runtime_error("borrowed array callback elements require independent values");
    visible.push_back(concrete.parameters.at(i).type);
  }
  if (concrete.result != "void" && !closed_snapshot_copy_type(concrete.result))
    throw std::runtime_error("borrowed array callback results require independent values");
  algorithm.borrowed_array_target = call.arguments.at(0).text;
  auto reference = call.arguments.at(0);
  reference.kind = "function-ref";
  reference.type = function_type(visible, concrete.result);
  call.arguments.at(0) = Expression{"checked-value", "", {std::move(reference)}};
}
void check_borrowed_array_callback(Expression& algorithm,
    const checking::Signatures& signatures) {
  const auto arity = array_algorithm_arity(algorithm.kind);
  const auto concrete = specialize_callable_signature(signatures.at(algorithm.borrowed_array_target),
      algorithm.arguments.at(1).type_arguments);
  const auto captures = algorithm.arguments.size() - arity;
  bool borrowed = false;
  for (std::size_t i = 0; i < captures; ++i) {
    const auto& argument = algorithm.arguments.at(arity + i);
    const auto& parameter = concrete.parameters.at(i);
    const bool owner = parameter.no_consume || (i == 0 && owning_bound_method(concrete));
    if (argument.type != parameter.type || (owner ? argument.kind != "name" : !closed_snapshot_copy_type(argument.type)))
      throw std::runtime_error("borrowed array callback requires stable receivers and independent value captures");
    borrowed = borrowed || owner;
  }
  if (!borrowed || !closed_snapshot_copy_type(algorithm.arguments.at(0).type))
    throw std::runtime_error("borrowed array callback requires a copy-value input and retained receiver");
  auto visible = algorithm;
  visible.arguments.resize(arity);
  check_array_algorithm(visible);
  algorithm.type = visible.type;
  algorithm.text.clear();
}
}
// @spatial
// @initcheck
// @koichiro file-wide ownership checking; no declaration follows this marker.
