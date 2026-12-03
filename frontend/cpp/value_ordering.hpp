#pragma once
#include <string>

namespace source_frontend {
// Floating-point values require an explicit comparator or total-order key.
bool total_order_value_type(const std::string& type);
}
