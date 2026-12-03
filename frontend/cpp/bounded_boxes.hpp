#pragma once
#include "syntax.hpp"
namespace source_frontend {
std::string bounded_box_type(const std::string& element);
std::string bounded_box_element(const std::string& type);
void check_bounded_box(Expression& value, const std::string& expected);
}
