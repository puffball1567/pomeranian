// @koichiro
#include "array_buckets.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "maps.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool array_bucket_operation(const std::string& kind) {
  return kind == "array-partition" || kind == "array-groupBy" || kind == "array-distinctBy";
}

std::string array_bucket_result(const std::string& kind, const std::string& element,
                                const std::string& callback_result) {
  if (!generic_copy_value_type(element))
    throw std::runtime_error("array bucketing requires provably copyable value elements");
  const auto array = dynamic_array_type(element);
  if (kind == "array-groupBy") return map_type(callback_result, array);
  if (kind == "array-distinctBy") {
    if (!map_key_type(callback_result)) throw std::runtime_error("distinctBy callback must return a valid Map key type");
    return array;
  }
  if (callback_result != "bool") throw std::runtime_error("partition callback must return boolean");
  return record_type({{"accepted", array}, {"rejected", array}});
}
}

// @spatial
// @initcheck
