#pragma once
#include "checking.hpp"

namespace source_frontend {
void check_class_static_qualifier(const Expression& reference, const checking::Scope& scope,
                                  const checking::Signatures& signatures);
// Resolve class-qualified reads before ordinary callable checking. Getter
// reads call the accessor; parentheses invoke its returned value, not itself.
bool lower_class_static_access(Expression& expression, const checking::Scope& scope,
                               const checking::Signatures& signatures);
}
