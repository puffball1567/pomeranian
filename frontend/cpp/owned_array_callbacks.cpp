// @koichiro
#include "owned_array_callbacks.hpp"
#include "owned_array_find.hpp"
#include "owned_arrays.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "dynamic_array_elements.hpp"
#include "function_types.hpp"
#include "generic_copy_values.hpp"
#include "callable_proofs.hpp"
#include "scalar_types.hpp"
#include "value_ordering.hpp"
#include <stdexcept>
namespace source_frontend {
bool owned_array_callback_operation(const std::string& op) {
  return op == "dynamic-box-extract-if" || op == "dynamic-box-remove-if" || owned_array_find_operation(op) || op == "dynamic-box-for-each" || op == "dynamic-box-map" || op == "dynamic-box-flat-map" || op == "dynamic-box-reduce" || op == "dynamic-box-reduce-right" || op == "dynamic-box-find-index" || op == "dynamic-box-find-last-index" || op == "dynamic-box-some" || op == "dynamic-box-every" || op == "dynamic-box-sort" || op == "dynamic-box-sort-by" || op == "dynamic-box-transform" || op == "dynamic-box-retain" || op == "dynamic-box-count-if";
}
void check_owned_array_callback(Expression& value) {
  const bool reduce = value.kind == "dynamic-box-reduce" || value.kind == "dynamic-box-reduce-right";
  const auto arity = array_algorithm_arity(value.kind);
  if (!value.type_arguments.empty() || value.arguments.size() < arity)
    throw std::runtime_error("array Box callback requires an array and callback without type arguments");
  guard_known_callback(value.arguments.at(1));
  const auto payload = owned_array_payload(value.arguments.at(0).type);
  if (payload.empty() || !is_function_type(value.arguments.at(1).type) ||
      !structurally_nonnull_callable(value.arguments.at(1)))
    throw std::runtime_error("array Box callback requires Array<Box<T>> and a proven non-null callback");
  const auto callback = function_shape(value.arguments.at(1).type);
  const auto captures = value.arguments.size() - arity;
  const auto operands = reduce ? 2u : 1u;
  if (callback.parameters.size() != captures + operands && callback.parameters.size() != captures + operands + 1)
    throw std::runtime_error("array Box callback parameter count mismatch");
  for (std::size_t i = 0; i < captures; ++i)
    if (callback.parameters.at(i) != value.arguments.at(i + arity).type ||
        !generic_copy_value_type(value.arguments.at(i + arity).type))
      throw std::runtime_error("array Box callback captures require independent copyable values");
  if (reduce) {
    const auto& seed = value.arguments.at(2).type;
    if (!generic_copy_value_type(seed) || callback.result != seed ||
        callback.parameters.at(captures) != seed || callback.parameters.at(captures + 1) != payload ||
        (callback.parameters.size() == captures + 3 && callback.parameters.back() != "i64"))
      throw std::runtime_error("array Box reduce requires (independent accumulator, payload[, index:int64]) => accumulator");
    value.type = seed; value.text.clear(); return;
  }
  const bool compare = value.kind == "dynamic-box-sort";
  if (compare) {
    if (callback.parameters.size() != captures + 2 || callback.parameters.at(captures) != payload || callback.parameters.back() != payload || !signed_integer_type(callback.result))
      throw std::runtime_error("array Box sort requires (payload, payload) => signed integer");
    value.type = "i64"; value.text.clear(); return;
  }
  if (callback.parameters.at(captures) != payload ||
      (callback.parameters.size() == captures + 2 && callback.parameters.back() != "i64"))
    throw std::runtime_error("array Box callback requires (payload[, index:int64]) parameters");
  if (value.kind == "dynamic-box-map" || value.kind == "dynamic-box-flat-map") {
    auto element = callback.result;
    if (value.kind == "dynamic-box-flat-map") {
      element = dynamic_array_element(callback.result);
      if (element.empty()) element = array_element(callback.result);
    }
    if (element.empty() || !dynamic_array_value_element(element))
      throw std::runtime_error("array Box map requires independent copyable values; flatMap requires array chunks");
    value.type = dynamic_array_type(element); value.text.clear(); return;
  }
  if (value.kind == "dynamic-box-for-each") {
    if (callback.result != "void") throw std::runtime_error("array Box forEach callback must return void");
    value.type = "void"; value.text.clear(); return;
  }
  if (value.kind == "dynamic-box-sort-by") {
    if (!total_order_value_type(callback.result))
      throw std::runtime_error("array Box sortBy requires a totally ordered integer, boolean, string or native enum key");
    value.type = "i64"; value.text.clear(); return;
  }
  if (callback.result != (value.kind == "dynamic-box-transform" ? payload : "bool"))
    throw std::runtime_error("array Box callback result type mismatch");
  if (owned_array_find_operation(value.kind)) { check_owned_array_find_result(value, payload); return; }
  if (value.kind == "dynamic-box-extract-if") { value.type = value.arguments.at(0).type; value.text.clear(); return; }
  value.type = value.kind == "dynamic-box-some" || value.kind == "dynamic-box-every" ? "bool" : "i64";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
