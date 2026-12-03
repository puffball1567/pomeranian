package cppfrontendtest

import (
	"fmt"
	"strings"
)

const deferredGenericHelpers = `
function DGOnly<T>(...values:Array<T>):void{Record(10);Record(len(values));}
function DGSize<T>(values:Array<T> = []):void{Record(11);Record(len(values));}
function DGCheck<T extends comparable>(head:T,tail:T=head,...values:Array<T>):void{
 Record(12);Record(head==tail?1:0);Record(len(values));for(const value of values){Record(value==head?1:0);}
}
function DGPair<T,U>(left:T,right:U):void{Record(13);}
function DGDefault<T>(head:T,tail:T=head):void{Record(14);}
`

func deferredGenericSource() string {
	var source strings.Builder
	source.WriteString(`import cpp {Record} from "output";`)
	source.WriteString(dynamicCollectionSource())
	source.WriteString(deferredGenericHelpers)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&source, `function DGRun%[1]s(seed:uint64,n:uint32):int64{
 let values=Make%[1]s(seed,n);let head=Needle%[1]s(seed,false);
 defer DGCheck(head);defer DGCheck<%[1]s>(head,head,...values);
 defer DGSize(values);defer DGSize<%[1]s>();
 defer DGOnly(...values);defer DGOnly<%[1]s>();
 head=Needle%[1]s(seed,true);if(len(values)>0){values=arrayWrite(values,0,head).value;}values=append(values,head);
 return len(values);
}
`, f.name)
	}
	return source.String()
}

func deferredGenericExpected(out *strings.Builder, f collectionFixture, seed uint64, n uint32) {
	values := collectionSlice(f.values(seed), 0, int64(n))
	head := f.find(seed, false).value
	check := func(xs []collectionValue) {
		fmt.Fprint(out, "12;")
		if head == head {
			fmt.Fprint(out, "1;")
		} else {
			fmt.Fprint(out, "0;")
		}
		fmt.Fprintf(out, "%d;", len(xs))
		for _, v := range xs {
			if v.value == head {
				fmt.Fprint(out, "1;")
			} else {
				fmt.Fprint(out, "0;")
			}
		}
	}
	func() {
		defer check(nil)
		defer check(append([]collectionValue(nil), values...))
		defer func() { fmt.Fprintf(out, "11;%d;", len(values)) }()
		defer func() { fmt.Fprint(out, "11;0;") }()
		defer func() { fmt.Fprintf(out, "10;%d;", len(values)) }()
		defer func() { fmt.Fprint(out, "10;0;") }()
	}()
	fmt.Fprintf(out, "%d|", len(values)+1)
}
