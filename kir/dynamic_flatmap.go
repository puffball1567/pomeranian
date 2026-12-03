package kir

import (
	"fmt"
	"strings"
)

func dynamicFlatMapElement(result Type) (Type, bool) {
	if element, ok := DynamicArrayInfo(result); ok {
		return element, true
	}
	n, element, ok := ArrayInfo(result)
	return element, ok && n <= 4096 && isDynamicArray(DynamicArrayType(element))
}

// Chunks are private callback results. Transfer the first owning chunk's
// vector directly, then move subsequent elements before releasing each chunk.
func emitCPPFlatMapChunk(out *strings.Builder, prefix, call string, owning bool) {
	chunk, result := prefix+"_chunk", prefix+"_result"
	fmt.Fprintf(out, "auto %s = %s; if (%s.empty()) continue; ", chunk, call, chunk)
	if owning {
		fmt.Fprintf(out, "if (%s.empty()) { %s = std::move(%s); continue; } ", result, result, chunk)
	}
	fmt.Fprintf(out, "%s.insert(%s.end(), std::make_move_iterator(%s.begin()), std::make_move_iterator(%s.end())); ", result, result, chunk, chunk)
}

func emitCPPDynamicFlatMap(e Expression, args []string, callbackArity ...int) string {
	var out strings.Builder
	element, ok := DynamicArrayInfo(e.Arguments[0].Type)
	var inputExtent uint64
	if !ok {
		inputExtent, element, _ = ArrayInfo(e.Arguments[0].Type)
	}
	parameterCount := arrayCallbackParameterCount(e, callbackArity)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_flatmap_input = %s; const auto kir_flatmap_callback = %s; ", cppType(e.Type), args[0], args[1])
	var call []string
	for i, capture := range args[2:] {
		name := fmt.Sprintf("kir_flatmap_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, capture)
		call = append(call, name)
	}
	call = append(call, "kir_flatmap_value")
	if parameterCount == len(args) {
		call = append(call, "static_cast<std::int64_t>(kir_flatmap_index)")
	}
	fmt.Fprintf(&out, "%s kir_flatmap_result; ", cppType(e.Type))
	_, result, _ := FunctionInfo(e.Arguments[1].Type)
	if inputExtent != 0 {
		chunkExtent, _, _ := ArrayInfo(result)
		// Both fixed extents are constrained to 4096 by KIR validation.
		if chunkExtent != 0 {
			fmt.Fprintf(&out, "kir_flatmap_result.reserve(%d); ", inputExtent*chunkExtent)
		}
	}
	fmt.Fprintf(&out, "for (std::size_t kir_flatmap_index = 0; kir_flatmap_index < kir_flatmap_input.size(); ++kir_flatmap_index) { const %s kir_flatmap_value = kir_flatmap_input[kir_flatmap_index]; ", cppType(element))
	emitCPPFlatMapChunk(&out, "kir_flatmap", "kir_flatmap_callback("+strings.Join(call, ", ")+")", result == e.Type)
	out.WriteString("} return kir_flatmap_result; }())")
	return out.String()
}
