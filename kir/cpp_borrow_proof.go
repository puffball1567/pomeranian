package kir

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// CPPBorrowEvidence records verification of a native borrow and any explicit
// bounds, exclusivity, returned-pointer, nullability or intrusive-list contract.
type CPPBorrowEvidence struct {
	MemoryFunctions   int              `json:"memoryFunctions"`
	VerifiedFunctions int              `json:"verifiedFunctions"`
	Profile           string           `json:"profile"`
	Symbol            string           `json:"symbol"`
	Parameter         string           `json:"parameter"`
	CountParameter    string           `json:"countParameter,omitempty"`
	UniqueParameter   string           `json:"uniqueParameter,omitempty"`
	ReturnsInto       string           `json:"returnsInto,omitempty"`
	NonnullParameter  string           `json:"nonnullParameter,omitempty"`
	NullableResult    bool             `json:"nullableResult,omitempty"`
	List              *CPPListContract `json:"list,omitempty"`
	Header            string           `json:"header"`
	HeaderSHA256      string           `json:"headerSHA256"`
	SnapshotSHA256    string           `json:"snapshotSHA256,omitempty"`
	KenbiSHA256       string           `json:"kenbiSHA256"`
	CheckSHA256       string           `json:"checkSHA256"`
	ContractsSHA256   string           `json:"contractsSHA256"`
}

type cppBorrowProof struct {
	binding  [32]byte
	evidence CPPBorrowEvidence
	snapshot string
}

func cppBorrowBinding(f Function) [32]byte {
	// Local names are transport details (library emission renames wrappers).
	// Native identity, signature, modes and the requirement remain bound.
	f.Name, f.Symbol = "", ""
	f.Body = nil               // Foreign declarations have no body; normalize null vs [].
	data, _ := json.Marshal(f) // Checked IR contains only JSON-serializable fields.
	return sha256.Sum256(data)
}

func validateCPPBorrowProfile(f Function) error {
	x := f.ForeignCPP
	if x == nil {
		return fmt.Errorf("Kenbi import %s requires a native contract", f.Name)
	}
	if f.CPPNullable && f.CPPReturnsInto == "" {
		return fmt.Errorf("Kenbi import %s: @nullable requires a checked @returns_into pointer result", f.Name)
	}
	if f.CPPNonnull != "" && f.CPPNonnull != x.BorrowParameter {
		return fmt.Errorf("Kenbi import %s: @nonnull requires the borrowed native pointer", f.Name)
	}
	if list := f.CPPList; list != nil {
		if !isCIdentifier(list.NodeType) || !isCIdentifier(list.Link) || !isCIdentifier(list.Head) || f.CPPReturnsInto != "" {
			return fmt.Errorf("Kenbi import %s: @list and @drains require simple native identifiers on a scalar-result adapter", f.Name)
		}
	}
	if f.CPPLocks != nil {
		if err := f.CPPLocks.validate(); err != nil {
			return fmt.Errorf("Kenbi import %s: %w", f.Name, err)
		}
		if h := f.CPPLocks.Handoff; h != nil {
			if err := h.validate(x.Symbol); err != nil {
				return fmt.Errorf("Kenbi import %s: %w", f.Name, err)
			}
		}
	}
	if jump := f.CPPJump; jump != nil {
		if !isCIdentifier(jump.Helper) || !isCIdentifier(jump.Target) || jump.Helper == x.Symbol || f.CPPReturnsInto != "" {
			return fmt.Errorf("Kenbi import %s: @longjmps_to requires a distinct named helper and target on a scalar-result adapter", f.Name)
		}
	}
	if resize := f.CPPRealloc; resize != nil {
		if !isCIdentifier(resize.Owner) || !isCIdentifier(resize.Result) || resize.Owner == resize.Result || f.CPPReturnsInto != "" {
			return fmt.Errorf("Kenbi import %s: @realloc requires distinct owner and result pointers on a scalar-result adapter", f.Name)
		}
	}
	if distinct := f.CPPDistinct; distinct != nil {
		if !isCIdentifier(distinct.Helper) || !isCIdentifier(distinct.First) || !isCIdentifier(distinct.Second) ||
			distinct.First == distinct.Second || distinct.Helper == x.Symbol {
			return fmt.Errorf("Kenbi import %s: @distinct requires a private helper and two different parameter names", f.Name)
		}
	}
	if f.CPPUnsafeRelease != "" && !isCIdentifier(f.CPPUnsafeRelease) {
		return fmt.Errorf("Kenbi import %s: @unsafe review requires a named native release operand", f.Name)
	}
	scalarResult := taskScalar(f.Result)
	var returnedElement Type
	if f.CPPReturnsInto != "" {
		value, ok := foreignPointerOptionalValue(f.Result)
		scalarResult = ok && isRuntimeInteger(value) && x.ResultPassing == "optional-value-const-pointer-copy"
		if !scalarResult || f.CPPReturnsInto != x.BorrowParameter {
			return fmt.Errorf("Kenbi import %s: @returns_into requires an optional const-pointer copy from the borrowed native pointer", f.Name)
		}
		returnedElement = value
	}
	signature := len(f.Parameters) > 0 && len(x.ParameterPassing) == len(f.Parameters) && scalarResult
	boundary := x.ObjectOperation == "" && x.NoEscape && x.Effects == "stateful" && (x.LanguageLinkage == "" || x.LanguageLinkage == "cpp")
	identity := isCIdentifier(x.Symbol) && isCIdentifier(x.BorrowParameter)
	plainCall := (x.ResultPassing == "" || f.CPPReturnsInto != "") && len(x.TemplateArguments) == 0 && len(x.TemplateSpecialization) == 0
	if !signature || !boundary || !identity || !plainCall {
		return fmt.Errorf("Kenbi import %s requires a stateful nonthrowing free-function const-buffer scalar contract with borrowParameter", f.Name)
	}
	buffers := 0
	for i, p := range f.Parameters {
		switch x.ParameterPassing[i] {
		case "value":
			if !taskScalar(p.Type) {
				return fmt.Errorf("Kenbi import %s requires integer/boolean value arguments", f.Name)
			}
		case "const-buffer":
			length, element, ok := ArrayInfo(p.Type)
			if !ok || !taskScalar(element) {
				return fmt.Errorf("Kenbi import %s requires a fixed scalar array", f.Name)
			}
			if returnedElement != "" && returnedElement != element {
				return fmt.Errorf("Kenbi import %s: @returns_into result must copy the buffer element type", f.Name)
			}
			if f.CPPNonnull != "" && length == 0 {
				return fmt.Errorf("Kenbi import %s: @nonnull requires a nonempty fixed buffer", f.Name)
			}
			buffers++
		default:
			return fmt.Errorf("Kenbi import %s supports only value and const-buffer arguments", f.Name)
		}
	}
	if buffers != 1 {
		return fmt.Errorf("Kenbi import %s requires exactly one fixed scalar array", f.Name)
	}
	if pair := f.CPPCountedBy; pair != nil &&
		(pair.Pointer != x.BorrowParameter || !isCIdentifier(pair.Count) || pair.Pointer == pair.Count) {
		return fmt.Errorf("Kenbi import %s: @counted_by requires the borrowed native pointer and a distinct count parameter", f.Name)
	}
	if f.CPPUnique != "" && f.CPPUnique != x.BorrowParameter {
		return fmt.Errorf("Kenbi import %s: @unique requires the borrowed native pointer", f.Name)
	}
	return validateForeignArgumentOrder(f)
}

