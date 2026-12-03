#pragma once
#include "checking.hpp"

namespace source_frontend {
void check_type_parameter_defaults(const checking::Signature& signature);
std::vector<std::string> resolve_generic_arguments(const checking::Signature& signature,
    const std::vector<std::string>& supplied, const std::map<std::string, std::string>& inferred = {},
    bool allow_missing = false);
bool empty_rest_arguments(const Expression& value);
std::vector<std::string> resolve_generic_prefix(const checking::Signature& signature,
    const std::vector<std::string>& supplied);
}
