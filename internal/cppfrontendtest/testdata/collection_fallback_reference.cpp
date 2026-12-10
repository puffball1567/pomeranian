// @koichiro
// @spatial
// @initcheck
#include <array>
#include <cstdint>
#include <iostream>
#include <limits>
#include <string>
#include <string_view>
#include <unordered_map>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }

template<class Value, class Range>
static Value select_item(const Range& values, std::int64_t index, Value fallback, bool relative) {
  const auto size = static_cast<std::int64_t>(values.size());
  if (relative && index < 0) index += size;
  if (index < 0 || index >= size) return fallback;
  return static_cast<Value>(values.at(static_cast<std::size_t>(index)));
}

static void evaluate(std::int64_t index) {
  const std::array<std::uint8_t, 3> fixed = {0, 20, 22};
  const std::vector<std::string> values = {"owned value 01234567890123456789", ""};
  const std::unordered_map<std::string, std::vector<std::string>> table = {{"present", values}};
  const std::string_view bytes("A\0\xff", 3);
  const auto found = table.find(index % 2 == 0 ? "present" : "missing");
  const auto chosen = found == table.end() ? std::vector<std::string>{"fallback"} : found->second;
  trace(select_item(fixed, index, std::uint8_t{99}, true));
  trace(select_item(fixed, index, std::uint8_t{87}, false));
  trace(select_item(values, index, std::string("default"), true).size());
  trace(select_item(bytes, index, std::uint8_t{240}, true));
  trace(select_item(bytes, index, std::uint8_t{241}, false));
  trace(chosen.size());
  trace(chosen.front().size());
}

static std::vector<std::int64_t> source() { trace(1); return {42}; }
static std::int64_t position(std::int64_t index) { trace(2); return index; }
static std::int64_t default_value() { trace(3); return 17; }
static std::unordered_map<std::string, std::int64_t> table() { trace(4); return {{"value", 0}}; }
static std::string key(std::string name) { trace(5); return name; }

static std::int64_t observe_array(bool relative) {
  const auto values = source();
  const auto index = position(-1);
  const auto fallback = default_value();
  return select_item(values, index, fallback, relative);
}

static std::int64_t observe_map(const std::string& name) {
  const auto values = table();
  const auto search = key(name);
  const auto fallback = default_value();
  const auto found = values.find(search);
  return found == values.end() ? fallback : found->second;
}

int main() {
  for (std::int64_t i = -512; i < 512; ++i) evaluate(i);
  evaluate(std::numeric_limits<std::int64_t>::min());
  evaluate(std::numeric_limits<std::int64_t>::max());
  trace(select_item(std::array<std::uint8_t, 0>{}, 0, std::uint8_t{255}, true));
  const std::string_view byte("Z");
  const auto large = std::numeric_limits<std::uint64_t>::max();
  trace(large < byte.size() ? static_cast<std::uint8_t>(byte.at(large)) : 129);
  trace(static_cast<std::uint64_t>(observe_array(true)));
  observe_array(false);
  trace(static_cast<std::uint64_t>(observe_map("value")));
  trace(static_cast<std::uint64_t>(observe_map("missing")));
  std::cout << "42\n";
}
