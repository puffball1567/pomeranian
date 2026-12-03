#pragma once
#include "checking.hpp"

namespace source_frontend::checking {
bool borrowed_capture_signature(const Signature& signature);
// Restores a direct invocation, retaining private borrowed environment slots.
bool lower_borrowed_capture_call(Expression& expression, const Scope& scope,
                                 Signatures& signatures);
}
