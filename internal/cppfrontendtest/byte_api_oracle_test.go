package cppfrontendtest

import (
	"fmt"
	"strings"
)

func byteAPIExpected(out *strings.Builder, text string) {
	method := []byte(text)
	module := []byte(text)
	copied := []byte(text)
	changed := append([]byte(nil), copied...)
	if len(changed) > 0 {
		changed[0] = 42
	}
	for _, result := range [][]byte{method, module, copied, changed, {}, []byte(string([]byte(text)))} {
		fmt.Fprint(out, len(result), " ")
		for _, b := range result {
			fmt.Fprint(out, collectionToken(b).token, " ")
		}
	}
	for _, result := range []string{string(method), string(module), string(copied), string(changed), string([]byte{0, 255}), "", string([]byte(text))} {
		fmt.Fprint(out, collectionToken(result).token, " ")
	}
	fmt.Fprintln(out, len(method), len(copied), "")
}
