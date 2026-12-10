// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

union Payload {
  double rate;
  float small;
  bool ready;
};

static double start() {
  std::cout << "start\n";
  return 1.5;
}

static double delta() {
  std::cout << "delta\n";
  return 2.0;
}

static bool announce() {
  std::cout << "bool\n";
  return false;
}

static std::uint64_t result() {
  Payload payload;
  payload.rate = start();
  payload.rate += delta();
  payload.rate *= 2.0;
  payload.rate -= 1.0;
  payload.rate /= 2.0;
  ++payload.rate;
  payload.rate--;
  const auto rate = payload.rate;

  payload.small = 1.0f;
  payload.small += 0.5f;
  payload.small *= 4.0f;
  const auto small = payload.small;

  payload.ready = true;
  if (!payload.ready) payload.ready = announce();
  if (payload.ready) payload.ready = announce();
  if (payload.ready) payload.ready = announce();
  if (rate == 3.0 && small == 6.0f && !payload.ready) return 33;
  return 0;
}

int main() { std::cout << result() << '\n'; }
