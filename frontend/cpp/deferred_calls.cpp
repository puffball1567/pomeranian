// @koichiro
#include "deferred_calls.hpp"
#include <map>
#include <stdexcept>

namespace source_frontend {
namespace {
void check_body(const std::vector<Statement>& body, const std::map<std::string, bool>& allowed) {
  for (const auto& s : body) {
    if (s.kind == "defer") {
      const auto found = allowed.find(s.value.text);
      if (found == allowed.end() || !found->second)
        throw std::runtime_error("defer requires a nonthrowing direct void call: " + s.value.text);
    }
    check_body(s.body, allowed); check_body(s.alternative, allowed);
    for (const auto& c : s.cases) check_body(c.body, allowed);
  }
}
}
void check_deferred_calls(const std::vector<Function>& functions) {
  std::map<std::string, bool> allowed;
  for (const auto& f : functions)
    allowed.emplace(f.name, !f.throws_source_error && f.result_type == "void");
  for (const auto& f : functions) check_body(f.body, allowed);
}
}

// @spatial
// @initcheck
