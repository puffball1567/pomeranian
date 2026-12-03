package cppfrontendtest

import (
	"fmt"
	"strings"
)

func nativeSnapshotArgumentSource() string {
	names := []string{"CreateMove", "CreateConst", "FactoryMove", "FactoryConst", "FreeMove", "FreeConst", "NestedMove", "NestedConst", "EmptyMove", "EmptyConst", "Read", "Reset", "Live", "Created", "Released", "Moves", "ConstMoves", "FromF32", "FromF64", "BitsF32", "BitsF64"}
	for _, p := range snapshotArgumentLeaves {
		for _, kind := range []string{"Scalar", "Array"} {
			for _, mode := range []string{"Move", "Const"} {
				names = append(names, kind+p.tag+mode)
			}
		}
	}
	var s strings.Builder
	fmt.Fprintf(&s, `import cpp {%s} from "snapshots";
type Mode=CppEnum<"api.hpp","snapshot_arguments::Mode",uint8>;
function Work(x:uint64,y:uint64):[170]uint64{
 let input:[3]uint64=[x,y,x+y];let owner=CreateMove(input);const other=CreateConst(input);const first=Read(owner),second=Read(other);
`, strings.Join(names, ","))
	var chunks []string
	for _, p := range snapshotArgumentLeaves {
		n := strings.ToLower(p.tag)
		scalar := "scalar_" + n
		array := "array_" + n
		fmt.Fprintf(&s, " const %s:%s=%s;const %s:[3]%s=[%s,%s,%s];\n", scalar, p.sourceType, p.sourceSeed("x"), array, p.sourceType, p.sourceSeed("x"), p.sourceSeed("y"), p.sourceSeed("x+y"))
		fmt.Fprintf(&s, " const sm_%s=Scalar%sMove(owner,%s),sc_%s=Scalar%sConst(owner,%s);const am_%s=Array%sMove(owner,%s),ac_%s=Array%sConst(owner,%s);\n", n, p.tag, scalar, n, p.tag, scalar, n, p.tag, array, n, p.tag, array)
		parts := []string{"sm_" + n, "sc_" + n, p.sourceWord(scalar)}
		for _, base := range []string{"am_" + n, "ac_" + n, array} {
			for i := 0; i < 3; i++ {
				parts = append(parts, p.sourceWord(fmt.Sprintf("%s[%d]", base, i)))
			}
		}
		chunk := "words_" + n
		fmt.Fprintf(&s, " const %s:[12]uint64=[%s];\n", chunk, strings.Join(parts, ","))
		chunks = append(chunks, "..."+chunk)
	}
	s.WriteString(`const nested:[2][2]uint64=[[x,y],[x+y,x^y]];const nm=NestedMove(owner,nested),nc=NestedConst(owner,nested);
 const empty:[0]uint8=[];EmptyMove(owner,empty);EmptyConst(owner,empty);
 const fm=FactoryMove(input),fc=FactoryConst(input);const factoryMove=Read(fm),factoryConst=Read(fc);
 const freeMove=FreeMove(owner,[y,x,x+y]),freeConst=FreeConst(owner,[y,x,x+y]);const after=Read(owner);
 const nestedWords:[12]uint64=[nm[0][0],nm[0][1],nm[1][0],nm[1][1],nc[0][0],nc[0][1],nc[1][0],nc[1][1],nested[0][0],nested[0][1],nested[1][0],nested[1][1]];
 const otherWords:[14]uint64=[first,second,input[0],input[1],input[2],factoryMove,factoryConst,freeMove[0],freeMove[1],freeMove[2],freeConst[0],freeConst[1],freeConst[2],after];
`)
	chunks = append(chunks, "...nestedWords", "...otherWords")
	fmt.Fprintf(&s, "return [%s];}\n", strings.Join(chunks, ","))
	s.WriteString(`function Evaluate(x:uint64,y:uint64):{words:[170]uint64,state:[5]uint64}{Reset();const words=Work(x,y);return {words:words,state:[Live(),Created(),Released(),Moves(),ConstMoves()]};}function result():int64{return 42;}`)
	return s.String()
}
