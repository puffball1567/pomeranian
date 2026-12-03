package cppfrontendtest

import (
	"fmt"
	"strings"
)

func nativeSnapshotArgumentCPP() string {
	var s strings.Builder
	s.WriteString(`
// @contract as_const { borrows: $1 }
#include <iostream>
struct SnapshotArgumentResult{std::array<std::uint64_t,170> words;std::array<std::uint64_t,5> state;};
static SnapshotArgumentResult snapshot_argument_reference(std::uint64_t x,std::uint64_t y){using namespace snapshot_arguments;reset();SnapshotArgumentResult out{};
 {Words input{x,y,x+y};auto first_input=input;Carrier owner(std::move(first_input));Carrier other(std::move(std::as_const(input)));const auto first=std::as_const(owner).read(),second=std::as_const(other).read();
`)
	var words []string
	for _, p := range snapshotArgumentLeaves {
		n := strings.ToLower(p.tag)
		scalar := "scalar_" + n
		array := "array_" + n
		fmt.Fprintf(&s, " const %s %s=%s;const std::array<%s,3> %s{%s,%s,%s};\n", p.cppType, scalar, p.cppSeed("x"), p.cppType, array, p.cppSeed("x"), p.cppSeed("y"), p.cppSeed("x+y"))
		fmt.Fprintf(&s, " auto s_copy_%s=%s;const auto sm_%s=owner.scalar(std::move(s_copy_%s));const auto sc_%s=owner.scalar(std::move(%s));auto a_copy_%s=%s;const auto am_%s=owner.array(std::move(a_copy_%s));const auto ac_%s=owner.array(std::move(%s));\n", n, scalar, n, n, n, scalar, n, array, n, n, n, array)
		words = append(words, "sm_"+n, "sc_"+n, p.cppWord(scalar))
		for _, base := range []string{"am_" + n, "ac_" + n, array} {
			for i := 0; i < 3; i++ {
				words = append(words, p.cppWord(fmt.Sprintf("%s[%d]", base, i)))
			}
		}
	}
	s.WriteString(`const Nested nested{{{x,y},{x+y,x^y}}};auto n_copy=nested;const auto nm=owner.nested(std::move(n_copy)),nc=owner.nested(std::move(nested));const Empty empty{};auto e_copy=empty;owner.empty(std::move(e_copy));owner.empty(std::move(empty));
 auto factory_input=input;const auto fm=Carrier::create(std::move(factory_input)),fc=Carrier::create(std::move(std::as_const(input)));const auto factoryMove=fm.read(),factoryConst=fc.read();
 Words free_input{y,x,x+y};auto free_copy=free_input;const auto freeMove=snapshot_arguments::replace(owner,std::move(free_copy)),freeConst=snapshot_arguments::replace(owner,std::move(std::as_const(free_input)));const auto after=std::as_const(owner).read();
`)
	for _, base := range []string{"nm", "nc", "nested"} {
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				words = append(words, fmt.Sprintf("%s[%d][%d]", base, i, j))
			}
		}
	}
	words = append(words, "first", "second", "input[0]", "input[1]", "input[2]", "factoryMove", "factoryConst", "freeMove[0]", "freeMove[1]", "freeMove[2]", "freeConst[0]", "freeConst[1]", "freeConst[2]", "after")
	fmt.Fprintf(&s, "out.words={%s};}\n", strings.Join(words, ","))
	s.WriteString(`out.state={live_count(),created_count(),released_count(),move_count(),const_move_count()};return out;}`)
	return s.String()
}