func validateCPPBorrowProof(f Function) error {
	if err := validateCPPBorrowProfile(f); err != nil {
		return err
	}
	if f.kenbiBorrow == nil || f.kenbiBorrow.binding != cppBorrowBinding(f) {
		return fmt.Errorf("Kenbi import %s requires fresh binding-specific borrow verification", f.Name)
	}
	return nil
}

// CPPImportEvidence returns copies; JSON evidence alone cannot authorize an
// import. Changing any checked binding field invalidates its private proof.
func CPPImportEvidence(m Module) ([]CPPBorrowEvidence, error) {
	var out []CPPBorrowEvidence
	for _, f := range InferOwnership(m).Functions {
		if !f.RequireKenbi {
			continue
		}
		if err := validateCPPBorrowProof(f); err != nil {
			return nil, err
		}
		evidence := f.kenbiBorrow.evidence
		if evidence.List != nil {
			list := *evidence.List
			evidence.List = &list
		}
		out = append(out, evidence)
	}
	return out, nil
}

func cppBorrowComment(f Function) string {
	if !f.RequireKenbi || f.kenbiBorrow == nil {
		return ""
	}
	e := f.kenbiBorrow.evidence
	comment := "  // Kenbi verified borrow: " + e.Symbol + "/" + e.Parameter + "; header SHA256=" + e.HeaderSHA256 + "; tool SHA256=" + e.KenbiSHA256 + ". Other native assumptions remain explicit.\n"
	if e.CountParameter != "" {
		comment += "  // Kenbi checked bounds for " + e.Parameter + " using " + e.CountParameter + "; snapshot SHA256=" + e.SnapshotSHA256 + ".\n"
	}
	if e.UniqueParameter != "" {
		comment += "  // Kenbi checked exclusivity of " + e.UniqueParameter + ". Snapshot SHA256=" + e.SnapshotSHA256 + ".\n"
	}
	if e.ReturnsInto != "" {
		comment += "  // Kenbi checked returned-pointer provenance for " + e.ReturnsInto + ". Snapshot SHA256=" + e.SnapshotSHA256 + ".\n"
	}
	if e.List != nil {
		comment += "  // Kenbi checked the intrusive list " + e.List.NodeType + "::" + e.List.Link + " and drain of " + e.List.Head + ". Snapshot SHA256=" + e.SnapshotSHA256 + ".\n"
	}
	return comment
}

func cppVerificationHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
