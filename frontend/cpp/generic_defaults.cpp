// @koichiro
#include "generic_defaults.hpp"
#include "generic_types.hpp"
#include <stdexcept>

namespace source_frontend {
void configure_generic_default_adapter(const Function& target, Function& adapter,
                                      Expression& call) {
  adapter.type_parameters = target.type_parameters;
  adapter.type_parameter_constraints = target.type_parameter_constraints;
  adapter.type_parameter_defaults = target.type_parameter_defaults;
  for (std::size_t i = 0; i < target.type_parameters.size(); ++i) {
    // Forward every parameter, including ones absent from the adapter's value
    // signature. They may be needed only by an omitted default or empty rest.
    call.type_arguments.push_back(generic_parameter_type(target.type_parameters.at(i),
        target.type_parameter_constraints.at(i)));
  }
}
}

// @spatial
// @initcheck
