// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_hex_source() {
  return R"source(
export function encodeHex(value:string):{ok:boolean,value:string} { return value.encodeHex(); }
export function decodeHex(value:string):{ok:boolean,value:string} { return value.decodeHex(); }
)source";
}
}

// @spatial
// @initcheck
