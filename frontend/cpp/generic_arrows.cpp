// @koichiro
#include "generic_arrows.hpp"
#include "generic_types.hpp"

namespace source_frontend {
void inherit_arrow_type_parameters(Function& function, const std::vector<std::string>& names,
    const std::map<std::string, std::string>& constraints) {
  // Declaration order matters, including parameters used only in a body,
  // capture or default. These are lexical arguments, not new inferred defaults.
  function.type_parameters = names;
  function.type_parameter_defaults.assign(names.size(), "");
  for (const auto& name : names)
    function.type_parameter_constraints.push_back(constraints.at(name));
}

void forward_arrow_type_parameters(Expression& reference, const Function& function) {
  for (std::size_t i = 0; i < function.type_parameters.size(); ++i)
    reference.type_arguments.push_back(generic_parameter_type(function.type_parameters.at(i),
        function.type_parameter_constraints.at(i)));
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
