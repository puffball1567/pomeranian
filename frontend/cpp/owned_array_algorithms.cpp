// @koichiro
#include "owned_array_algorithms.hpp"
#include "owned_arrays.hpp"
#include <utility>

namespace source_frontend {
void lower_owned_array_algorithm(Expression& value, const CheckOverloadArgument& check) {
  std::string operation;
  if (value.kind == "array-find") operation = "dynamic-box-find";
  else if (value.kind == "array-findLast") operation = "dynamic-box-find-last";
  else if (value.kind == "array-findOr") operation = "dynamic-box-find-or";
  else if (value.kind == "array-findLastOr") operation = "dynamic-box-find-last-or";
  else if (value.kind == "array-map") operation = "dynamic-box-map";
  else if (value.kind == "array-flatMap") operation = "dynamic-box-flat-map";
  else if (value.kind == "array-reduce") operation = "dynamic-box-reduce";
  else if (value.kind == "array-reduceRight") operation = "dynamic-box-reduce-right";
  else if (value.kind == "array-findIndex") operation = "dynamic-box-find-index";
  else if (value.kind == "array-findLastIndex") operation = "dynamic-box-find-last-index";
  else if (value.kind == "array-some") operation = "dynamic-box-some";
  else if (value.kind == "array-every") operation = "dynamic-box-every";
  else if (value.kind == "array-countIf") operation = "dynamic-box-count-if";
  else if (value.kind == "array-forEach") operation = "dynamic-box-for-each";
  if (operation.empty() || value.arguments.empty()) return;

  // These algorithms infer their input without a result-type context. Resolve
  // it before callback capture/generic lowering, then preserve the checked AST
  // so lexical names, temporary receivers and initializer effects occur once.
  auto& input = value.arguments.at(0);
  check(input, "");
  if (!owned_array_payload(input.type).empty()) value.kind = std::move(operation);
  Expression checked{"checked-value", "", {}, input.type};
  checked.arguments.push_back(std::move(input));
  input = std::move(checked);
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
