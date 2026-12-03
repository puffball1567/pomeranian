#pragma once
#include <cstddef>
#include <string>

namespace source_frontend {
bool floating_type(const std::string& type);
bool numeric_type(const std::string& type);
bool floating_spelling(const std::string& text);
std::string numeric_literal_token(const std::string& source, std::size_t& position);
void check_floating_literal(const std::string& text, const std::string& type);
bool floating_arithmetic(const std::string& operation);
}
