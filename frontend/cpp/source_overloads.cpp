// @koichiro
#include "source_overloads.hpp"
#include <map>

namespace source_frontend {
std::set<std::string> source_overload_groups(const std::vector<Function>& functions) {
  struct Group { std::size_t count = 0; bool eligible = true; };
  std::map<std::string, Group> groups;
  for (const auto& function : functions) {
    auto& group = groups[function.name];
    ++group.count;
    group.eligible = group.eligible && function.named_function &&
        function.type_parameters.empty() && !function.global_constant &&
        !function.class_member &&
        !function.class_constructor && function.foreign_cpp.empty() && !function.c_export;
  }
  std::set<std::string> result;
  for (const auto& [name, group] : groups)
    if (group.count > 1 && group.eligible) result.insert(name);
  return result;
}
}

// @spatial
// @initcheck
