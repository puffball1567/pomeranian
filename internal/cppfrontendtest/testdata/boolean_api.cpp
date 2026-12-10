// @koichiro
#include "boolean_api.hpp"
#include "inout_status.cpp"
namespace boolean_api {
void fields(bool input, std::int32_t mode, bool* mask, std::size_t count,
            bool& ready, std::uint8_t* tag) noexcept {
  inout_status::tick();
  if (mode == 0) {
    for (std::size_t i = 0; i < count; ++i) mask[i] = input;
    ready = input;
    *tag = 13;
  } else if (mode != 1) {
    if (count != 0) mask[count - 1] = input;
    *tag = 29;
  }
}
bool fields_status(bool input, bool code, std::int32_t mode, bool* mask,
                   std::size_t count, bool& ready, std::uint8_t* tag) noexcept {
  fields(input, mode, mask, count, ready, tag);
  return code;
}
bool ordered(bool code, std::span<bool, 3> values, const bool* original,
             std::size_t count) noexcept {
  inout_status::tick();
  if (count != 0) {
    values[0] = !original[0];
    values[2] = original[0];
  }
  return code;
}
}
