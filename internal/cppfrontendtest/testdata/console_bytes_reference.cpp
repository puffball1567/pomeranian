#include <cstdio>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <string>
#include <vector>

struct Packet {
  bool ok;
  bool eof;
  std::vector<char> bytes;
};

static Packet read_packet(std::int64_t limit) {
  if (limit < 0) return {};
  if (limit == 0) return {true, false, {}};
  std::vector<char> data(static_cast<std::size_t>(limit));
  std::cin.read(data.data(), static_cast<std::streamsize>(data.size()));
  data.resize(static_cast<std::size_t>(std::cin.gcount()));
  if (std::cin.bad() || std::ferror(stdin) != 0) return {false, false, data};
  return {!data.empty(), data.empty(), data};
}

static void show_packet(const Packet& packet) {
  std::cout << packet.ok << packet.eof << ' ' << packet.bytes.size() << '\n';
  if (!packet.bytes.empty()) std::cout.write(packet.bytes.data(), static_cast<std::streamsize>(packet.bytes.size()));
  std::cout << "1 " << packet.bytes.size() << '\n';
}

int main() {
  show_packet(read_packet(0));
  show_packet(read_packet(-1));
  const int first = std::cin.get();
  if (first == std::char_traits<char>::eof()) {
    std::cout << (std::ferror(stdin) != 0 ? "00" : "01") << " 0\n";
  } else {
    std::cout << "10 " << first << '\n';
  }
  const auto left = read_packet(2);
  const auto right = read_packet(3);
  show_packet(left);
  show_packet(right);
  std::string line;
  const bool got_line = static_cast<bool>(std::getline(std::cin, line));
  std::cout << got_line << (!got_line && std::ferror(stdin) == 0) << ' ';
  for (unsigned char byte : line) {
    std::cout << std::hex << std::setw(2) << std::setfill('0') << static_cast<unsigned>(byte) << std::dec;
  }
  std::cout << '\n';
  show_packet(read_packet(9000));
  show_packet(read_packet(1000000));
  show_packet(read_packet(2));
  show_packet(read_packet(0));
  const char diagnostic[] = {'\0', static_cast<char>(255), '\n', '\r'};
  std::cerr.write(diagnostic, sizeof(diagnostic));
  std::cout << (std::cerr ? "1 4\n" : "0 0\n");
}

// @koichiro
// @spatial
// @initcheck
