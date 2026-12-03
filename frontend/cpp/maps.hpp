#pragma once
#include "syntax.hpp"
#include <utility>

namespace source_frontend {
bool map_key_type(const std::string& type);
std::string map_type(const std::string& key, const std::string& value);
std::pair<std::string, std::string> map_shape(const std::string& type);
void check_map(Expression& value);
bool functions_use_maps(const std::vector<Function>& functions);
}
