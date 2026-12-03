#pragma once
#include "overload_selection.hpp"

namespace source_frontend {
void prepare_function_overloads(std::vector<Function>& functions, const std::string& entry);
std::vector<std::string> function_overload_candidates(const std::string& name,
    const checking::Signatures& signatures);
// Empty means an ordinary non-overloaded name; existing lookup handles it.
std::string select_overloaded_function_reference(const std::string& name,
    const std::string& expected, const checking::Signatures& signatures);
}
