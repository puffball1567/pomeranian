package kir

import (
	"encoding/json"
	"go/token"
	"sort"
	"strings"
)

// RecordField describes a structural field, including supported move-only owners.
type RecordField struct {
	Name string `json:"name"`
	Type Type   `json:"type"`
}

// RecordType canonicalizes layout independently of construction order. Aliases
// of the same structural type share its representation; nominal types do not.
func RecordType(fields []RecordField) Type {
	fields = append([]RecordField{}, fields...)
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
	encoded, _ := json.Marshal(fields)
	return Type("record:" + string(encoded))
}

func RecordInfo(typ Type) ([]RecordField, bool) {
	body, ok := strings.CutPrefix(string(typ), "record:")
	if !ok {
		return nil, false
	}
	var fields []RecordField
	if json.Unmarshal([]byte(body), &fields) != nil || RecordType(fields) != typ {
		return nil, false
	}
	for i, field := range fields {
		if !token.IsIdentifier(field.Name) || field.Name == "_" || i > 0 && fields[i-1].Name >= field.Name || !(isOwnedScalar(field.Type) || isOwnedArray(field.Type) || validArrayElementType(field.Type)) {
			return nil, false
		}
	}
	return fields, true
}

func isRecord(typ Type) bool { _, ok := RecordInfo(typ); return ok }

func RecordFieldInfo(typ Type, name string) (int, Type, bool) {
	fields, ok := RecordInfo(typ)
	if ok {
		for i, field := range fields {
			if field.Name == name {
				return i, field.Type, true
			}
		}
	}
	return 0, "", false
}

func recordPath(typ Type, path []string) (string, Type, bool) {
	var target string
	for _, field := range path {
		i, next, ok := RecordFieldInfo(typ, field)
		if !ok {
			return "", "", false
		}
		target += "." + recordSlot(i)
		typ = next
	}
	return target, typ, len(path) != 0
}
