package cppfrontendtest

import "testing"

func TestCPPFrontendMethodOverloadInference(t *testing.T) {
	checkBorrowedInference(t, methodOverloadInferenceSource())
}
