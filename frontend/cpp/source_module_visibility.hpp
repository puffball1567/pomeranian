#pragma once
#include "checking.hpp"

namespace source_frontend {
checking::Signatures source_visible_signatures(const Function& function,
    const std::vector<Function>& functions, const checking::Signatures& all);
}
