// @koichiro
#include "owned_arrays.hpp"
#include "owned_array_clones.hpp"
#include "owned_array_splice.hpp"
#include "owned_array_segments.hpp"
#include "owned_array_ranges.hpp"
#include "owned_array_comparison.hpp"
#include "owned_array_value_access.hpp"
#include "owned_array_layout.hpp"
#include "owned_array_transfer.hpp"
#include "owned_array_storage.hpp"
#include "owned_array_insert.hpp"
#include "owned_array_callbacks.hpp"
#include "owned_values.hpp"
#include "dynamic_arrays.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>
namespace source_frontend {
std::string owned_array_payload(const std::string& type) {
  return owned_value_element(dynamic_array_element(type));
}
std::string owned_array_builtin(const std::string& name) {
  if (name == "arrayBoxClone") return "dynamic-box-clone";
  if (name == "arrayBoxCloneRange") return "dynamic-box-clone-range";
  if (name == "arrayBoxToValues") return "dynamic-box-to-values";
  if (name == "arrayBoxExtractIf") return "dynamic-box-extract-if";
  if (name == "arrayBoxRemoveIf") return "dynamic-box-remove-if";
  if (name == "arrayBoxSplice") return "dynamic-box-splice";
  if (name == "arrayBoxExtractRange") return "dynamic-box-extract-range";
  if (name == "arrayBoxEraseRange") return "dynamic-box-erase-range";
  if (name == "arrayBoxRotateAt") return "dynamic-box-rotate-at";
  if (name == "arrayBoxFill") return "dynamic-box-fill";
  if (name == "arrayBoxCopyWithin") return "dynamic-box-copy-within";
  if (name == "arrayBoxReverse") return "dynamic-box-reverse";
  if (name == "sameValues" || name == "arrayBoxEqual") return "dynamic-box-equal";
  if (name == "arrayBoxStartsWith") return "dynamic-box-starts-with";
  if (name == "arrayBoxEndsWith") return "dynamic-box-ends-with";
  if (name == "arrayBoxIndexOf") return "dynamic-box-index-of";
  if (name == "arrayBoxLastIndexOf") return "dynamic-box-last-index-of";
  if (name == "arrayBoxIncludes") return "dynamic-box-includes";
  if (name == "arrayBoxAt") return "dynamic-box-at";
  if (name == "arrayBoxFind") return "dynamic-box-find";
  if (name == "arrayBoxFindLast") return "dynamic-box-find-last";
  if (name == "arrayBoxFindOr") return "dynamic-box-find-or";
  if (name == "arrayBoxFindLastOr") return "dynamic-box-find-last-or";
  if (name == "arrayBoxForEach") return "dynamic-box-for-each";
  if (name == "arrayBoxMap") return "dynamic-box-map";
  if (name == "arrayBoxFlatMap") return "dynamic-box-flat-map";
  if (name == "arrayBoxReduce") return "dynamic-box-reduce";
  if (name == "arrayBoxReduceRight") return "dynamic-box-reduce-right";
  if (name == "arrayBoxFindIndex") return "dynamic-box-find-index";
  if (name == "arrayBoxFindLastIndex") return "dynamic-box-find-last-index";
  if (name == "arrayBoxSome") return "dynamic-box-some";
  if (name == "arrayBoxEvery") return "dynamic-box-every";
  if (name == "arrayBoxSort") return "dynamic-box-sort";
  if (name == "arrayBoxSortBy") return "dynamic-box-sort-by";
  if (name == "arrayBoxTransform") return "dynamic-box-transform";
  if (name == "arrayBoxRetain") return "dynamic-box-retain";
  if (name == "arrayBoxCountIf") return "dynamic-box-count-if";
  if (name == "arrayBoxPush") return "dynamic-box-push";
  if (name == "arrayBoxInsert") return "dynamic-box-insert";
  if (name == "arrayBoxTransferRange") return "dynamic-box-transfer-range";
  if (name == "arrayBoxRead") return "dynamic-box-read";
  if (name == "arrayBoxWrite") return "dynamic-box-write";
  if (name == "arrayBoxReplace") return "dynamic-box-replace";
  if (name == "arrayBoxPop") return "dynamic-box-pop";
  if (name == "arrayBoxShift") return "dynamic-box-shift";
  if (name == "arrayBoxRemove") return "dynamic-box-remove";
  if (name == "arrayBoxSwap") return "dynamic-box-swap";
  if (name == "arrayBoxMove") return "dynamic-box-move";
  if (name == "arrayBoxClear") return "dynamic-box-clear";
  if (name == "arrayBoxTruncate") return "dynamic-box-truncate";
  if (name == "arrayBoxTransfer") return "dynamic-box-transfer";
  if (name == "arrayBoxTransferAll") return "dynamic-box-transfer-all";
  if (name == "arrayBoxExchange") return "dynamic-box-exchange";
  if (name == "arrayBoxReserve") return "dynamic-box-reserve";
  if (name == "arrayBoxCapacity") return "dynamic-box-capacity";
  return "";
}
void check_owned_array_access(Expression& value) {
  if (owned_array_clone_operation(value.kind)) {check_owned_array_clone(value);return;}
  if (value.kind == "dynamic-box-splice") {check_owned_array_splice(value);return;}
  if (owned_array_segment_operation(value.kind)) { check_owned_array_segment(value); return; }
  if (owned_array_range_operation(value.kind)) { check_owned_array_range(value); return; }
  if (owned_array_comparison_operation(value.kind)) { check_owned_array_comparison(value); return; }
  if (owned_array_value_access_operation(value.kind)) { check_owned_array_value_access(value); return; }
  if (owned_array_callback_operation(value.kind)) { check_owned_array_callback(value); return; }
  if (owned_array_insert_operation(value.kind)) { check_owned_array_insert(value); return; }
  if (owned_array_transfer_operation(value.kind)) { check_owned_array_transfer(value); return; }
  if (owned_array_storage_operation(value.kind)) { check_owned_array_storage(value); return; }
  if (owned_array_layout_operation(value.kind)) { check_owned_array_layout(value); return; }
  const bool extract = value.kind == "dynamic-box-pop" || value.kind == "dynamic-box-shift" || value.kind == "dynamic-box-remove";
  const bool scalar_result = value.kind == "dynamic-box-read" || extract;
  const bool indexed = value.kind != "dynamic-box-pop" && value.kind != "dynamic-box-shift";
  const auto arity = !indexed ? 1u : scalar_result ? 2u : 3u;
  if (!value.type_arguments.empty() || value.arguments.size() != arity)
    throw std::runtime_error("array Box access argument count or type arguments mismatch");
  const auto payload = owned_array_payload(value.arguments.at(0).type);
  if (payload.empty() || (indexed && !integer_type(value.arguments.at(1).type)))
    throw std::runtime_error("array Box access requires Array<Box<T>> and an integer index when indexed");
  if (!scalar_result) {
    const auto expected = value.kind == "dynamic-box-replace" ? owned_value_type(payload) : payload;
    if (value.arguments.at(2).type != expected) throw std::runtime_error("array Box access payload type mismatch");
  }
  value.type = scalar_result ? record_type({{"ok", "bool"}, {"value", payload}}) : "bool";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
