package kir

import (
	"fmt"
	"strings"
)

// ChannelType is a copyable, automatically shared communication capability.
// Unlike an owner borrow, copying a channel never exposes its protected storage.
func ChannelType(element Type) Type { return Type("channel:" + string(element)) }
func channelElement(t Type) (Type, bool) {
	s, ok := strings.CutPrefix(string(t), "channel:")
	e := Type(s)
	return e, ok && taskData(e)
}
func isChannel(t Type) bool { _, ok := channelElement(t); return ok }
func channelSnapshot(t Type) Type {
	return RecordType([]RecordField{{"ok", TypeBool}, {"value", t}})
}

func validateChannelExpression(e Expression) error {
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("channel operation contains unrelated metadata")
	}
	if e.Op == "channel-nil" {
		if !isChannel(e.Type) || len(e.Arguments) != 0 {
			return fmt.Errorf("channel null requires a copied-data Channel type and no arguments")
		}
		return nil
	}
	if e.Op == "channel-new" {
		if !isChannel(e.Type) || len(e.Arguments) != 1 || e.Arguments[0].Type != TypeI64 {
			return fmt.Errorf("channel creation requires a copied-data channel and int64 capacity")
		}
		return nil
	}
	count := 1
	if e.Op == "channel-send" {
		count = 2
	}
	if len(e.Arguments) != count {
		return fmt.Errorf("channel operation argument count mismatch")
	}
	element, ok := channelElement(e.Arguments[0].Type)
	if !ok {
		return fmt.Errorf("channel operation requires a Channel handle")
	}
	want := TypeBool
	if e.Op == "channel-receive" {
		want = channelSnapshot(element)
	}
	if e.Type != want || count == 2 && e.Arguments[1].Type != element {
		return fmt.Errorf("channel operation payload/result type mismatch")
	}
	return nil
}

func emitCPPChannel(e Expression, args []string) string {
	switch e.Op {
	case "channel-nil":
		return cppType(e.Type) + "{}"
	case "channel-new":
		element, _ := channelElement(e.Type)
		return "kir_channel_new<" + cppType(element) + ">(" + args[0] + ")"
	case "channel-has":
		return "static_cast<bool>(" + args[0] + ")"
	case "channel-send":
		element, _ := channelElement(e.Arguments[0].Type)
		return "kir_channel_send<" + cppType(element) + ">(" + strings.Join(args, ", ") + ")"
	case "channel-close":
		return "kir_channel_close(" + args[0] + ")"
	default:
		return "kir_channel_receive<" + cppType(e.Type) + ">(" + args[0] + ")"
	}
}
