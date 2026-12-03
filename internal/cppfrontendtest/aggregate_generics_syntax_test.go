package cppfrontendtest

import "testing"

// Markers identify the expected outer closer without depending on the scan's
// delimiter state. Invalid candidates use the end sentinel, never a trap.
const aggregateGenericSyntaxCPP = `
#include "generic_reference_syntax.cpp"
#include <iostream>
int main(){
 const std::vector<std::vector<std::string>> cases={
 {"<","int64",">","@"},
 {"<","{","value",":","int64","}",">","@"},
 {"<","{","}",">","@"},
 {"<","{","a",":","int64",";","b",":","boolean","}",">","@"},
 {"<","Array","<","{","value",":","Array","<","int64",">","}",">",">","@"},
 {"<","{","run",":","(","x",":","Array","<","int64",">",")","=>","{","value",":","int64","}","}",">","@"},
 {"<","[","Array","<","int64",">",",","{","value",":","boolean","}","]",">","@"},
 {"<","[","1","<","2","?","2",":","1","]","int64",">","@"},
 {"<","[","2",">","1","?","2",":","1","]","int64",">","@"},
 {"<","a","&&","b",">","(","c",")"},
 {"<","a","||","b",">","(","c",")"},
 {"<","a",")","{","x",":","T",">","(","c",")","}"},
 {"<","a",";",">","(","c",")"},
 {"<","{","value",":","T","}"},
 {"<","int64","}",">"},
 {"<","[","int64",">"},
 {"<","(","x",":","T",">"},
 {"{","x",":","T","}",">"}
 };
 for(const auto& words:cases){
  std::vector<source_frontend::Token> tokens;
  std::size_t expected=words.size();
  for(std::size_t i=0;i<words.size();++i){tokens.push_back({words[i],i});if(words[i]=="@")expected=i-1;}
  if(source_frontend::generic_reference_close(tokens,0)!=expected){std::cout<<"wrong outer closer\n";return 1;}
  if(source_frontend::generic_reference_close(tokens,tokens.size())!=tokens.size()){std::cout<<"wrong end sentinel\n";return 1;}
 }
 std::cout<<42<<'\n';
}
`

func testAggregateGenericSyntax(t *testing.T) {
	checkMapNativeModes(t, []byte(aggregateGenericSyntaxCPP), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I../../frontend/cpp")
	t.Log("eighteen token streams: nine balanced type candidates and nine relational/scope/incomplete candidates, plus end-sentinel checks")
}
