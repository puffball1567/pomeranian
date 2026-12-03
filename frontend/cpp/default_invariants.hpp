#pragma once
#include "syntax.hpp"

namespace source_frontend {
void project_invariant_defaults(const Function& target, Function& adapter);
void forward_invariant_defaults(std::vector<Function>& functions);
}
