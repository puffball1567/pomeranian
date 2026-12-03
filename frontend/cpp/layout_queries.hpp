#pragma once
#include <string>
#include <vector>
namespace source_frontend {
bool layout_value_type(const std::string& type);
void check_layout_path(std::string type, const std::vector<std::string>& fields);
unsigned bit_cast_width(const std::string& type);
}
