// @koichiro
#include "syntax.hpp"
#include "destructure_targets.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
void expand(const std::string& kind, const Expression& pattern, Expression value,
            const std::string& type, std::size_t ordinal,
            std::vector<Statement>& out) {
  if (out.size() >= 8192) throw std::runtime_error("expanded pattern exceeds 8192 statements");
  if (pattern.kind.empty()) return;
  if (pattern.kind == "assignment-target" ||
      ((pattern.kind == "array-rest-binding" || pattern.kind == "record-rest-binding") && !pattern.arguments.empty())) {
    if (kind != "assign") throw std::runtime_error("member targets require a destructuring assignment");
    out.push_back(lower_destructure_target(pattern.arguments.at(0), value));
    return;
  }
  if (pattern.kind == "name" || pattern.kind == "array-rest-binding" || pattern.kind == "record-rest-binding") {
    Statement binding; binding.kind = kind; binding.name = pattern.text;
    binding.value = value; out.push_back(binding); return;
  }
  Statement snapshot; snapshot.kind = "const";
  snapshot.name = "$destructure_" + std::to_string(ordinal) + "_" + std::to_string(out.size());
  snapshot.type = type;
  const bool rest = pattern.kind == "array-pattern" && !pattern.arguments.empty() && pattern.arguments.back().kind == "array-rest-binding";
  snapshot.value = Expression{pattern.kind, std::to_string(pattern.arguments.size() - (rest ? 1 : 0)), {value}};
  out.push_back(snapshot);
  const Expression source{"name", snapshot.name, {}};
  for (std::size_t i = 0; i < pattern.arguments.size(); ++i) {
    Expression child;
    if (pattern.arguments.at(i).kind == "record-rest-binding") {
      child = Expression{"record-rest", "", {source}};
      for (std::size_t j = 0; j < i; ++j) child.fields.push_back(pattern.fields.at(j));
    }
    else if (pattern.kind == "record-pattern") child = Expression{"record-field", pattern.fields.at(i), {source}};
    else if (pattern.arguments.at(i).kind == "array-rest-binding") child = Expression{"array-rest", std::to_string(i), {source}};
    else child = Expression{"array-index", "", {source, Expression{"literal", std::to_string(i), {}}}};
    expand(kind, pattern.arguments.at(i), child, "", ordinal, out);
  }
}
}
std::vector<Statement> lower_destructuring(const std::string& kind,
    const Expression& pattern, Expression value,
    const std::string& type, std::size_t ordinal) {
  std::vector<Statement> out;
  expand(kind, pattern, value, type, ordinal, out);
  return out;
}
}

// @spatial
// @initcheck
