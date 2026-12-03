package cppfrontendtest

const nativeStringValueCodecCPP = `
#include <iostream>
#include <string>
static std::string input_text(const std::string& token){
 std::string out;bool prefix=true,high=true;unsigned first=0;
 for(unsigned char c:token){if(prefix){prefix=false;continue;}unsigned v=0;if(c>='0'&&c<='9')v=c-'0';else if(c>='a'&&c<='f')v=c-'a'+10;else return {};if(high)first=v;else out.push_back(static_cast<char>(first*16+v));high=!high;}
 return out;
}
static void output_text(const std::string& text){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:text){const unsigned hi=static_cast<unsigned>(c)>>4;const unsigned lo=static_cast<unsigned>(c)&15;if(hi<16&&lo<16)std::cout<<hex[hi]<<hex[lo];}std::cout<<' ';}
`
