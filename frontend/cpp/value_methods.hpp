#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
// Preserve the source method name while giving receiver overloads distinct
// private function identities before generating default-argument adapters.
void prepare_value_methods(std::vector<Function>& functions);
void reject_overloaded_value_method_use(const std::string& name,
                                        const checking::Signatures& signatures);
// Member names can be shadowed lexically without capturing a runtime value.
void bind_value_method_shadows(Expression& reference, const checking::Scope& scope,
                               checking::Signatures& signatures);
// Lower a checked member-call receiver to one ordinary value argument.
// Callable record fields take precedence over value-method declarations.
void lower_value_method_call(Expression& call, const checking::Scope& scope,
                             const checking::Signatures& signatures,
                             const std::function<void(Expression&, const std::string&)>& check_argument);
}
