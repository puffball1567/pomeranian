#pragma once
#include "checking.hpp"

namespace source_frontend::checking {
// Captures/receivers are already frozen values. Keep them before explicit
// arguments and select the existing adapter's original (pre-capture) arity.
bool lower_optional_capture_defaults(Expression& expression, const Scope& scope,
                                      Signatures& signatures);
}
