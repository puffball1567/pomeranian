#pragma once
#include "syntax.hpp"

namespace source_frontend {
std::string shared_box_type(const std::string& element, bool weak = false);
std::string shared_box_element(const std::string& type);
std::string weak_box_element(const std::string& type);
bool shared_reference_type(const std::string& type);
void check_shared_box(Expression& value, const std::string& expected);
bool functions_use_shared_boxes(const std::vector<Function>& functions);
}
