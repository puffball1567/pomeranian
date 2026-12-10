// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_numeric_source() {
  return R"source(
export function clamp<T extends ordered = int64>(value:T,lower:T,upper:T):T {
  if(value!=value){return value;}
  if(lower!=lower){return lower;}
  if(upper!=upper){return upper;}
  const minimum=lower<=upper?lower:upper;
  const maximum=lower<=upper?upper:lower;
  return value<minimum?minimum:value>maximum?maximum:value;
}
export function inRange<T extends ordered = int64>(value:T,lower:T,upper:T):boolean {
  const minimum=lower<=upper?lower:upper;
  const maximum=lower<=upper?upper:lower;
  return value>=minimum&&value<=maximum;
}
)source";
}
}

// @spatial
// @initcheck
