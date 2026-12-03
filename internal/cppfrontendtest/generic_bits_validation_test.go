package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericBitCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericBitsFiles()}
	for _, source := range []string{
		`function F<T extends unsignedInteger>(a:T):T{return bitCeil(bitFloor(reverseBits(a)));}function result():int64{return int64(F(uint8(1)));}`,
		`function F<T extends unsignedInteger,C extends signedInteger>(a:T,c:C):T{return rotateLeft(a,c);}function result():int64{return int64(F(uint16(42),int64(-9223372036854775808)));}`,
		`function F<T extends unsignedInteger,C extends unsignedInteger>(a:T,c:C):T{return rotateRight(a,c);}function result():int64{return int64(F(uint64(42),uint64(18446744073709551615)));}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, expr := range []string{
		`function F<T>(a:T):T{return bitFloor(a);}`,
		`function F<T extends integer>(a:T):T{return bitCeil(a);}`,
		`function F<T extends signedInteger>(a:T):int64{return bitWidth(a);}`,
		`function F<T extends number>(a:T):boolean{return hasSingleBit(a);}`,
		`function F<T extends floating>(a:T):T{return reverseBits(a);}`,
		`function F<T extends ordered>(a:T):T{return reverseBytes(a);}`,
		`function F<T extends comparable>(a:T):T{return rotateLeft(a,1);}`,
		`function F<T extends unsignedInteger,C>(a:T,c:C):T{return rotateRight(a,c);}`,
		`function F<T extends unsignedInteger,C extends number>(a:T,c:C):T{return rotateLeft(a,c);}`,
		`function F<T extends unsignedInteger,C extends floating>(a:T,c:C):T{return rotateRight(a,c);}`,
		`function F<T extends unsignedInteger>(a:T):T{return bitFloor<T>(a);}`,
		`function F<T extends unsignedInteger>(a:T):T{return reverseBits<T>(a);}`,
		`function F<T extends unsignedInteger>(a:T):T{return rotateLeft<T>(a,1);}`,
		`function F<T extends unsignedInteger>(a:T):T{return bitCeil(a,a);}`,
		`function F<T extends unsignedInteger>(a:T):T{return reverseBytes();}`,
		`function F<T extends unsignedInteger>(a:T):T{return rotateRight(a,false);}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": expr + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}

func testGenericBitMemory(t *testing.T) {
	cases := genericBitCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: four accepted and %d normally rejected", len(cases), len(cases)-4)
}
