#pragma once
#include <string>

namespace source_frontend {
bool native_object_type(const std::string& type);
std::string native_object_type(const std::string& header, const std::string& symbol);
}
