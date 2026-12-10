// @koichiro file
// @spatial file
// @initcheck file
#include "mmio.hpp"
#include <stdexcept>

namespace source_frontend {
void check_mmio(Expression& expr, const std::function<void(Expression&, const std::string&)>& check) {
  const bool write = expr.text == "mmioWrite";
  if (expr.type_arguments.size() != 1 || expr.arguments.size() != (write ? 2U : 1U))
    throw std::runtime_error("MMIO requires one explicit width, a literal address and one value for writes");
  const auto type = expr.type_arguments.front();
  if (type != "u8" && type != "u16" && type != "u32" && type != "u64")
    throw std::runtime_error("MMIO requires uint8, uint16, uint32 or uint64");
  auto& address = expr.arguments.front();
  if (address.kind != "literal") throw std::runtime_error("MMIO address must be an integer literal");
  check(address, "u64");
  if (write) {
    auto& value = expr.arguments.at(1);
    check(value, type);
    if (value.type != type) throw std::runtime_error("MMIO write value must match the declared width");
  }
  expr.kind = write ? "mmio-write" : "mmio-read";
  expr.type = write ? "void" : type;
  expr.text.clear();
  expr.type_arguments.clear();
}
}
