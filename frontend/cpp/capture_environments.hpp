#pragma once
#include "checking.hpp"

namespace source_frontend::checking {
struct CaptureEnvironment {
  std::vector<Parameter> parameters;
  std::vector<Expression> actuals;
  std::map<std::string, Binding> callables;
  std::set<std::string> snapshot_only = {};
  std::map<std::string, Expression> callable_fallbacks = {};
};
// Flatten statically bound environments into value parameters and NoConsume
// receiver borrows. Reused storage identities need only one environment slot.
// Private constructor leaves may snapshot initialized mutable values; their
// resulting parameters remain immutable. User closure rules are unchanged.
CaptureEnvironment capture_environment(const Expression& reference, const Scope& scope,
                                       bool constructor_snapshot = false);
void check_capture_environment(const Signature& signature, const CaptureEnvironment& environment);
void install_captured_callables(Scope& scope, const Signature& signature);
}
