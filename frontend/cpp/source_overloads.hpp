#pragma once
#include "syntax.hpp"
#include <set>

namespace source_frontend {
// Source aliases can name an ordinary overload group. Native ABI publication
// still requires a separately named concrete wrapper.
std::set<std::string> source_overload_groups(const std::vector<Function>& functions);
}
