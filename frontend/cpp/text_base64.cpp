// @koichiro
#include "text_base64.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_text_base64(Expression& value) {
  if (value.kind != "string-base64-encode" && value.kind != "string-base64-decode" &&
      value.kind != "string-base64-encode-url" && value.kind != "string-base64-decode-url") return false;
  if (value.arguments.size() != 1 || value.arguments.front().type != "string" || !value.type_arguments.empty())
    throw std::runtime_error("Base64 conversion requires one byte string without type arguments");
  value.type = record_type({{"ok", "bool"}, {"value", "string"}});
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
