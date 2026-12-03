#pragma once
#include "checking.hpp"

namespace source_frontend::checking {
// Retain a checked source rest identity without exposing a fixed Array ABI as
// an ordinary function value. No receiver or runtime environment is created.
void lower_saved_rest_function(Statement& declaration, Scope& scope,
                               const Signatures& signatures);
}
