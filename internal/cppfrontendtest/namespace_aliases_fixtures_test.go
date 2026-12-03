package cppfrontendtest

import "strings"

func namespaceAliasFiles() map[string]string {
	declarations, _, found := strings.Cut(nestedNamespacesSource, "function Evaluate(x:uint64,y:uint64):[11]uint64 {")
	if !found {
		panic("missing nested namespace fixture boundary")
	}
	return map[string]string{
		"values.kirsrc": `export type Count=uint64;export const Bias:uint64=31;export function inc(x:Count):Count{return x+Bias;}`,
		"api.kirsrc":    `export * as Numbers from "./values.kirsrc";`,
		"main.kirsrc": `import * as Package from "./api.kirsrc";
import * as Text from "std/text";
namespace Point=Later;
namespace Later=Tree.Left.Deep;
namespace NSRoot=Tree;
namespace Branch=NSRoot.Left;
namespace Mirror=Point;
namespace External=Package.Numbers;
namespace ExternalAgain=External;
namespace Trim=Text;
namespace Empty=Tree.Empty;
type FromExternal=External.Count;
const ImportedBias:FromExternal=External.Bias;
` + declarations + `
namespace Tree.Empty{}
function Evaluate(x:uint64,y:uint64):[14]uint64 {
 return [NSRoot.Step(x),Branch.Step(x),Point.Mix(x,y),NSRoot.Right.Evaluate(x,y),Branch.Evaluate(x,y),Mirror.Default(x),Point.Capture(x),Point.Shadow(x),Mirror.Identity<uint64>(y),Mirror.Work(x,y),Point.Sum(x&uint64(15)),ExternalAgain.inc(External.Count(x)),ImportedBias,uint64(len(Trim.trimAscii(" a ")))];
}
function result():int64{return 42;}
`,
	}
}

func handwrittenNamespaceAliases(x, y uint64) [14]uint64 {
	base := handwrittenNestedNamespaces(x, y)
	var values [14]uint64
	copy(values[:11], base[:])
	values[11], values[12], values[13] = x+31, 31, 1
	return values
}
