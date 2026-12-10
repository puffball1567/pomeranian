// @koichiro
#include "text_sizing.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_text_sizing(Expression& value) {
  const bool repeat = value.kind == "string-repeat-bytes";
  if (!repeat && value.kind != "string-pad-start-bytes" && value.kind != "string-pad-end-bytes")
    return false;
  if (value.arguments.size() != (repeat ? 3u : 4u) || !value.type_arguments.empty())
    throw std::runtime_error("byte sizing requires a string, count or width, and output byte limit; padding also requires a pattern");
  if (value.arguments.front().type != "string" ||
      (!repeat && value.arguments.at(2).type != "string"))
    throw std::runtime_error("byte sizing requires byte-string input and padding pattern");
  if (value.arguments.at(1).type != "i64" || value.arguments.back().type != "i64")
    throw std::runtime_error("byte sizing counts, widths and limits must be int64");
  value.type = record_type({{"ok", "bool"}, {"value", "string"}});
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
