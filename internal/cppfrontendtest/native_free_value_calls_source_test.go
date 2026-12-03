package cppfrontendtest

import (
	"fmt"
	"strings"
)

var freeValueCategories = []struct{ suffix, symbol string }{{"Read", "read"}, {"Lvalue", "lvalue"}, {"Move", "move"}, {"Const", "const_move"}, {"Mutate", "mutate"}}

func nativeFreeValueSource() string {
	names := []string{"Reset", "Reads", "Lvalues", "Moves", "ConstMoves", "Mutations", "FromF32", "FromF64", "BitsF32", "BitsF64", "TextRead", "TextLvalue", "TextMove", "TextConst", "TextValue", "TextConstValue", "TextView", "StaticTextMove", "Store", "GlobalLvalue", "GlobalMove", "GlobalConst", "GlobalRead", "Clear", "EmptyView"}
	for _, p := range snapshotArgumentLeaves {
		for _, shape := range []string{"Scalar", "Array"} {
			for _, c := range freeValueCategories {
				names = append(names, shape+p.tag+c.suffix)
			}
		}
	}
	for _, shape := range []string{"Nested", "Empty"} {
		for _, c := range freeValueCategories {
			names = append(names, shape+c.suffix)
		}
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "free_values";type Mode=CppEnum<"api.hpp","free_values::Mode",uint8>;
function Numeric(x:uint64,y:uint64):{words:[312]uint64,state:[5]uint64}{Reset();`, strings.Join(names, ","))
	var chunks []string
	for _, p := range snapshotArgumentLeaves {
		n := strings.ToLower(p.tag)
		scalar := "scalar_" + n
		array := "array_" + n
		fmt.Fprintf(&s, "const %s:%s=%s;const %s:[3]%s=[%s,%s,%s];", scalar, p.sourceType, p.sourceSeed("x"), array, p.sourceType, p.sourceSeed("x"), p.sourceSeed("y"), p.sourceSeed("x+y"))
		var words []string
		for _, c := range freeValueCategories {
			v := "s_" + n + c.suffix
			fmt.Fprintf(&s, "const %s=Scalar%s%s(%s);", v, p.tag, c.suffix, scalar)
			words = append(words, p.sourceWord(v))
		}
		words = append(words, p.sourceWord(scalar))
		for _, c := range freeValueCategories {
			v := "a_" + n + c.suffix
			fmt.Fprintf(&s, "const %s=Array%s%s(%s);", v, p.tag, c.suffix, array)
			for i := 0; i < 3; i++ {
				words = append(words, p.sourceWord(fmt.Sprintf("%s[%d]", v, i)))
			}
		}
		for i := 0; i < 3; i++ {
			words = append(words, p.sourceWord(fmt.Sprintf("%s[%d]", array, i)))
		}
		chunk := "words_" + n
		fmt.Fprintf(&s, "const %s:[24]uint64=[%s];", chunk, strings.Join(words, ","))
		chunks = append(chunks, "..."+chunk)
	}
	s.WriteString(`const nested:[2][2]uint64=[[x,y],[x+y,x^y]];const empty:[0]uint8=[];`)
	var nw []string
	for _, c := range freeValueCategories {
		v := "n_" + c.suffix
		fmt.Fprintf(&s, "const %s=Nested%s(nested);Empty%s(empty);", v, c.suffix, c.suffix)
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				nw = append(nw, fmt.Sprintf("%s[%d][%d]", v, i, j))
			}
		}
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			nw = append(nw, fmt.Sprintf("nested[%d][%d]", i, j))
		}
	}
	fmt.Fprintf(&s, "const nestedWords:[24]uint64=[%s];return {words:[%s,...nestedWords],state:[Reads(),Lvalues(),Moves(),ConstMoves(),Mutations()]};}", strings.Join(nw, ","), strings.Join(chunks, ","))
	s.WriteString(`function Texts(x:string,y:string):[15]string{const a=TextRead(x),b=TextLvalue(x),c=TextMove(x),d=TextConst(x),e=TextValue(x),f=TextConstValue(y),v=TextView(x+y),s=StaticTextMove(y);Store(x+y);const g1=GlobalLvalue(),g2=GlobalMove(),g3=GlobalConst(),g4=GlobalRead();Clear();const empty=EmptyView();return [a,b,c,d,e,f,v,s,g1,g2,g3,g4,empty,x,y];}function result():int64{return 42;}`)
	return s.String()
}
