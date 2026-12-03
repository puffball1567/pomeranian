package kir

import "fmt"

// NativeReferenceProjection describes the native signature, independently of
// the receiver's ref qualifier. Neither copy nor discard exports a reference.
type NativeReferenceProjection struct {
	Const   bool
	Rvalue  bool
	Discard bool
}

func NativeReferenceResultProjection(mode string) (NativeReferenceProjection, bool) {
	switch mode {
	case "ref-copy":
		return NativeReferenceProjection{}, true
	case "const-ref-copy":
		return NativeReferenceProjection{Const: true}, true
	case "rvalue-ref-copy":
		return NativeReferenceProjection{Rvalue: true}, true
	case "const-rvalue-ref-copy":
		return NativeReferenceProjection{Const: true, Rvalue: true}, true
	case "receiver-ref-discard":
		return NativeReferenceProjection{Discard: true}, true
	case "receiver-const-ref-discard":
		return NativeReferenceProjection{Const: true, Discard: true}, true
	case "receiver-rvalue-ref-discard":
		return NativeReferenceProjection{Rvalue: true, Discard: true}, true
	case "receiver-const-rvalue-ref-discard":
		return NativeReferenceProjection{Const: true, Rvalue: true, Discard: true}, true
	}
	return NativeReferenceProjection{}, false
}

// Projections copy or discard a native reference inside the adapter. They do
// not create a source reference value or extend a native object's lifetime.
func NativeReferenceResultLifetime(mode string) (string, bool) {
	if _, ok := NativeStringViewResultProjection(mode); ok {
		return "until-copy", true
	}
	p, ok := NativeReferenceResultProjection(mode)
	if !ok {
		return "", false
	}
	if p.Discard {
		return "until-discard", true
	}
	return "until-copy", true
}

func validateNativeReferenceResult(f Function) error {
	c := f.ForeignCPP
	if c.ResultPassing == "" && c.ResultLifetime == "" || nativeStringResultMode(c.ResultPassing) {
		return nil
	}
	lifetime, ok := NativeReferenceResultLifetime(c.ResultPassing)
	if !ok || c.ResultLifetime != lifetime || len(f.Parameters) == 0 ||
		(!nativeMethodOperation(c.ObjectOperation) && c.ObjectOperation != "function") {
		return fmt.Errorf("native reference projection requires a method or owner-argument function, explicit mode and matching lifetime")
	}
	p, _ := NativeReferenceResultProjection(c.ResultPassing)
	if !p.Discard {
		if !NativeSnapshotType(f.Result) && f.Result != TypeString {
			return fmt.Errorf("native reference copies require concrete scalar, enum or fixed value array results")
		}
	} else {
		if !nativeMethodOperation(c.ObjectOperation) {
			return fmt.Errorf("discarded receiver references require an instance method")
		}
		if f.Result != TypeVoid {
			return fmt.Errorf("discarded receiver references require a void source result")
		}
	}
	return nil
}

func cppNativeReferenceResult(f Function, ordinary string) string {
	p, ok := NativeReferenceResultProjection(f.ForeignCPP.ResultPassing)
	if !ok {
		return ordinary
	}
	typ := cppType(f.Result)
	if p.Discard {
		typ = cppNativeObjectName(f.Parameters[0].Type)
	}
	if p.Const {
		typ = "const " + typ
	}
	if p.Rvalue {
		return typ + "&&"
	}
	return typ + "&"
}
