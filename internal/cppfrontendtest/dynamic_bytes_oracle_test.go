package cppfrontendtest

import (
	"fmt"
	"strings"
)

// Go string/slice conversions independently model the complete byte payload.
func dynamicBytesExpected(out *strings.Builder, value string) {
	bytes := []byte(value)
	text := string(bytes)
	changed := append([]byte(nil), bytes...)
	if len(changed) > 0 {
		changed[0] = 254
	}
	bytes = append(bytes, 17)
	preserved := []byte(text)
	round := append([]byte(nil), preserved...)
	joined := append(append([]byte(nil), preserved...), 0, 255)
	for _, result := range [][]byte{preserved, round, changed, joined, {}} {
		fmt.Fprint(out, len(result), " ")
		for _, b := range result {
			fmt.Fprint(out, collectionToken(b).token, " ")
		}
	}
	for _, s := range []string{text, string(changed), string(joined), string([]byte(value)), string(preserved)} {
		fmt.Fprint(out, collectionToken(s).token, " ")
	}
	fmt.Fprintln(out, len(bytes), len(preserved), len([]byte(text)), "")
}
