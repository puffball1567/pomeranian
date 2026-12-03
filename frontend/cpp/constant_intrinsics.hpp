#pragma once
#include "syntax.hpp"
#include <cstdint>

namespace source_frontend {
bool constant_builtin_name(const std::string& name);
bool constant_intrinsic_kind(const std::string& kind);
std::uint64_t evaluate_constant_intrinsic(const Expression& expression,
                                        const std::vector<std::uint64_t>& values);
}
