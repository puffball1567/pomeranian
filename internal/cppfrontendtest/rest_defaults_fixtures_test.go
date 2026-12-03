package cppfrontendtest

import (
	"fmt"
	"strings"
)

var restDefaultsFields = []string{"original", "omitted", "one", "full", "spread", "mixed", "forwarded", "forwardSpread", "zero", "zeroSpread"}

func restDefaultsSource() string {
	var source strings.Builder
	source.WriteString(dynamicCollectionSource())
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&source, `function RDMake%s(seed:uint64,head:%s=Needle%s(seed,false),tail:%s=head,...values:Array<%s>):Array<%s>{return [head,tail,...values];}
function RDForward%s(seed:uint64,head:%s=Needle%s(seed,false),...values:Array<%s>):Array<%s>{return RDMake%s(seed,head,head,...values);}
function RDZero%s(head:%s=Needle%s(0,false),...values:Array<%s>):Array<%s>{return [head,...values];}
`, f.name, f.name, f.name, f.name, f.name, f.name,
			f.name, f.name, f.name, f.name, f.name, f.name,
			f.name, f.name, f.name, f.name, f.name)
		fmt.Fprintf(&source, "function RD%s(seed:uint64,n:uint32):{", f.name)
		for i, field := range restDefaultsFields {
			if i != 0 {
				source.WriteByte(',')
			}
			fmt.Fprintf(&source, "%s:Array<%s>", field, f.name)
		}
		fmt.Fprintf(&source, `}{const xs=Make%s(seed,n);const head=Needle%s(seed,false);const needle=Needle%s(seed,true);
return {original:xs,omitted:RDMake%s(seed),one:RDMake%s(seed,needle),full:RDMake%s(seed,needle,head),spread:RDMake%s(seed,needle,head,...xs),mixed:RDMake%s(seed,head,needle,...[],...xs,needle,...xs),forwarded:RDForward%s(seed),forwardSpread:RDForward%s(seed,needle,...xs),zero:RDZero%s(),zeroSpread:RDZero%s(needle,...xs)};}
`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
	}
	return source.String()
}

// Go has no default parameters. This independently models positional omission
// while copying variadic storage instead of inheriting Go slice aliasing.
func handwrittenDefaultRest[T any](fallback T, supplied []T, rest ...T) []T {
	head := fallback
	if len(supplied) > 0 {
		head = supplied[0]
	}
	tail := head
	if len(supplied) > 1 {
		tail = supplied[1]
	}
	return append([]T{head, tail}, rest...)
}

func restDefaultsExpected(f collectionFixture, seed uint64, n uint32, out *strings.Builder) {
	values := f.values(seed)[:n]
	head, needle := f.find(seed, false), f.find(seed, true)
	mixed := append(handwrittenGenericRest(values...), needle)
	mixed = append(mixed, values...)
	for _, values := range [][]collectionValue{
		values, handwrittenDefaultRest(head, nil), handwrittenDefaultRest(head, []collectionValue{needle}),
		handwrittenDefaultRest(head, []collectionValue{needle, head}), handwrittenDefaultRest(head, []collectionValue{needle, head}, values...),
		handwrittenDefaultRest(head, []collectionValue{head, needle}, mixed...), handwrittenDefaultRest(head, nil),
		handwrittenDefaultRest(head, []collectionValue{needle}, values...), {f.find(0, false)}, append([]collectionValue{needle}, values...),
	} {
		writeCollection(out, values)
	}
}
