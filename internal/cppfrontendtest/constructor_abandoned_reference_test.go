package cppfrontendtest

const constructorAbandonedCPPReference = `
#include <array>
#include <cstdint>
#include <iostream>
#include <memory>
#include <string>
#include <utility>
namespace abandoned_reference {
using Word=std::uint64_t;
struct Error{std::int64_t code;};
static Word trace=0,calls=0;
static void mark(Word v){trace=trace*10+v;++calls;}
template<class F> struct Cleanup{F action;explicit Cleanup(F f):action(std::move(f)){}Cleanup(const Cleanup&)=delete;Cleanup(Cleanup&&)=delete;~Cleanup() noexcept{action();}};
template<class F> static Cleanup<F> on_exit(F f){return Cleanup<F>(std::move(f));}
struct Value{
 Word base=7,x=0,y=0,during=0;std::string text;
 explicit Value(Word n){
  const auto root=on_exit([]{mark(9);});
  try{
   mark(1);
   if(n%3!=0){x=n+1;text=std::string("normal-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff",71)+std::to_string(n);}
   else{
    const auto scoped=std::make_unique<Word>(n+2);const auto guard=on_exit([]{mark(3);});
    x=*scoped;text=std::string("partial-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff",72)+std::to_string(x);
    base+=4;mark(2);throw Error{static_cast<std::int64_t>(n%97)};
   }
   y=x+base;text+="!";during=trace;mark(4);
  }catch(const Error& error){
   const auto guard=on_exit([]{mark(8);});mark(5);const auto code=error.code+1;
   x=n+static_cast<Word>(code);y=base+x;
   text=std::string("caught-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff",71)+std::to_string(code);during=trace;
  }
  mark(6);
 }
 Word total(Word extra=2)const{return base+x+y+static_cast<Word>(text.size())+extra;}
};
struct Result{std::array<Word,10> words;std::array<std::string,3> texts;};
static Result observe(Word n){trace=0;calls=0;Value value(n);const Value saved=value;const auto original=value.text;const auto bound=[saved](Word extra){return saved.total(extra);};++value.x;value.text+="!";return {{value.base,value.x,value.y,static_cast<Word>(value.text.size()),static_cast<Word>(saved.text.size()),value.during,trace,calls,saved.total(2),bound(2)}, {value.text,saved.text,original}};}
}
`
