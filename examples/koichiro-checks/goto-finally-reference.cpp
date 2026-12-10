// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>
#include <limits>
#include <string>
#include <type_traits>
#include <utility>
#include <vector>

template<class T, class Index>
static bool insert(std::vector<T>& target, Index index, T value) {
  if constexpr (std::is_signed_v<Index>) {
    if (index < 0) return false;
  }
  const auto position = static_cast<std::uint64_t>(index);
  if (position > target.size() || target.size() == target.max_size()) return false;
  using Difference = typename std::vector<T>::difference_type;
  target.insert(target.begin() + static_cast<Difference>(position), std::move(value));
  return true;
}

int main() {
  std::vector<std::int64_t> values{19, 1};
  std::vector<std::string> labels{"first"};
  std::int64_t counter = 19;
  const bool negative = insert(values, -1, ++counter);
  const bool oversize = insert(values, std::numeric_limits<std::uint64_t>::max(),
                               ++counter);
  const bool inserted = insert(values, 1, ++counter);
  (void)insert(labels, std::uint8_t{3}, std::string("a rejected label that needs a heap allocation"));
  const bool appended = insert(labels, std::uint8_t{1}, std::string("a retained label that needs a heap allocation"));
  const auto result = !negative && !oversize && inserted && appended && counter == 22
    && values.size() == 3 && labels.size() == 2 && labels.at(0) == "first"
    && labels.at(1) == "a retained label that needs a heap allocation"
    ? values.at(0) + values.at(1) + values.at(2) : 0;
  std::cout << result << '\n';
}
