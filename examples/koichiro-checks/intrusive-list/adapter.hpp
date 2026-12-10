#pragma once
#include <cstddef>
#include <cstdint>
#include <cstdlib>

// @initcheck file
// @koichiro
// @borrows(input)
inline std::uint64_t sum_list(const std::uint64_t* input, std::size_t count) noexcept {
  struct PomeListNode {
    PomeListNode* next;
    std::uint64_t value;
  };
  PomeListNode *head = nullptr, *node = nullptr, *following = nullptr;
  // @mem pome_list { free: free, owner: node }
  for (std::size_t i = 0; i < count; ++i) {
    node = (PomeListNode*)malloc(sizeof(PomeListNode));
    if (!node) break;
    node->next = head;
    node->value = input[i];
    head = node;
  }
  std::uint64_t total = 0;
  for (node = head; node != nullptr; node = following) {
    following = node->next;
    total += node->value;
    free(node);
  }
  return total;
}
