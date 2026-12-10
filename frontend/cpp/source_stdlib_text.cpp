// @koichiro
#include "source_stdlib.hpp"

namespace source_frontend {
std::string standard_text_source() {
  return std::string(R"source(
function asciiSpace(value:uint8):boolean {
  return value==uint8(32)||value==uint8(9)||value==uint8(10)||
         value==uint8(11)||value==uint8(12)||value==uint8(13);
}
export function isEmpty(value:string):boolean { return len(value)==0; }
export function isBlankAscii(value:string):boolean {
  for(let i=0;i<len(value);i+=1) { if(!asciiSpace(value[i])) { return false; } }
  return true;
}
export function trimAsciiStart(value:string):string {
  let start=0;
  while(start<len(value)&&asciiSpace(value[start])) { start+=1; }
  return slice(value,start,len(value));
}
export function trimAsciiEnd(value:string):string {
  let end=len(value);
  while(end>0&&asciiSpace(value[end-1])) { end-=1; }
  return slice(value,0,end);
}
export function trimAscii(value:string):string {
  let start=0;let end=len(value);
  while(start<end&&asciiSpace(value[start])) { start+=1; }
  while(end>start&&asciiSpace(value[end-1])) { end-=1; }
  return slice(value,start,end);
}
export function stripPrefix(value:string,prefix:string):string {
  if(startsWith(value,prefix)) { return slice(value,len(prefix),len(value)); }
  return value;
}
export function stripSuffix(value:string,suffix:string):string {
  if(endsWith(value,suffix)) { return slice(value,0,len(value)-len(suffix)); }
  return value;
}
export function cut(value:string,separator:string):{found:boolean,before:string,after:string} {
  const at=indexOf(value,separator);
  if(at<0) { return {found:false,before:value,after:""}; }
  return {found:true,before:slice(value,0,at),after:slice(value,at+len(separator),len(value))};
}
export function cutLast(value:string,separator:string):{found:boolean,before:string,after:string} {
  const at=lastIndexOf(value,separator);
  if(at<0) { return {found:false,before:value,after:""}; }
  return {found:true,before:slice(value,0,at),after:slice(value,at+len(separator),len(value))};
}
export function splitN(value:string,separator:string,limit:int64):Array<string> {
  let parts:Array<string> = [];
  if(limit==0) { return parts; }
  if(len(separator)==0) {
    for(let i=0;i<len(value);i+=1) {
      if(limit>0&&len(parts)==limit-1) {
        parts=append(parts,slice(value,i,len(value)));return parts;
      }
      parts=append(parts,slice(value,i,i+1));
    }
    return parts;
  }
  let cursor=0;
  while(cursor<=len(value)) {
    if(limit>0&&len(parts)==limit-1) {
      parts=append(parts,slice(value,cursor,len(value)));return parts;
    }
    const at=indexOf(value,separator,cursor);
    if(at<0) { parts=append(parts,slice(value,cursor,len(value)));return parts; }
    parts=append(parts,slice(value,cursor,at));cursor=at+len(separator);
  }
  return parts;
}
export function split(value:string,separator:string):Array<string> {
  return splitN(value,separator,-1);
}
)source") + standard_text_transforms_source() + standard_text_hex_source() + standard_text_base64_source() +
      standard_text_bytes_source() + standard_text_utf8_source() + standard_text_sizing_source();
}
}

// @spatial
// @initcheck
