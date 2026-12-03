#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool array_bucket_operation(const std::string& kind);
std::string array_bucket_result(const std::string& kind, const std::string& element,
                                const std::string& callback_result);
}
