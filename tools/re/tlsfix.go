package main

import (
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
)

// tlsZeroFill sets the TLS directory's SizeOfZeroFill in the file, so the loader allocates a bigger block.
func tlsZeroFill(path string, m *img, value uint32) {
	f, err := pe.Open(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	oh := f.OptionalHeader.(*pe.OptionalHeader32)
	o, ok := m.va2off(oh.ImageBase + oh.DataDirectory[9].VirtualAddress)
	f.Close()
	if !ok {
		fmt.Println("TLS directory not mapped")
		return
	}
	old := binary.LittleEndian.Uint32(m.raw[o+16:])
	binary.LittleEndian.PutUint32(m.raw[o+16:], value)
	if err := os.WriteFile(path, m.raw, 0644); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("SizeOfZeroFill at file offset 0x%x: %d -> %d\n", o+16, old, value)
}
