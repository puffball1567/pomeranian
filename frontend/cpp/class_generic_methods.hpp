#pragma once
#include "syntax.hpp"

namespace source_frontend {
// Preserve the declaration tokens; ordinary generic parsing validates names,
// constraints and defaults after class expansion.
std::vector<Token> parse_class_method_generics(const std::vector<Token>& tokens,
    std::size_t& position);
bool supports_static_method_generics(const Function& function);
bool supports_instance_method_generics(const Function& function);
}
