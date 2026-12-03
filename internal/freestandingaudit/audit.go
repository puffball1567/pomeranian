// Package freestandingaudit checks one relocatable ELF object produced for a
// freestanding target. It does not establish a whole-program resource bound.
package freestandingaudit

import (
	"debug/elf"
	"fmt"
	"sort"
	"strings"
)

type Report struct {
	Format        string      `json:"format"`
	Machine       string      `json:"machine"`
	EntrySymbol   string      `json:"entrySymbol,omitempty"`
	TextBytes     uint64      `json:"textBytes"`
	ReadOnlyBytes uint64      `json:"readOnlyBytes"`
	DataBytes     uint64      `json:"dataBytes"`
	BSSBytes      uint64      `json:"bssBytes"`
	StackUsage    *StackUsage `json:"stackUsage,omitempty"`
}

// Inspect rejects undefined symbols and writable allocated sections. Machine
// and entry are explicit target contracts; an empty entry only skips the
// exported-entry check, not the dependency or storage checks.
func Inspect(path, machine, entry string) (Report, error) {
	if machine == "" {
		return Report{}, fmt.Errorf("expected ELF machine is required")
	}
	object, err := elf.Open(path)
	if err != nil {
		return Report{}, fmt.Errorf("open ELF object: %w", err)
	}
	defer object.Close()
	if object.Type != elf.ET_REL {
		return Report{}, fmt.Errorf("ELF object type %s is not relocatable", object.Type)
	}
	if object.Machine.String() != machine {
		return Report{}, fmt.Errorf("ELF machine %s does not match %s", object.Machine, machine)
	}
	symbols, err := object.Symbols()
	if err != nil {
		return Report{}, fmt.Errorf("read ELF symbols: %w", err)
	}
	entryDefined := entry == ""
	var undefined []string
	for _, symbol := range symbols {
		if symbol.Section == elf.SHN_UNDEF && symbol.Name != "" {
			undefined = append(undefined, symbol.Name)
		}
		if symbol.Name == entry && symbol.Section != elf.SHN_UNDEF &&
			elf.ST_BIND(symbol.Info) == elf.STB_GLOBAL && elf.ST_TYPE(symbol.Info) == elf.STT_FUNC {
			entryDefined = true
		}
	}
	if !entryDefined {
		return Report{}, fmt.Errorf("global function entry %q is not defined", entry)
	}
	if len(undefined) != 0 {
		sort.Strings(undefined)
		return Report{}, fmt.Errorf("undefined object symbols: %s", strings.Join(undefined, ", "))
	}
	report := Report{Format: "ELF relocatable", Machine: object.Machine.String(), EntrySymbol: entry}
	for _, section := range object.Sections {
		if section.Flags&elf.SHF_ALLOC == 0 {
			continue
		}
		if section.Flags&elf.SHF_WRITE != 0 {
			if section.Type == elf.SHT_NOBITS {
				report.BSSBytes += section.Size
			} else {
				report.DataBytes += section.Size
			}
			continue
		}
		if section.Flags&elf.SHF_EXECINSTR != 0 {
			report.TextBytes += section.Size
		} else {
			report.ReadOnlyBytes += section.Size
		}
	}
	if report.DataBytes != 0 || report.BSSBytes != 0 {
		return Report{}, fmt.Errorf("writable static storage: data=%d bss=%d", report.DataBytes, report.BSSBytes)
	}
	return report, nil
}
