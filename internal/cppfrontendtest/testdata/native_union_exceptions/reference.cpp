// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <iostream>

union Payload {
  std::uint64_t ticks;
  bool ready;
};

static void raiseIf(bool enabled) {
  if (enabled) throw std::int64_t{6};
}

static std::uint64_t probe(std::uint64_t mode) {
  Payload payload{.ready = true};
  try {
    const auto adjust = payload.ready ? 10u : 0u;
    payload.ticks = mode + adjust;
    if (mode == 0) throw std::int64_t{7};
    raiseIf(mode == 1);
    payload.ticks += 20;
  } catch (std::int64_t code) {
    const Payload atThrow = payload;
    payload.ticks = atThrow.ticks + static_cast<std::uint64_t>(code);
  }
  const Payload completed = payload;
  return completed.ticks;
}

static std::uint64_t nested(bool fail) {
  Payload payload{.ready = false};
  try {
    try {
      payload.ticks = 30;
      raiseIf(fail);
      payload.ticks = 31;
    } catch (std::int64_t code) {
      payload.ready = true;
      throw code + 2;
    }
    return payload.ticks;
  } catch (std::int64_t code) {
    const Payload atRethrow = payload;
    return atRethrow.ready ? static_cast<std::uint64_t>(code) + 100 : 0;
  }
}

static std::uint64_t noThrow(std::uint64_t key) {
  Payload payload{.ready = true};
  switch (key) {
    case 0:
      try { payload.ticks = 40; break; }
      catch (std::int64_t) { payload.ready = false; break; }
    default:
      payload.ticks = 50;
  }
  return payload.ticks;
}

static std::uint64_t loopRaise() {
  Payload payload{.ready = true};
  try {
    for (std::uint64_t index = 0; index < 2; ++index) {
      payload.ticks = index + 50;
      switch (index) { case 1: throw std::int64_t{11}; }
    }
    payload.ticks = 99;
  } catch (std::int64_t code) {
    payload.ticks += static_cast<std::uint64_t>(code);
  }
  return payload.ticks;
}

int main() {
  std::cout << probe(0) + probe(1) + probe(2) + nested(false) + nested(true) +
      noThrow(0) + noThrow(1) + loopRaise() << '\n';
}
