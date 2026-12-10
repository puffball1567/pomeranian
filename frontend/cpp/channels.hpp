#pragma once
#include "syntax.hpp"
namespace source_frontend {
std::string channel_type(const std::string& element);
std::string channel_element(const std::string& type);
void check_channel(Expression& value);
bool functions_use_synchronized_storage(const std::vector<Function>& functions);
}
