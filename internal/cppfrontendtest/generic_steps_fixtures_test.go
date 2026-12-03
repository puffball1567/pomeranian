package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericStepBody = `{
 let x=a;++x;const p=x;x++;const q=x;--x;const r=x;x--;const s=x;
 let y=a;y--;const d=y;--y;const e=y;y++;const f=y;++y;const g=y;
 let xs=[a,a];++xs[0];xs[0]++;--xs[1];xs[1]--;
 let grid=[[a,a],[a,a]];++grid[0][1];grid[1][0]--;
 let state={cell:{values:[a,a],n:a},tail:a};++state.cell.n;state["tail"]--;state.cell.values[0]++;--state["cell"].values[1];
 let before=state;++state.cell.values[0];state.cell.n--;
 let rows=[{value:a},{value:a}];++rows[0].value;rows[1].value--;
 return [p,q,r,s,d,e,f,g,xs[0],xs[1],grid[0][1],grid[1][0],state.cell.n,state.tail,state.cell.values[0],state.cell.values[1],before.cell.n,before.cell.values[0],before.cell.values[1],rows[0].value,rows[1].value,a];}`

const genericStepLoopBody = `{
 let forward=a;let count=0;for(;count<3;forward++){count++;if(count==1){continue;}}
 let backward=a;count=0;for(;count<3;--backward){count++;if(count==2){continue;}}
 let xs=[a,a];for(let i=0;i<3;++xs[0]){++i;if(i==1){continue;}}
 for(let i=0;i<3;xs[1]--){++i;if(i==2){continue;}}
 let state={value:a};for(let i=0;i<3;state.value++){++i;if(i==1){continue;}}
 const saved=state.value;for(let i=0;i<3;--state.value){++i;if(i==2){break;}}
 return [forward,backward,xs[0],xs[1],saved,state.value];}`

const specificStepBody = `{let x=a;++x;const before=x;x--;let xs=[a];--xs[0];xs[0]++;return [before,x,xs[0],a];}`

func genericStepFiles() map[string]string {
	var core, root strings.Builder
	fmt.Fprintf(&core, "export function Step<T extends number=int64>(a:T):[22]T%s\nexport function Loop<T extends number>(a:T):[6]T%s\n", genericStepBody, genericStepLoopBody)
	for _, c := range []struct{ name, constraint string }{{"Integer", "integer"}, {"Signed", "signedInteger"}, {"Unsigned", "unsignedInteger"}, {"Floating", "floating"}} {
		fmt.Fprintf(&core, "export function %s<T extends %s>(a:T):[4]T%s\n", c.name, c.constraint, specificStepBody)
	}
	root.WriteString(`import * as API from "./api.kirsrc";`)
	for i, f := range numericConstraintFamilies() {
		count, helper, extra := 35, "Floating", ""
		if i < 8 {
			count, helper = 39, "Signed"
			if i >= 4 {
				helper = "Unsigned"
			}
			extra = "const integer=API.Integer(a);"
		}
		fmt.Fprintf(&root, "function Run%s(x:uint64):[%d]%s{const a=%s;const common=API.Step(a);const loop=API.Loop(a);const specific=API.%s(a);%sconst callback:(a:%s)=>[22]%s=API.Step;const copied=callback(a);return [...common,...loop,...specific,", f.name, count, f.name, orderedNumericDecode(f, "x"), helper, extra, f.name, f.name)
		if i < 8 {
			root.WriteString("...integer,")
		}
		root.WriteString("copied[0],copied[3],a];}")
	}
	root.WriteString(`function Legacy():int64{const step=API.Step;return step(41)[0];}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": core.String(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": root.String()}
}
