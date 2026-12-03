#pragma once
#include "syntax.hpp"
#include <set>

namespace source_frontend {
// Recognize effects that preserve the set of definitely initialized fields.
bool constructor_effects(const std::vector<Statement>& body,
                         const std::set<std::string>& fields,
                         const std::set<std::string>& locals,
                         std::set<std::string>& written, bool handled = false);
}
