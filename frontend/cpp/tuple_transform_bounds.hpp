#pragma once
#include "syntax.hpp"
namespace source_frontend {
std::size_t tuple_bound(const Expression& value, std::size_t length, bool strict);
}
