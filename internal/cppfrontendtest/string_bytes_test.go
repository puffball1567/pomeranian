package cppfrontendtest

import "testing"

const stringBytesSource = `function Evaluate(x:int64):int64{
 let bytes:[4]uint8=[uint8(x),0,255,128];
 const text=stringFromBytes(bytes);bytes[0]=0;
 const output=stringToBytes<4>(text);
 assert(output[0]==uint8(x));assert(output[1]==0);assert(output[2]==255);assert(output[3]==128);
 const empty:[0]uint8=[];assert(stringFromBytes(empty)=="");assert(len(stringToBytes<0>(""))==0);
 const changed=stringToBytes<4>(slice(text,1,4)+"!");
 return int64(output[0])+int64(changed[0])+int64(changed[1])+int64(changed[2])+int64(changed[3]);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringBytesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringBytesSource, func(x int64) int64 {
		bytes := [4]byte{byte(x), 0, 255, 128}
		text := string(bytes[:])
		bytes[0] = 0
		changed := []byte(text[1:] + "!")
		total := int64(text[0])
		for _, b := range changed {
			total += int64(b)
		}
		return total
	})
}

func TestCPPFrontendStringBytesRejections(t *testing.T) {
	for _, body := range []string{
		`return len(stringFromBytes([1,2]));`, `return len(stringFromBytes("x"));`,
		`return len(stringFromBytes());`, `return len(stringToBytes<1>(1));`,
		`return len(stringToBytes<4097>(""));`, `return len(stringToBytes<-1>(""));`,
		`return len(stringToBytes<1>());`, `const a:[1][1]uint8=[[1]];return len(stringFromBytes(a));`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendStringBytesTraps(t *testing.T) {
	for _, body := range []string{`return len(stringToBytes<1>(""));`, `return len(stringToBytes<0>("x"));`, `return len(stringToBytes<2>("abc"));`} {
		checkCPPFrontendTrap(t, `function result():int64{`+body+`}`)
	}
}
