#pragma once
#include "syntax.hpp"
#include <cstdint>

namespace source_frontend::constant_floating {
std::uint64_t integer_bits(const Expression& value);
void require_environment();
template<class T> T read(const Expression& value);
template<class T> Expression store(T value);
template<class T> T converted(const Expression& value);
}
