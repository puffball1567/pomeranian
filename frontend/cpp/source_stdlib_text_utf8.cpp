// @koichiro
#include "source_stdlib.hpp"
namespace source_frontend {
std::string standard_text_utf8_source() {
  return R"source(
export function isValidUtf8(value:string):boolean { return value.isValidUtf8(); }
export function countUtf8CodePoints(value:string):{ok:boolean,value:int64} { return value.countUtf8CodePoints(); }
export function decodeUtf8(value:string):{ok:boolean,value:Array<uint32>} { return value.decodeUtf8(); }
export function encodeUtf8(value:Array<uint32>):{ok:boolean,value:string} { return value.encodeUtf8(); }
export function utf8CodePointAt(value:string,index:int64):{ok:boolean,value:uint32} { return value.utf8CodePointAt(index); }
export function sliceUtf8CodePoints(value:string,start:int64,end:int64):{ok:boolean,value:string} { return value.sliceUtf8CodePoints(start,end); }
export function indexOfUtf8(value:string,needle:string):{ok:boolean,value:int64} { return value.indexOfUtf8(needle); }
export function lastIndexOfUtf8(value:string,needle:string):{ok:boolean,value:int64} { return value.lastIndexOfUtf8(needle); }
export function splitUtf8(value:string,separator:string):{ok:boolean,value:Array<string>} { return value.splitUtf8(separator); }
export function splitNUtf8(value:string,separator:string,limit:int64):{ok:boolean,value:Array<string>} { return value.splitNUtf8(separator,limit); }
export function replaceUtf8(value:string,needle:string,replacement:string):{ok:boolean,value:string} { return value.replaceUtf8(needle,replacement); }
export function replaceAllUtf8(value:string,needle:string,replacement:string):{ok:boolean,value:string} { return value.replaceAllUtf8(needle,replacement); }
)source";
}
}
// @spatial
// @initcheck
