#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <vector>

int main() {
  std::vector<std::unique_ptr<std::int64_t>> scores;
  std::vector<std::unique_ptr<std::string>> labels;
  std::int64_t counter = 19;
  scores.push_back(std::make_unique<std::int64_t>(++counter));
  {
    labels.push_back(std::make_unique<std::string>("a label whose storage exceeds the small-string buffer"));
    scores.push_back(std::make_unique<std::int64_t>(++counter));
  }
  scores.push_back(std::make_unique<std::int64_t>(1));
  auto last = std::move(scores.back());
  scores.pop_back();
  const auto result = last && counter == 21
    && *labels.at(0) == "a label whose storage exceeds the small-string buffer"
    ? *scores.at(0) + *scores.at(1) + *last : 0;
  std::cout << result << '\n';
}
// @koichiro
// @spatial
// @initcheck
