package cppfrontendtest

import (
	"math/rand"
	"strings"
)

const dynamicBytesCore = `export function Encode(value:string):Array<uint8>{return stringToBytes(value);}export function Decode(value:Array<uint8>):string{return stringFromBytes(value);}export function Identity<T>(values:Array<T>):Array<T>{return values;}`
const dynamicBytesMain = `import * as Codec from "./api.kirsrc";
function Run(value:string):{arrays:[5]Array<uint8>;texts:[5]string;metrics:[3]int64}{
 let bytes=Codec.Encode(value);const text=Codec.Decode(bytes);let changed=bytes;
 if(len(changed)>0){changed=arrayWrite(changed,0,254).value;}
 bytes=append(bytes,17);const preserved=stringToBytes(text);const round=Codec.Identity(preserved);
 const joined=concat(preserved,[uint8(0),uint8(255)]);const empty=stringToBytes("");
 return {arrays:[preserved,round,changed,joined,empty],texts:[text,Codec.Decode(changed),Codec.Decode(joined),Codec.Decode(Codec.Encode(value)),Codec.Decode(preserved)],metrics:[len(bytes),len(preserved),len(stringToBytes(text))]};
}
function result():int64{return 42;}`

func dynamicBytesFiles() map[string]string {
	return map[string]string{"core.kirsrc": dynamicBytesCore, "left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`, "main.kirsrc": dynamicBytesMain}
}

func dynamicBytesInputs() []string {
	rows := []string{"", "a\x00b", "\xff\x80bad\x00", "日本🐱", strings.Repeat("heap-\x00🐱", 32)}
	for n := 0; n < 256; n++ {
		rows = append(rows, string([]byte{byte(n)}))
	}
	for _, n := range []int{15, 16, 22, 23, 127, 128, 255, 256, 257, 4095, 4096, 4097, 8192, 65536} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i)
		}
		rows = append(rows, string(b))
	}
	rng := rand.New(rand.NewSource(490123))
	for len(rows) < 320 {
		b := make([]byte, rng.Intn(513))
		for i := range b {
			b[i] = byte(rng.Intn(256))
		}
		rows = append(rows, string(b))
	}
	return rows
}
