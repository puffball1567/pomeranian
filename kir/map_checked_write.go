package kir

import (
	"fmt"
	"strings"
)

func mapExchangeResult(table, previous Type) Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "previous", Type: previous}, {Name: "value", Type: table}})
}

func emitCPPMapCheckedWrite(e Expression, args []string) string {
	var out strings.Builder
	result := cppType(e.Type)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", result)
	field := "F1"
	if e.Op == "map-exchange" {
		field = "F2"
		fmt.Fprintf(&out, "%s kir_write_out{false, {}, %s}; ", result, args[0])
	} else {
		fmt.Fprintf(&out, "%s kir_write_out{false, %s}; ", result, args[0])
	}
	keyBorrowed := stageCPPValueInput(&out, e, 1, "kir_write_key", args[1])
	valueBorrowed := stageCPPValueInput(&out, e, 2, "kir_write_value", args[2])
	key := cppMovePrivateValue("kir_write_key", keyBorrowed)
	value := cppMovePrivateValue("kir_write_value", valueBorrowed)
	fmt.Fprintf(&out, "auto& kir_write_table = kir_write_out.%s; ", field)
	switch e.Op {
	case "map-insert-if-absent":
		fmt.Fprintf(&out, "kir_write_out.F0 = kir_write_table.try_emplace(%s, %s).second; ", key, value)
	case "map-replace":
		out.WriteString("const auto kir_write_item = kir_write_table.find(kir_write_key); ")
		fmt.Fprintf(&out, "if (kir_write_item != kir_write_table.end()) { kir_write_item->second = %s; kir_write_out.F0 = true; } ", value)
	case "map-exchange":
		// try_emplace leaves its mapped argument untouched on a hit. That
		// branch transfers the old payload before installing the new one.
		fmt.Fprintf(&out, "const auto kir_write_item = kir_write_table.try_emplace(%s, %s); ", key, value)
		fmt.Fprintf(&out, "if (!kir_write_item.second) { kir_write_out.F1 = std::move(kir_write_item.first->second); kir_write_item.first->second = %s; kir_write_out.F0 = true; } ", value)
	}
	out.WriteString("return kir_write_out; }())")
	return out.String()
}
