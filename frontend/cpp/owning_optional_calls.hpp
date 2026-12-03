#pragma once
#include "checking.hpp"

namespace source_frontend {
// Includes existing default adapters whose original method retains its owner.
bool owning_optional_target(const std::string& target,
    const checking::Signatures& signatures);
}
