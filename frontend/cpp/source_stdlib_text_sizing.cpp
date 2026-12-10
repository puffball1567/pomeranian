// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_sizing_source() {
  return R"source(
export function repeatBytes(value:string,count:int64,maxBytes:int64):{ok:boolean,value:string} {
  return value.repeatBytes(count,maxBytes);
}
export function padStartBytes(value:string,width:int64,pattern:string,maxBytes:int64):{ok:boolean,value:string} {
  return value.padStartBytes(width,pattern,maxBytes);
}
export function padEndBytes(value:string,width:int64,pattern:string,maxBytes:int64):{ok:boolean,value:string} {
  return value.padEndBytes(width,pattern,maxBytes);
}
)source";
}
}

// @spatial
// @initcheck
