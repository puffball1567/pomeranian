#pragma once
#include "syntax.hpp"
namespace source_frontend {
bool functions_use_source_errors(const std::vector<Function>& functions);
void infer_source_errors(std::vector<Function>& functions, const std::string& entry);
}
