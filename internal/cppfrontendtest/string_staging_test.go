package cppfrontendtest

import (
	"fmt"
	"testing"
)

const stringStagingSource = `function Identity(s:string):string{return s;}
function Read(s:string):int64{return int64(s[0])+len(slice(s,0,len(s)));}
function Evaluate(x:int64):int64{
 const seed="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
 const suffix=x<0?"\x00\xff":"!?";
 const callback=(s:string):string=>s+suffix;
 const read=(r:{text:string,rows:[2]string}):int64=>Read(r.text)+Read(r.rows[0])+Read(r.rows[1]);
 const a=seed+suffix;let copy=a;const rows=[a,seed];const record={text:a,rows:rows};
 const result=callback(a);copy+="changed";
 const nested=Identity(seed+suffix);
 assert(a==seed+suffix);assert(rows[0]==a);assert(record.text==a);assert(record.rows[0]==a);
 assert(result==a+suffix);assert(nested==a);assert(copy!=a);
 assert(indexOf(Identity(a),slice(Identity(a),0,16))==0);
 assert(lastIndexOf(Identity(seed),"0123",len(Identity(seed)))==48);
 return Read(Identity(a))+read({text:Identity(a),rows:[Identity(seed),Identity(result)]})+int64((Identity(seed)+suffix)[len(seed)])+len(copy);
}function result():int64{return Evaluate(5);}`

func stringStagingOracle(x int64) int64 {
	seed := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	suffix := "!?"
	if x < 0 {
		suffix = "\x00\xff"
	}
	a := seed + suffix
	read := func(s string) int64 { return int64(s[0]) + int64(len(s)) }
	return read(a) + read(a) + read(seed) + read(a+suffix) + int64(suffix[0]) + int64(len(a+"changed"))
}

func TestCPPFrontendStringStagingDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringStagingSource, stringStagingOracle)
}

func TestCPPFrontendStringStagingMemory(t *testing.T) {
	checkGeneratedStringsMemory(t, stringStagingSource, fmt.Sprintf("%d\n", stringStagingOracle(5)))
}
