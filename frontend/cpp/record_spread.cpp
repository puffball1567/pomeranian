// @koichiro
#include "records.hpp"
#include <map>
#include <stdexcept>

namespace source_frontend {
void lower_record_spreads(Expression& expression) {
  bool spread = false;
  for (const auto& field : expression.fields) spread = spread || field.empty();
  if (!spread) return;
  std::vector<Expression> pieces;
  Expression segment{"record-new", "", {}};
  for (std::size_t i = 0; i < expression.fields.size(); ++i) {
    if (expression.fields.at(i).empty()) {
      if (!segment.fields.empty()) {
        pieces.push_back(std::move(segment));
        segment = Expression{"record-new", "", {}};
      }
      pieces.push_back(expression.arguments.at(i));
    } else {
      segment.fields.push_back(expression.fields.at(i));
      segment.arguments.push_back(expression.arguments.at(i));
    }
  }
  if (!segment.fields.empty()) pieces.push_back(std::move(segment));
  expression = Expression{"record-merge", "", std::move(pieces)};
}

void check_record_merge(Expression& expression, const std::string& expected) {
  if (expression.arguments.empty() || expression.arguments.size() > 64)
    throw std::runtime_error("record spread requires 1..64 segments");
  std::map<std::string, std::string> fields;
  for (const auto& argument : expression.arguments) {
    if (!record_type_name(argument.type)) throw std::runtime_error("record spread requires a record value");
    for (const auto& field : record_fields(argument.type)) fields[field.first] = field.second;
  }
  expression.type = record_type(RecordFields(fields.begin(), fields.end()));
  if (!expected.empty() && expected != expression.type) throw std::runtime_error("record spread shape/type mismatch");
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
