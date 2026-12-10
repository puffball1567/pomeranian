// @koichiro
#include "source_module_visibility.hpp"

namespace source_frontend {
checking::Signatures source_visible_signatures(const Function& function,
    const std::vector<Function>& functions, const checking::Signatures& all) {
  if (function.source_module.empty()) return all;
  checking::Signatures visible;
  for (const auto& candidate : functions) {
    const auto target = all.find(candidate.default_target);
    const bool imported_overload_default = target != all.end() &&
        ((!target->second.function_overload_name.empty() &&
          function.source_imports.count(target->second.function_overload_name)) ||
         (target->second.value_method && !target->second.class_member &&
          function.source_imports.count(target->second.value_method_name)));
    if (candidate.source_module == function.source_module || function.source_imports.count(candidate.name) ||
        function.source_imports.count(candidate.default_target) ||
        imported_overload_default ||
        (!candidate.function_overload_name.empty() && function.source_imports.count(candidate.function_overload_name)) ||
        (candidate.value_method && !candidate.class_member && function.source_imports.count(candidate.value_method_name)))
      visible.emplace(candidate.name, all.at(candidate.name));
  }
  return visible;
}
}

// @spatial
// @initcheck
