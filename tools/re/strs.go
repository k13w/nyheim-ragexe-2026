package main

import "fmt"

// strRange prints the printable strings between two addresses.
func (m *img) strRange(a, b uint32) {
	for v := a; v < b; {
		o, ok := m.va2off(v)
		if !ok {
			return
		}
		e := o
		for e < uint32(len(m.raw)) && m.raw[e] >= 0x20 && m.raw[e] < 0x7f {
			e++
		}
		if e-o >= 4 {
			fmt.Printf("%08x %q\n", v, m.raw[o:e])
			v += e - o
		} else {
			v++
		}
	}
}
