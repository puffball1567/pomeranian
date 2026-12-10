// @koichiro
#include "sequence_snapshots.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_sequence_snapshot(Expression& value) {
  if (value.kind != "sequence-keys" && value.kind != "sequence-values" && value.kind != "sequence-entries") return false;
  if (value.arguments.size() != 1 || !value.type_arguments.empty())
    throw std::runtime_error("sequence snapshots require one receiver without type arguments");
  const auto& input = value.arguments.front().type;
  auto element = input == "string" ? "u8" : array_element(input);
  if (element.empty()) element = dynamic_array_element(input);
  if (element.empty() || !generic_copy_value_type(element))
    throw std::runtime_error("sequence snapshots require a byte string or copyable fixed/owning array");
  if (value.kind == "sequence-keys") element = "i64";
  else if (value.kind == "sequence-entries") element = record_type({{"index", "i64"}, {"value", element}});
  value.type = dynamic_array_type(element);
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
