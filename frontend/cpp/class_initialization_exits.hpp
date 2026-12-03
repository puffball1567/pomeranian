#pragma once
#include "syntax.hpp"
#include <set>

namespace source_frontend {
// Check a handled error-only guard without promoting its fresh field state.
bool constructor_abandoned_initialization(const Statement& statement,
                                          const std::set<std::string>& initialized,
                                          const std::set<std::string>& locals,
                                          std::set<std::string>& written);
}
