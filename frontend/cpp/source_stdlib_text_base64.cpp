// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_base64_source() {
  return R"source(
export function encodeBase64(value:string):{ok:boolean,value:string} { return value.encodeBase64(); }
export function decodeBase64(value:string):{ok:boolean,value:string} { return value.decodeBase64(); }
export function encodeBase64Url(value:string):{ok:boolean,value:string} { return value.encodeBase64Url(); }
export function decodeBase64Url(value:string):{ok:boolean,value:string} { return value.decodeBase64Url(); }
)source";
}
}

// @spatial
// @initcheck
