package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericDefaultsHelpers = `
function GDValue<T>(head:T,tail:T=head):T{return tail;}
function GDCopy<T>(head:T,tail:T=head):Array<T>{return [head,tail];}
function GDCollect<T>(head:T,tail:T=head,...values:Array<T>):Array<T>{return [head,tail,...values];}
function GDEmpty<T>(values:Array<T> = []):Array<T>{return values;}
function GDFree<T>(n:int64=1,...values:Array<T>):Array<T>{return values;}
function GDCount<T>(n:int64=1,...values:Array<T>):int64{return n+len(values);}
function GDFixed<T>(head:T,values:[2]T=[head,head]):[2]T{return values;}
function GDStep<T>(values:Array<T>,start:int64=0,end:int64=len(values)):Array<T>{return slice(values,start,end);}
function GDRelay<U>(values:Array<U>,more:Array<U> = GDEmpty<U>()):Array<U>{return concat(GDStep<U>(values),more);}
function GDMulti<T,U>(tag:U,head:T,tail:T=head,...values:Array<T>):Array<T>{return GDCollect<T>(head,tail,...values);}
function GDEqual<T extends comparable>(head:T,tail:T=head):boolean{return head==tail;}
function GDSum<T extends integer>(head:T,tail:T=head):T{return head+tail;}
function GDSigned<T extends signedInteger>(head:T,tail:T=head):T{return head-tail;}
function GDUnsigned<T extends unsignedInteger>(head:T,tail:T=head):T{return head-tail;}
`

var genericDefaultsFields = []string{"original", "pair", "inferred", "explicit", "spread", "part", "tail", "empty", "relay", "multi", "free", "duplicated"}

func genericDefaultsSource() string {
	var source strings.Builder
	source.WriteString(dynamicCollectionSource())
	source.WriteString(genericDefaultsHelpers)
	for i, f := range collectionFixtures() {
		fmt.Fprintf(&source, "function GD%s(seed:uint64,n:uint32):{", f.name)
		for _, field := range genericDefaultsFields {
			fmt.Fprintf(&source, "%s:Array<%s>,", field, f.name)
		}
		fmt.Fprintf(&source, "equal:boolean,different:boolean,count:int64")
		if i < 8 {
			fmt.Fprintf(&source, ",sum:%s,zero:%s", f.name, f.name)
		}
		fmt.Fprintf(&source, `}{const xs=Make%s(seed,n);const head=Needle%s(seed,false);const needle=Needle%s(seed,true);const fixed=GDFixed(head);
return {original:xs,pair:GDCollect(fixed[0],fixed[1]),inferred:GDCopy(head),explicit:GDCollect<%s>(head),spread:GDCollect(head,needle,...xs),part:GDStep(xs),tail:GDStep(xs,-2),empty:GDEmpty<%s>(),relay:GDRelay(xs),multi:GDMulti(true,head),free:GDFree<%s>(),duplicated:GDRelay(xs,xs),equal:GDEqual(head),different:GDEqual(head,needle),count:GDCount<%s>()`, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		if i < 8 {
			zero := "GDUnsigned"
			if i < 4 {
				zero = "GDSigned"
			}
			fmt.Fprintf(&source, ",sum:GDSum(head),zero:%s(head)", zero)
		}
		source.WriteString("};}\n")
	}
	return source.String()
}

func genericDefaultsExpected(f collectionFixture, seed uint64, n uint32, out *strings.Builder) {
	values := f.values(seed)[:n]
	head, needle := f.find(seed, false), f.find(seed, true)
	for _, array := range [][]collectionValue{values, {head, head}, handwrittenDefaultRest(head, nil), {head, head}, append([]collectionValue{head, needle}, values...), values, collectionSlice(values, -2, int64(len(values))), nil, values, {head, head}, nil, append(handwrittenGenericRest(values...), values...)} {
		writeCollection(out, array)
	}
	fmt.Fprint(out, boolDigit(head.value == head.value), " ", boolDigit(head.value == needle.value), " ", 1, " ")
	if strings.HasPrefix(f.name, "int") || strings.HasPrefix(f.name, "uint") {
		fmt.Fprint(out, genericIntegerSum(f, []collectionValue{head}, seed).token, " ", collectionToken(zeroCollectionInteger(f)).token, " ")
	}
}

func zeroCollectionInteger(f collectionFixture) any {
	// The fixture's second integer value is its correctly typed zero.
	return f.values(0)[1].value
}
