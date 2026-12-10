// @koichiro
#include "arrays.hpp"
#include "array_buckets.hpp"
#include "owned_array_find.hpp"
#include "dynamic_arrays.hpp"
#include "dynamic_array_elements.hpp"
#include "dynamic_algorithms.hpp"
#include "function_types.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "callable_proofs.hpp"
#include "value_ordering.hpp"
#include <stdexcept>

namespace source_frontend {
void check_array_value_search(Expression& value) {
  if (value.arguments.size() != 2 && value.arguments.size() != 3)
    throw std::runtime_error("array value search requires two arguments and an optional int64 start");
  if (value.arguments.size() == 3 && value.arguments.at(2).type != "i64")
    throw std::runtime_error("array value search start must be int64");
  const auto element = array_element(value.arguments.at(0).type);
  if (element.empty() || element != value.arguments.at(1).type || !comparable_value_type(element))
    throw std::runtime_error("array value search requires matching comparable elements");
  value.type = value.kind == "array-includes-value" ? "bool" : "i64";
  value.text.clear();
}
bool array_algorithm_name(const std::string& name) {
  return name == "toSorted" || name == "flatMap" || name == "map" || name == "filter" || name == "reduce" || name == "reduceRight" || name == "every" || name == "some" ||
         name == "findIndex" || name == "findLastIndex" || name == "countIf" || name == "forEach" || name == "toSortedBy" ||
         name == "partition" || name == "groupBy" || name == "distinctBy" ||
         array_find_kind("array-" + name);
}
unsigned array_algorithm_arity(const std::string& kind) {
  return owned_array_find_fallback(kind) || kind == "dynamic-box-reduce" || kind == "dynamic-box-reduce-right" || kind == "array-reduce" || kind == "array-reduceRight" ||
         kind == "array-findOr" || kind == "array-findLastOr" ? 3u : 2u;
}
void check_array_algorithm(Expression& value) {
  const bool reduce = value.kind == "array-reduce" || value.kind == "array-reduceRight";
  const auto arity = array_algorithm_arity(value.kind);
  if (value.arguments.size() < arity) throw std::runtime_error("array algorithm argument count mismatch");
  guard_known_callback(value.arguments.at(1));
  if (!dynamic_array_element(value.arguments.at(0).type).empty() || value.kind == "array-filter" || array_bucket_operation(value.kind)) {
    check_dynamic_array_algorithm(value);
    return;
  }
  const auto& source = value.arguments.at(0).type;
  const auto element = array_element(source);
  if (element.empty() || !is_function_type(value.arguments.at(1).type)) throw std::runtime_error("array algorithm requires a fixed array and typed callback");
  auto callback = function_shape(value.arguments.at(1).type);
  const auto captures = value.arguments.size() - arity;
  if (callback.parameters.size() < captures) throw std::runtime_error("array callback capture count mismatch");
  for (std::size_t i = 0; i < captures; ++i)
    if (callback.parameters.at(i) != value.arguments.at(arity + i).type)
      throw std::runtime_error("array callback capture type mismatch");
  callback.parameters.erase(callback.parameters.begin(), callback.parameters.begin() + captures);
  if (value.kind == "array-toSorted") {
    if (callback.parameters != std::vector<std::string>{element, element} ||
        !signed_integer_type(callback.result))
      throw std::runtime_error("toSorted comparator requires (element, element) => signed integer");
    value.type = source;
  } else if (reduce) {
    const auto& initial = value.arguments.at(2).type;
    if ((callback.parameters != std::vector<std::string>{initial, element} &&
         callback.parameters != std::vector<std::string>{initial, element, "i64"}) || callback.result != initial)
      throw std::runtime_error("reduce requires (accumulator, element[, index:int64]) => accumulator");
    value.type = initial;
  } else {
    if (callback.parameters != std::vector<std::string>{element} &&
        callback.parameters != std::vector<std::string>{element, "i64"}) throw std::runtime_error("array callback parameter mismatch");
    if (value.kind == "array-map") {
      value.type = array_type(source.substr(6, source.find(':', 6) - 6), callback.result);
    } else if (value.kind == "array-flatMap") {
      auto flattened = dynamic_array_element(callback.result);
      if (flattened.empty()) flattened = array_element(callback.result);
      if (!dynamic_array_value_element(element) || !dynamic_array_value_element(flattened) ||
          !structurally_nonnull_callable(value.arguments.at(1)))
        throw std::runtime_error("owning flatMap on fixed input requires copyable value elements and a non-null array callback");
      value.type = dynamic_array_type(flattened);
    } else if (value.kind == "array-toSortedBy") {
      if (!total_order_value_type(callback.result))
        throw std::runtime_error("toSortedBy requires a totally ordered integer, boolean, string or native enum key");
      value.type = source;
    } else if (value.kind == "array-forEach") {
      if (callback.result != "void") throw std::runtime_error("forEach callback must return void");
      value.type = "void";
    } else {
      if (callback.result != "bool") throw std::runtime_error("array predicate must return boolean");
      if (array_find_kind(value.kind)) check_array_find_result(value, element);
      else value.type = (value.kind == "array-every" || value.kind == "array-some") ? "bool" : "i64";
    }
  }
  value.text.clear();
}
}

// @spatial
// @initcheck
