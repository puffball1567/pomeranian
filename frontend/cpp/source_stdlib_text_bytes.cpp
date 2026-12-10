#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_bytes_source() {
  return R"source(
export function toBytes(value:string):Array<uint8> { return stringToBytes(value); }
export function fromBytes(value:Array<uint8>):string { return stringFromBytes(value); }
)source";
}
}

// @koichiro
// @spatial
// @initcheck
