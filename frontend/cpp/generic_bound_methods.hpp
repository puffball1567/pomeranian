#pragma once
#include "checking.hpp"

namespace source_frontend {
checking::Signature specialize_callable_signature(const checking::Signature& signature,
    const std::vector<std::string>& arguments);
checking::Signature specialize_bound_method_signature(const checking::Signature& signature,
    std::vector<std::string>& arguments, const std::string& annotation,
    const std::string& receiver_type);
}
