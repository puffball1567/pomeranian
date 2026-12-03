#pragma once
#include "checking.hpp"

namespace source_frontend::checking {
void copy_callable_default_alias(const Statement& declaration, Scope& scope);
void retain_callable_defaults(const Statement& declaration, Scope& scope, const Signatures& signatures);
bool lower_default_indirect_call(Expression& expression, const Scope& scope, Signatures& signatures);
}
