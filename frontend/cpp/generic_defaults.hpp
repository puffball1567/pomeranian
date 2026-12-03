#pragma once
#include "syntax.hpp"

namespace source_frontend {
void configure_generic_default_adapter(const Function& target, Function& adapter,
                                      Expression& call);
}
