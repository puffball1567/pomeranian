// @koichiro
#include "dynamic_algorithms.hpp"
#include "array_buckets.hpp"
#include "dynamic_arrays.hpp"
#include "dynamic_array_elements.hpp"
#include "arrays.hpp"
#include "function_types.hpp"
#include "scalar_types.hpp"
#include "callable_proofs.hpp"
#include "value_ordering.hpp"
#include <stdexcept>

namespace source_frontend {
void check_dynamic_array_algorithm(Expression& value) {
  const bool reduce = value.kind == "array-reduce" || value.kind == "array-reduceRight";
  const bool find = array_find_kind(value.kind);
  const bool compare = value.kind == "array-toSorted";
  const bool keys = value.kind == "array-toSortedBy";
  const bool buckets = array_bucket_operation(value.kind);
  if (!reduce && value.kind != "array-map" && value.kind != "array-every" &&
      value.kind != "array-some" && value.kind != "array-findIndex" &&
      value.kind != "array-findLastIndex" && value.kind != "array-countIf" &&
      value.kind != "array-forEach" && value.kind != "array-filter" &&
      value.kind != "array-flatMap" && !find && !compare && !keys && !buckets)
    throw std::runtime_error("this callback algorithm is not connected for dynamic Arrays");
  const std::size_t arity = array_algorithm_arity(value.kind);
  if (value.arguments.size() < arity || !is_function_type(value.arguments.at(1).type))
    throw std::runtime_error("dynamic algorithm requires an Array and typed callback");
  if (!value.type_arguments.empty()) throw std::runtime_error("dynamic algorithms do not accept type arguments");
  if (!structurally_nonnull_callable(value.arguments.at(1)))
    throw std::runtime_error("dynamic algorithm callback must be a function reference or have a non-null fallback");
  auto element = dynamic_array_element(value.arguments.at(0).type);
  if (element.empty() && buckets) element = array_element(value.arguments.at(0).type);
  if (element.empty() && value.kind == "array-filter") {
    element = array_element(value.arguments.at(0).type);
    if (element.empty() || !dynamic_array_value_element(element))
      throw std::runtime_error("fixed filter requires provably copyable value elements");
  }
  if (element.empty()) throw std::runtime_error("owning algorithm requires an Array or supported fixed array input");
  auto callback = function_shape(value.arguments.at(1).type);
  const auto captures = value.arguments.size() - arity;
  if (callback.parameters.size() < captures) throw std::runtime_error("dynamic callback capture count mismatch");
  for (std::size_t i = 0; i < captures; ++i)
    if (callback.parameters.at(i) != value.arguments.at(arity + i).type)
      throw std::runtime_error("dynamic callback capture type mismatch");
  callback.parameters.erase(callback.parameters.begin(), callback.parameters.begin() + captures);
  if (compare) {
    if (callback.parameters != std::vector<std::string>{element, element} ||
        !signed_integer_type(callback.result))
      throw std::runtime_error("dynamic toSorted requires (element, element) => signed integer");
    value.type = value.arguments.at(0).type;
  } else if (reduce) {
    const auto& initial = value.arguments.at(2).type;
    if ((callback.parameters != std::vector<std::string>{initial, element} &&
         callback.parameters != std::vector<std::string>{initial, element, "i64"}) || callback.result != initial)
      throw std::runtime_error("dynamic reduce requires (accumulator, element[, index:int64]) => accumulator");
    value.type = initial;
  } else {
    if (callback.parameters != std::vector<std::string>{element} &&
        callback.parameters != std::vector<std::string>{element, "i64"})
      throw std::runtime_error("dynamic callback parameter mismatch");
    if (buckets) {
      value.type = array_bucket_result(value.kind, element, callback.result);
    } else if (keys) {
      if (!total_order_value_type(callback.result))
        throw std::runtime_error("dynamic toSortedBy requires totally ordered integer, boolean, string or native enum keys");
      value.type = value.arguments.at(0).type;
    } else if (value.kind == "array-flatMap") {
      auto flattened = dynamic_array_element(callback.result);
      if (flattened.empty()) flattened = array_element(callback.result);
      if (flattened.empty()) throw std::runtime_error("dynamic flatMap callback must return a fixed or dynamic array");
      value.type = dynamic_array_type(flattened);
    } else if (value.kind == "array-map") value.type = dynamic_array_type(callback.result);
    else if (value.kind == "array-forEach") {
      if (callback.result != "void") throw std::runtime_error("forEach callback must return void");
      value.type = "void";
    } else {
      if (callback.result != "bool") throw std::runtime_error("dynamic predicate must return boolean");
      if (find) check_array_find_result(value, element);
      else if (value.kind == "array-filter") value.type = dynamic_array_type(element);
      else value.type = value.kind == "array-every" || value.kind == "array-some" ? "bool" : "i64";
    }
  }
  value.text.clear();
}
}

// @spatial
// @initcheck
