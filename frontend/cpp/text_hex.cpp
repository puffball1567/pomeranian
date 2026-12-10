// @koichiro
#include "text_hex.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_text_hex(Expression& value) {
  if (value.kind != "string-hex-encode" && value.kind != "string-hex-decode") return false;
  if (value.arguments.size() != 1 || value.arguments.front().type != "string" || !value.type_arguments.empty())
    throw std::runtime_error("hex conversion requires one byte string without type arguments");
  value.type = record_type({{"ok", "bool"}, {"value", "string"}});
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
