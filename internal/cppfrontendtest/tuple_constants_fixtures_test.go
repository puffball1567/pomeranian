package cppfrontendtest

import (
	"fmt"
	"strings"
)

func tupleConstantSeeds() [][2]uint64 {
	return [][2]uint64{{0, ^uint64(0)}, {1, 1 << 63}, {127, 128}, {255, 256}, {32767, 32768}, {1<<31 - 1, 1 << 31}, {1<<32 - 1, 1 << 32}, {^uint64(0), ^uint64(0) - 1}}
}
func tupleConstantFamilies() []collectionFixture {
	var out []collectionFixture
	for _, f := range collectionFixtures() {
		if f.name != "float32" && f.name != "float64" {
			out = append(out, f)
		}
	}
	return out
}
func tupleConstantsFiles() map[string]string {
	var source strings.Builder
	for _, f := range tupleConstantFamilies() {
		for i, seeds := range tupleConstantSeeds() {
			id := fmt.Sprintf("%s%d", f.name, i)
			r := strings.NewReplacer("$ID", id, "$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", fmt.Sprintf("uint64(%d)", seeds[0])), "$B", strings.ReplaceAll(f.items[0], "seed", fmt.Sprintf("uint64(%d)", seeds[1])))
			source.WriteString(r.Replace(`
const A$ID:$T=$A;const B$ID:$T=$B;
const BASE$ID:[string,$T,$T,boolean]=["tag",A$ID,B$ID,true];
const REV$ID:[boolean,$T,$T,string]=BASE$ID.toReversed();
const MID$ID:[$T,$T]=BASE$ID.slice(1+0,1+2);
const CHANGE$ID:[string,$T,$T,boolean]=BASE$ID.withElement(1+1,A$ID);
const JOIN$ID:[string,$T,$T,boolean,$T,$T]=BASE$ID.concat(MID$ID);
const ARRAY$ID:[2]$T=MID$ID.toArray();
const COUNT$ID:int64=BASE$ID.length;
function Run$ID():[12]$T{
 return [REV$ID[1],REV$ID[2],MID$ID[0],MID$ID[1],CHANGE$ID[2],BASE$ID[2],JOIN$ID[4],JOIN$ID[5],ARRAY$ID[0],ARRAY$ID[1],BASE$ID[COUNT$ID-2],CHANGE$ID[1+1]];
}
`))
		}
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

const tupleConstantBounds = `
const PACKET:[int64,boolean,int64]=[20,true,22];
const N:int64=PACKET.length;
type Values=[len(PACKET.slice(0,2))]int64;
function Evaluate(n:int64):int64{
 let pair:[int64,int64]=[n,1];
 pair[(N-1)/2-1]+=pair[false?(1/0):1];
 const copy=pair.withElement(int8(1+0),pair[1]);
 const selected=copy.slice((N-N),N-1).toReversed();
 const values:Values=[selected[0],selected[1]];
 return values[0]+values[1];
}
function result():int64{return Evaluate(40);}
`
