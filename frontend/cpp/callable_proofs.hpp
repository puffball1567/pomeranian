#pragma once
#include "checking.hpp"

namespace source_frontend {
bool structurally_nonnull_callable(const Expression& value);
Expression known_callable_fallback(const Expression& value);
bool same_callable_fallback(const Expression& left, const Expression& right);
void guard_known_callback(Expression& value);
namespace checking {
void retain_nonnull_callable(const Statement& declaration, Scope& scope);
}
}
