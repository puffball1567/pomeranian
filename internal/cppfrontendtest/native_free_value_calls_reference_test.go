package cppfrontendtest

import (
	"fmt"
	"strings"
)

func nativeFreeValueCPP() string {
	var s strings.Builder
	s.WriteString(`#include <iostream>
struct FreeValueResult{std::array<std::uint64_t,312> words;std::array<std::uint64_t,5> state;};
static FreeValueResult numeric_reference(std::uint64_t x,std::uint64_t y){using namespace free_values;reset();FreeValueResult out{};`)
	var words []string
	for _, p := range snapshotArgumentLeaves {
		n := strings.ToLower(p.tag)
		scalar := "scalar_" + n
		array := "array_" + n
		nativeType := strings.ReplaceAll(p.cppType, "snapshot_arguments::", "free_values::")
		seed := func(expr string) string {
			return strings.ReplaceAll(p.cppSeed(expr), "snapshot_arguments::", "free_values::")
		}
		fmt.Fprintf(&s, "const %s %s=%s;const std::array<%s,3> %s{%s,%s,%s};", nativeType, scalar, seed("x"), nativeType, array, seed("x"), seed("y"), seed("x+y"))
		for _, c := range freeValueCategories {
			v := "s_" + n + c.suffix
			arg := scalar
			if c.suffix != "Read" {
				copy := v + "_input"
				fmt.Fprintf(&s, "%s %s=%s;", nativeType, copy, scalar)
				if c.suffix == "Const" {
					arg = "static_cast<const " + nativeType + "&&>(std::move(" + copy + "))"
				} else {
					arg = "std::move(" + copy + ")"
				}
			}
			fmt.Fprintf(&s, "const auto %s=free_values::%s(%s);", v, c.symbol, arg)
			words = append(words, p.cppWord(v))
		}
		words = append(words, p.cppWord(scalar))
		for _, c := range freeValueCategories {
			v := "a_" + n + c.suffix
			arg := array
			if c.suffix != "Read" {
				copy := v + "_input"
				fmt.Fprintf(&s, "auto %s=%s;", copy, array)
				if c.suffix == "Const" {
					arg = "static_cast<const std::array<" + nativeType + ",3>&&>(std::move(" + copy + "))"
				} else {
					arg = "std::move(" + copy + ")"
				}
			}
			fmt.Fprintf(&s, "const auto %s=free_values::%s(%s);", v, c.symbol, arg)
			for i := 0; i < 3; i++ {
				words = append(words, p.cppWord(fmt.Sprintf("%s[%d]", v, i)))
			}
		}
		for i := 0; i < 3; i++ {
			words = append(words, p.cppWord(fmt.Sprintf("%s[%d]", array, i)))
		}
	}
	s.WriteString(`const Nested nested{{{x,y},{x+y,x^y}}};const Empty empty{};`)
	for _, c := range freeValueCategories {
		v := "n_" + c.suffix
		arg := "nested"
		e := "empty"
		if c.suffix != "Read" {
			fmt.Fprintf(&s, "auto %s_input=nested;auto %s_empty=empty;", v, v)
			arg = "std::move(" + v + "_input)"
			e = "std::move(" + v + "_empty)"
			if c.suffix == "Const" {
				arg = "static_cast<const Nested&&>(" + arg + ")"
				e = "static_cast<const Empty&&>(" + e + ")"
			}
		}
		fmt.Fprintf(&s, "const auto %s=free_values::%s(%s);free_values::%s(%s);", v, c.symbol, arg, c.symbol, e)
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				words = append(words, fmt.Sprintf("%s[%d][%d]", v, i, j))
			}
		}
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			words = append(words, fmt.Sprintf("nested[%d][%d]", i, j))
		}
	}
	fmt.Fprintf(&s, "out.words={%s};out.state={read_count(),lvalue_count(),move_count(),const_move_count(),mutation_count()};return out;}\n", strings.Join(words, ","))
	s.WriteString(`static std::array<std::string,15> text_reference(const std::string& x,const std::string& y){using namespace free_values;const auto a=text_read(x),b=text_lvalue(std::string(x)),c=text_move(std::string(x)),d=text_const(static_cast<const std::string&&>(std::string(x))),e=text_value(std::string(x)),f=text_const_value(static_cast<const std::string&&>(std::string(y)));const auto joined=x+y;const auto view=text_view(std::string_view(joined));const auto v=view.empty()?std::string{}:std::string(view.data(),view.size());const auto s=Bridge::text_move(std::string(y));store(std::string(joined));const auto g1=global_lvalue();const auto g2=std::string(static_cast<const std::string&>(global_move()));const auto g3=std::string(static_cast<const std::string&>(global_const()));const auto g4=global_read();clear();return {a,b,c,d,e,f,v,s,g1,g2,g3,g4,std::string{},x,y};}`)
	return s.String() + nativeStringValueCodecCPP
}
