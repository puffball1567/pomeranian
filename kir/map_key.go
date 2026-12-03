package kir

import (
	"encoding/json"
	"go/token"
	"strings"
)

func mapKeyType(typ Type) bool {
	if name, ok := parameterTypeName(typ); ok {
		return name != "_" && token.IsIdentifier(name)
	}
	return isRuntimeInteger(typ) || typ == TypeBool || typ == TypeString || isNativeEnum(typ)
}

// Split only this storage node. Native enum keys contain a canonical JSON
// descriptor with colons of its own; payload validation retains the caller's
// recursive depth budget instead of starting another MapInfo traversal.
func storageMapShape(typ Type) (Type, Type, bool) {
	body, ok := strings.CutPrefix(string(typ), "map:")
	if !ok {
		return "", "", false
	}
	key, value, split := strings.Cut(body, ":")
	if strings.HasPrefix(body, "parameter:") {
		name, payload, found := strings.Cut(strings.TrimPrefix(body, "parameter:"), ":")
		key, value, split = "parameter:"+name, payload, found
	} else if strings.HasPrefix(body, "cpp-enum:") {
		const prefix = "cpp-enum:"
		decoder := json.NewDecoder(strings.NewReader(body[len(prefix):]))
		var descriptor nativeEnumDescriptor
		if decoder.Decode(&descriptor) != nil {
			return "", "", false
		}
		end := len(prefix) + int(decoder.InputOffset())
		if end >= len(body) || body[end] != ':' {
			return "", "", false
		}
		key, value, split = body[:end], body[end+1:], true
	}
	k, v := Type(key), Type(value)
	return k, v, split && mapKeyType(k)
}
