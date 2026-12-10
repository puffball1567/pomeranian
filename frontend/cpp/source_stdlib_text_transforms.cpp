// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_transforms_source() {
  return R"source(
export function join(parts:Array<string>,separator:string=""):string {
  let result="";
  for(const [index,part] of parts.entries()) {
    if(index>0) { result+=separator; }
    result+=part;
  }
  return result;
}
function asciiCase(value:string,upper:boolean):string {
  const alphabet=upper?"ABCDEFGHIJKLMNOPQRSTUVWXYZ":"abcdefghijklmnopqrstuvwxyz";
  const base=upper?int64(97):int64(65);
  let result="";
  for(let i=0;i<len(value);i+=1) {
    const code=int64(value[i]);
    if(code>=base&&code<base+26) {
      const part=slice(alphabet,code-base,code-base+1);result+=part;
    } else {
      const part=slice(value,i,i+1);result+=part;
    }
  }
  return result;
}
export function toLowerAscii(value:string):string { return asciiCase(value,false); }
export function toUpperAscii(value:string):string { return asciiCase(value,true); }
)source";
}
}

// @spatial
// @initcheck
