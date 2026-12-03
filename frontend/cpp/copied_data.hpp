#pragma once
#include <string>

namespace source_frontend {
// Concrete scalar/array/record values with no embedded resource or capability.
bool copied_data_type(const std::string& type);
}
