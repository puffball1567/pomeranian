#include "api.hpp"
#include <array>
#include <cstdint>
#include <cstdio>
#include <future>
#include <iostream>
#include <numeric>
#include <string_view>

namespace {
std::int64_t sum() {
  const std::array<std::int64_t, 4> values{3, 7, 11, 21};
  return std::accumulate(values.begin(), values.end(), std::int64_t{0});
}

struct Point {
  std::int64_t x, y;
  std::int64_t total() const { return x + y; }
};

std::int64_t twice(std::int64_t value) { return 2 * value; }

bool snapshots_match() {
  string_arrays::reset();
  {
    const string_arrays::Rows input{"hello", "world"};
    string_arrays::Holder owner{string_arrays::Rows{input}};
    const auto saved = owner.copy();
    owner.replace_move(string_arrays::Rows{"changed", ""});
    if (saved != input || owner.read().at(0) != "changed") return false;
  }
  return string_arrays::live_count() == 0 && string_arrays::released_count() == 1;
}
}

// @counted_by(argv: argc)
int main(int argc, char** argv) {
  if (argc != 2) return 1;
  std::string_view scenario;
  for (int i = 1; i >= 1 && i < argc; ++i) scenario = argv[i];
  std::int64_t result = 0;
  if (scenario == "quickstart") result = sum();
  else if (scenario == "modules") result = twice(Point{10, 11}.total());
  else if (scenario == "native-strings") {
    if (!snapshots_match()) return 1;
    result = sum();
  } else if (scenario == "stdin-character") {
    result = std::getchar();
    std::cerr << "character read\n";
  } else if (scenario == "exit-seven") return 7;
  else if (scenario == "project-override") result = 73;
  else if (scenario == "emitted-library") {
    result = std::int64_t{41} + 1;
    if (result != twice(21)) return 1;
  } else if (scenario == "annotated-task") {
    auto job = std::async(std::launch::async, [](std::int64_t value) { return value + 1; }, 41);
    result = job.get();
  } else return 1;
  std::cout << result << '\n';
  return std::cout ? 0 : 1;
}

// @kenbi
// @spatial
// @initcheck
