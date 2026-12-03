#pragma once
#include "syntax.hpp"

namespace source_frontend {
void check_rest_declarations(const std::vector<Function>& functions, const std::string& entry);
void pack_rest_arguments(Expression& call, const std::vector<Parameter>& parameters, std::size_t capture_count = 0);
}
