#pragma once
#include "checking.hpp"

namespace source_frontend {
// The receiver must already be checked. Reads invoke a nominal class getter,
// never bind a method value or expose a writable storage location.
bool lower_class_getter_read(Expression& access, const checking::Signatures& signatures);
}
