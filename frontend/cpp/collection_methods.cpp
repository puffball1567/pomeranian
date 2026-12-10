#include "collection_methods.hpp"
#include "owned_array_methods.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "records.hpp"
#include "tuple_sequences.hpp"
#include <map>
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool has_declared_collection_method(const Expression& call,
                                    const checking::Signatures& signatures) {
  const auto& lookup = call.method_lookup.empty() ? call.text : call.method_lookup;
  for (const auto& [target, signature] : signatures) {
    if (!signature.value_method || signature.class_getter || signature.class_setter) continue;
    const auto& name = signature.value_method_name.empty() ? target : signature.value_method_name;
    if (name == (signature.class_member ? call.text : lookup)) return true;
  }
  return false;
}

bool lower_collection_method_call(Expression& call,
                                  const checking::Signatures& signatures) {
  if (call.arguments.empty()) return false;
  const auto& receiver = call.arguments.front();
  const auto& type = receiver.type;
  // Array receivers can be recognized while their element type is inferred.
  const bool deferred_array = call.text == "concat" && type.empty() && receiver.kind == "checked-value" &&
      flat_map_array_operand(receiver.arguments.at(0));
  const bool array = deferred_array || !array_element(type).empty() || !dynamic_array_element(type).empty();
  const bool map = !map_shape(type).first.empty();
  const bool tuple = positional_tuple_type(type);
  if (!array && !map && !tuple && type != "string") return false;
  // Visible declared extensions keep their existing receiver, overload and
  // lexical-shadow diagnostics, even when no overload matches this receiver.
  if (has_declared_collection_method(call, signatures)) return false;
  if (lower_owned_array_method(call)) return true;
  if (tuple) return lower_tuple_method(call);
  static const std::map<std::string, std::string> array_operations = {
    {"clone", "dynamic-box-clone"}, {"cloneRange", "dynamic-box-clone-range"}, {"toValues", "dynamic-box-to-values"}, {"extractIf", "dynamic-box-extract-if"}, {"removeIf", "dynamic-box-remove-if"}, {"splice", "dynamic-box-splice"}, {"extract", "dynamic-box-extract-range"}, {"erase", "dynamic-box-erase-range"}, {"rotateAt", "dynamic-box-rotate-at"},
    {"fill", "dynamic-box-fill"}, {"copyWithin", "dynamic-box-copy-within"}, {"reverse", "dynamic-box-reverse"},
    {"sameValues", "dynamic-box-equal"}, {"startsWith", "string-prefix"}, {"endsWith", "string-suffix"},
    {"concat", "array-concat"}, {"slice", "array-slice"}, {"flat", "array-flat"},
    {"toReversed", "array-reversed"}, {"toSpliced", "array-splice"},
    {"toFilled", "array-fill-range"}, {"toCopiedWithin", "array-copy-within"},
    {"withElement", "array-with"}, {"includes", "string-includes"},
    {"with", "sequence-with"},
    {"indexOf", "string-find"}, {"lastIndexOf", "string-find-last"},
    {"read", "dynamic-read"}, {"write", "dynamic-write"},
    {"append", "dynamic-append"}, {"pop", "dynamic-pop"},
    {"shift", "dynamic-shift"}, {"removeAt", "dynamic-remove"}, {"insertAt", "dynamic-insert"},
    {"insertAllAt", "dynamic-insert-all"},
    {"extractRange", "dynamic-extract-range"}, {"eraseRange", "dynamic-erase-range"},
    {"replaceRange", "dynamic-replace-range"}, {"exchangeRange", "dynamic-exchange-range"},
    {"chunks", "array-chunks"}, {"windows", "array-windows"},
    {"zip", "array-zip"}, {"zipExact", "array-zip-exact"}, {"unzip", "array-unzip"},
    {"distinct", "array-distinct"}, {"union", "array-union"},
    {"intersection", "array-intersection"}, {"difference", "array-difference"},
    {"join", "string-join"}, {"at", "sequence-at"},
    {"atOr", "sequence-at-or"}, {"readOr", "sequence-read-or"},
    {"toByteString", "string-from-bytes"},
    {"encodeUtf8", "string-utf8-encode"},
    {"keys", "sequence-keys"}, {"values", "sequence-values"}, {"entries", "sequence-entries"}
  };
  static const std::map<std::string, std::string> map_operations = {
    {"get", "map-get"}, {"getOr", "map-get-or"}, {"set", "map-set"}, {"has", "map-has"},
    {"pick", "map-pick"}, {"omit", "map-omit"}, {"filter", "map-filter"}, {"partition", "map-partition"},
    {"delete", "map-delete"}, {"take", "map-take"}, {"clear", "map-clear"},
    {"insertIfAbsent", "map-insert-if-absent"}, {"replace", "map-replace"}, {"exchange", "map-exchange"},
    {"keys", "map-keys"}, {"values", "map-values"},
    {"entries", "map-entries"}, {"pairs", "map-pairs"}, {"merge", "map-merge"}
  };
  static const std::map<std::string, std::string> string_operations = {
    {"isValidUtf8", "string-utf8-valid"}, {"countUtf8CodePoints", "string-utf8-count"},
    {"decodeUtf8", "string-utf8-decode"},
    {"utf8CodePointAt", "string-utf8-at"}, {"sliceUtf8CodePoints", "string-utf8-slice"},
    {"indexOfUtf8", "string-utf8-index-of"}, {"lastIndexOfUtf8", "string-utf8-last-index-of"},
    {"splitUtf8", "string-utf8-split"}, {"splitNUtf8", "string-utf8-split-n"},
    {"replaceUtf8", "string-utf8-replace"}, {"replaceAllUtf8", "string-utf8-replace-all"},
    {"toBytes", "string-to-bytes"},
    {"encodeBase64", "string-base64-encode"}, {"decodeBase64", "string-base64-decode"},
    {"encodeBase64Url", "string-base64-encode-url"}, {"decodeBase64Url", "string-base64-decode-url"},
    {"encodeHex", "string-hex-encode"}, {"decodeHex", "string-hex-decode"},
    {"repeatBytes", "string-repeat-bytes"}, {"padStartBytes", "string-pad-start-bytes"}, {"padEndBytes", "string-pad-end-bytes"},
    {"concat", "string-concat"}, {"slice", "array-slice"},
    {"includes", "string-includes"}, {"indexOf", "string-find"},
    {"lastIndexOf", "string-find-last"}, {"startsWith", "string-prefix"},
    {"endsWith", "string-suffix"}, {"replace", "string-replace"},
    {"replaceAll", "string-replace-all"},
    {"trimAscii", "string-trim-ascii"}, {"trimAsciiStart", "string-trim-ascii-start"},
    {"trimAsciiEnd", "string-trim-ascii-end"}, {"split", "string-split"}, {"splitN", "string-split-n"},
    {"toLowerAscii", "string-lower-ascii"}, {"toUpperAscii", "string-upper-ascii"},
    {"stripPrefix", "string-strip-prefix"}, {"stripSuffix", "string-strip-suffix"},
    {"cut", "string-cut"}, {"cutLast", "string-cut-last"},
    {"at", "sequence-at"}, {"read", "sequence-read"},
    {"with", "sequence-with"}, {"write", "sequence-write"},
    {"atOr", "sequence-at-or"}, {"readOr", "sequence-read-or"},
    {"keys", "sequence-keys"}, {"values", "sequence-values"}, {"entries", "sequence-entries"}
  };
  std::string operation;
  if (array && array_algorithm_name(call.text)) {
    operation = call.text == "toSorted" && call.arguments.size() == 1 ?
        "array-sorted" : "array-" + call.text;
  } else {
    const auto& operations = map ? map_operations : array ? array_operations : string_operations;
    const auto found = operations.find(call.text);
    if (found == operations.end()) return false;
    operation = found->second;
  }
  if (!call.type_arguments.empty())
    throw std::runtime_error("builtin collection methods do not accept explicit type arguments");
  if (operation == "string-join" && call.arguments.size() == 1)
    call.arguments.push_back(Expression{"string-literal", "", {}, "string"});
  if (operation == "string-to-bytes") call.type = dynamic_array_type("u8");
  call.kind = std::move(operation);
  if (call.kind != "array-concat") call.text.clear();
  return true;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
