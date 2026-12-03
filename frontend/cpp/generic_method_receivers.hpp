#pragma once
#include "checking.hpp"

namespace source_frontend {
bool method_receiver_matches(const checking::Signature& signature,
    const std::string& receiver_type);
}
