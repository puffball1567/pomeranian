#include <cstdint>
#include <iostream>
#include <memory>
#include <utility>
#include <vector>

int main() {
  std::vector<std::unique_ptr<std::int64_t>> items;
  items.reserve(8);
  items.push_back(std::make_unique<std::int64_t>(20));
  items.insert(items.begin(), std::make_unique<std::int64_t>(22));
  const auto saved = *items.front();
  items.front() = std::make_unique<std::int64_t>(saved);

  auto last = std::move(items.back());
  items.pop_back();
  auto first = std::move(items.front());
  items.erase(items.begin());
  std::cout << (*last + *first) << '\n';
}

// @koichiro
// @spatial
// @initcheck
