package main

import (
	"bytes"
	"fmt"
)

func (m *img) strAt(va uint32) string {
	o, ok := m.va2off(va)
	if !ok {
		return "?"
	}
	e := bytes.IndexByte(m.raw[o:], 0)
	if e < 0 || e > 200 {
		e = 200
	}
	return fmt.Sprintf("%q", m.raw[o:o+uint32(e)])
}
