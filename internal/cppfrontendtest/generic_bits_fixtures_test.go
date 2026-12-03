package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericBitsHelpers = `
export function Shapes<T extends unsignedInteger>(a:T):[7]T{return [bitFloor(a),bitCeil(bitFloor(a)),bitCeil(a>>1),reverseBits(a),reverseBytes(a),reverseBits(reverseBits(a)),reverseBytes(reverseBytes(a))];}
export function Rotate<T extends unsignedInteger,C extends integer>(a:T,c:C):[2]T{return [rotateLeft(a,c),rotateRight(a,c)];}
export function SignedRotate<T extends unsignedInteger,C extends signedInteger>(a:T,c:C):[2]T{return Rotate(a,c);}
export function UnsignedRotate<T extends unsignedInteger,C extends unsignedInteger>(a:T,c:C):[2]T{return Rotate(a,c);}
export function Flip<T extends unsignedInteger = uint64>(a:T):T{return reverseBits(a);}
export function Ceiling<T extends unsignedInteger = uint64>(a:T):T{return bitCeil(a);}
export function Width<T extends unsignedInteger>(a:T):int64{return bitWidth(a);}
export function Single<T extends unsignedInteger>(a:T):boolean{return hasSingleBit(a);}
`

func genericBitsFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, width := range []int{8, 16, 32, 64} {
		typ := fmt.Sprintf("uint%d", width)
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64):{values:[27]%s,width:int64,single:boolean}{const a=%s(x);const shapes=API.Shapes(a);`, typ, typ, typ)
		for i, f := range numericConstraintFamilies()[:8] {
			helper := "SignedRotate"
			if i >= 4 {
				helper = "UnsignedRotate"
			}
			fmt.Fprintf(&s, "const r%d=API.%s(a,%s);", i, helper, orderedNumericDecode(f, "y"))
		}
		fmt.Fprintf(&s, `const own=API.Rotate(a,%s(y));const flip:(v:%s)=>%s=API.Flip;const ceiling:(v:%s)=>%s=API.Ceiling;return {values:[...shapes,...r0,...r1,...r2,...r3,...r4,...r5,...r6,...r7,...own,flip(a),ceiling(bitFloor(a))],width:API.Width(a),single:API.Single(a)};}`, typ, typ, typ, typ, typ)
	}
	s.WriteString(`function Legacy():int64{const flip=API.Flip;const ceiling=API.Ceiling;return flip(flip(uint64(42)))==uint64(42)&&ceiling(uint64(31))==uint64(32)?42:0;}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": genericBitsHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
