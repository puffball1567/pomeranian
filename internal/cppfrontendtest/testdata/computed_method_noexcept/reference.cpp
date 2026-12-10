// @koichiro file
// @spatial file
// @initcheck file

#define POME_METHOD_NOTHROW 1
#include "api.hpp"
#include <cstdio>
#include <utility>

int main() {
  computed_members::Counter counter(5);
  counter.add(3);
  const auto reading = std::as_const(counter).read();
  const auto mutableReading = counter.read();
  const auto ending = std::move(counter).finish();
  const auto marker = computed_members::Counter::marker();
  if (reading != 8 || mutableReading != 10 || ending != 16 || marker != 8) {
    return 1;
  }
  std::printf("%llu\n", static_cast<unsigned long long>(
      reading + mutableReading + ending + marker));
}
