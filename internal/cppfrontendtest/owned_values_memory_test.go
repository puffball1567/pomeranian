package cppfrontendtest

import "testing"

func TestCPPFrontendOwnedValuesCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{ownedValuesSource, false},
		{ownedArraySelectorSource, false},
		{ownedMixedSelectorSource, false},
		{`type Small=Box<uint8>;function take(x:Small):Small{return x;}function result():int64{const a:Small=box(255);const b=take(a);return int64(boxRead(b));}`, false},
		{`type Bad=Box<Array<string>>;function result():int64{return 0;}`, true},
		{`function result():int64{const x:Box<uint8> = box(256);return 0;}`, true},
	})
}
