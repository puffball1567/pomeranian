package nativebuild

import (
	"bytes"
	"debug/elf"
	"encoding/binary"
)

// Header-only artifacts model compiler output validation. They are data, never
// executed as programs; real executables are covered by the native smoke matrix.
func artifact(mode string) []byte {
	if mode == "wrong-format" {
		return []byte("not an executable")
	}
	header := elf.Header64{Type: uint16(elf.ET_EXEC), Machine: uint16(elf.EM_X86_64), Version: 1, Entry: 1, Ehsize: 64}
	copy(header.Ident[:], []byte{0x7f, 'E', 'L', 'F', byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), 1})
	if mode == "wrong-architecture" {
		header.Machine = uint16(elf.EM_AARCH64)
	}
	if mode == "object-file" || mode == "freestanding-atomic" || mode == "freestanding-native-struct" || mode == "freestanding-aggregate-cast" {
		header.Type = uint16(elf.ET_REL)
	}
	var data bytes.Buffer
	binary.Write(&data, binary.LittleEndian, header)
	return data.Bytes()
}
