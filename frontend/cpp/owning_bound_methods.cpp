// @koichiro
#include "owning_bound_methods.hpp"
#include "owned_class_setters.hpp"

namespace source_frontend {
bool owning_bound_method(const checking::Signature& signature) {
  return signature.class_member && signature.value_method &&
      !signature.class_getter && !signature.class_setter &&
      !signature.parameters.empty() &&
      owned_class_setter_receiver(signature.parameters.front().type);
}
}
// @spatial
// @initcheck
