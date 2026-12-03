package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

func deferredValuesSource() string {
	var source strings.Builder
	source.WriteString(`import cpp {Record} from "output";`)
	source.WriteString(dynamicCollectionSource())
	for _, f := range collectionFixtures() {
		expression := "int64(value)"
		switch f.name {
		case "boolean":
			expression = "value?1:0"
		case "float32":
			expression = "int64(bitCast<uint32>(value))"
		case "float64":
			expression = "int64(bitCast<uint64>(value))"
		}
		fmt.Fprintf(&source, "function DVScalar%s(value:%s):void{", f.name, f.name)
		if f.name == "string" {
			source.WriteString("Record(len(value));for(let i=0;i<len(value);i+=1){Record(int64(value[i]));}")
		} else {
			fmt.Fprintf(&source, "Record(%s);", expression)
		}
		fmt.Fprintf(&source, `}
function DVFixed%[1]s(value:[2]%[1]s):void{for(const x of value){DVScalar%[1]s(x);}}
function DVArray%[1]s(value:Array<%[1]s>):void{Record(len(value));for(const x of value){DVScalar%[1]s(x);}}
function DVRow%[1]s(value:{head:%[1]s,pair:[2]%[1]s}):void{DVScalar%[1]s(value.head);DVFixed%[1]s(value.pair);}
function DVRun%[1]s(seed:uint64,n:uint32):int64{
 let values=Make%[1]s(seed,n);let scalar=Needle%[1]s(seed,false);
 let pair:[2]%[1]s=[scalar,scalar];let row:{head:%[1]s,pair:[2]%[1]s}={head:scalar,pair:pair};
 defer DVScalar%[1]s(scalar);defer DVFixed%[1]s(pair);defer DVRow%[1]s(row);defer DVArray%[1]s(values);
 scalar=Needle%[1]s(seed,true);pair[0]=scalar;row.head=scalar;
 if(len(values)>0){values=arrayWrite(values,0,scalar).value;}values=append(values,scalar);
 {defer DVArray%[1]s(values);defer DVScalar%[1]s(scalar);}
 return len(values);
}
`, f.name)
	}
	return source.String()
}

func deferredWriteValue(out *strings.Builder, v collectionValue) {
	if text, ok := v.value.(string); ok {
		fmt.Fprintf(out, "%d;", len(text))
		for _, b := range []byte(text) {
			fmt.Fprintf(out, "%d;", b)
		}
		return
	}
	fmt.Fprintf(out, "%s;", v.token)
}

func deferredValuesExpected(out *strings.Builder, f collectionFixture, seed uint64, n uint32) {
	old := collectionSlice(f.values(seed), 0, int64(n))
	head, changed := f.find(seed, false), f.find(seed, true)
	next := append([]collectionValue(nil), old...)
	if len(next) != 0 {
		next[0] = changed
	}
	next = append(next, changed)
	array := func(values []collectionValue) {
		fmt.Fprintf(out, "%d;", len(values))
		for _, v := range values {
			deferredWriteValue(out, v)
		}
	}
	// Each small scope has its own Go defer stack; arrays are explicitly copied
	// because Pomeranian value arrays do not share Go slice backing storage.
	func() {
		defer deferredWriteValue(out, head)
		defer func() { deferredWriteValue(out, head); deferredWriteValue(out, head) }()
		defer func() { deferredWriteValue(out, head); deferredWriteValue(out, head); deferredWriteValue(out, head) }()
		defer array(append([]collectionValue(nil), old...))
		func() {
			defer array(append([]collectionValue(nil), next...))
			defer deferredWriteValue(out, changed)
		}()
	}()
	out.WriteString(strconv.Itoa(len(next)))
	out.WriteByte('|')
}
