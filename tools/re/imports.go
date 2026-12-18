package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// imports walks the import directory at va by hand (debug/pe cannot read this exe's) and prints each IAT slot.
func (m *img) imports(va uint32) {
	const base = 0x400000
	cstr := func(rva uint32) string {
		o, ok := m.va2off(base + rva)
		if !ok {
			return "?"
		}
		e := bytes.IndexByte(m.raw[o:], 0)
		return string(m.raw[o : o+uint32(e)])
	}
	for d := va; ; d += 20 {
		o, ok := m.va2off(d)
		if !ok {
			return
		}
		ilt := binary.LittleEndian.Uint32(m.raw[o:])
		name := binary.LittleEndian.Uint32(m.raw[o+12:])
		iat := binary.LittleEndian.Uint32(m.raw[o+16:])
		if name == 0 && iat == 0 {
			return
		}
		dll := cstr(name)
		if ilt == 0 {
			ilt = iat
		}
		for i := uint32(0); ; i++ {
			to, ok := m.va2off(base + ilt + 4*i)
			if !ok {
				break
			}
			th := binary.LittleEndian.Uint32(m.raw[to:])
			if th == 0 {
				break
			}
			fn := ""
			if th&0x80000000 != 0 {
				fn = fmt.Sprintf("#%d", th&0xffff)
			} else {
				fn = cstr(th + 2)
			}
			fmt.Printf("%08x %s!%s\n", base+iat+4*i, dll, fn)
		}
	}
}
