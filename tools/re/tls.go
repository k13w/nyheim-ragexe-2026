package main

import (
	"debug/pe"
	"encoding/binary"
	"fmt"
)

// tls prints the TLS directory: template range, zero fill and the total block size the loader allocates.
func tlsInfo(path string, m *img) {
	f, err := pe.Open(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()
	oh := f.OptionalHeader.(*pe.OptionalHeader32)
	dd := oh.DataDirectory[9]
	fmt.Printf("TLS dir rva %08x size %d\n", dd.VirtualAddress, dd.Size)
	o, ok := m.va2off(oh.ImageBase + dd.VirtualAddress)
	if !ok {
		fmt.Println("not mapped")
		return
	}
	le := binary.LittleEndian
	start, end := le.Uint32(m.raw[o:]), le.Uint32(m.raw[o+4:])
	index, cbs := le.Uint32(m.raw[o+8:]), le.Uint32(m.raw[o+12:])
	zero, ch := le.Uint32(m.raw[o+16:]), le.Uint32(m.raw[o+20:])
	fmt.Printf("raw data %08x-%08x (%d bytes) + zero fill %d = block %d (0x%x)\n", start, end, end-start, zero, end-start+zero, end-start+zero)
	fmt.Printf("index var %08x, callbacks %08x, characteristics %08x\n", index, cbs, ch)
}
