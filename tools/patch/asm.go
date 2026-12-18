package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

// code is the content of the new section: machine code and strings, with labels resolved by link.
type code struct {
	base   uint32
	b      []byte
	labels map[string]uint32
	fix    []fixup
}

type fixup struct {
	at    int
	label string
	kind  byte // 'r' rel32, 's' rel8, 'a' absolute
}

func newCode(base uint32) *code { return &code{base: base, labels: map[string]uint32{}} }

func (c *code) va() uint32 { return c.base + uint32(len(c.b)) }

func (c *code) label(n string) {
	if _, dup := c.labels[n]; dup {
		panic("label twice: " + n)
	}
	c.labels[n] = c.va()
}

func (c *code) align() {
	for len(c.b)%16 != 0 {
		c.b = append(c.b, 0xcc)
	}
}

// x appends instructions. Tokens are hex bytes, or:
//
//	=name     absolute address of a label (4 bytes)
//	>name     rel32 to a label
//	~name     rel8 to a label
//	@1234abcd absolute address, given as a normal hex number (4 bytes)
//	!1234abcd rel32 to an address of the exe
func (c *code) x(s string) {
	for _, t := range strings.Fields(s) {
		switch t[0] {
		case '=', '>':
			c.fix = append(c.fix, fixup{len(c.b), t[1:], map[byte]byte{'=': 'a', '>': 'r'}[t[0]]})
			c.b = append(c.b, 0, 0, 0, 0)
		case '~':
			c.fix = append(c.fix, fixup{len(c.b), t[1:], 's'})
			c.b = append(c.b, 0)
		case '@', '!':
			v := hexVA(t[1:])
			if t[0] == '!' {
				v -= c.va() + 4
			}
			c.b = binary.LittleEndian.AppendUint32(c.b, v)
		default:
			c.b = append(c.b, h(t)...)
		}
	}
}

func (c *code) str(name, s string) {
	c.label(name)
	c.b = append(append(c.b, s...), 0)
}

func (c *code) link() error {
	for _, f := range c.fix {
		v, ok := c.labels[f.label]
		if !ok {
			return fmt.Errorf("label %q is not defined", f.label)
		}
		next := c.base + uint32(f.at)
		switch f.kind {
		case 'a':
			binary.LittleEndian.PutUint32(c.b[f.at:], v)
		case 'r':
			binary.LittleEndian.PutUint32(c.b[f.at:], v-next-4)
		case 's':
			d := int32(v - next - 1)
			if d < -128 || d > 127 {
				return fmt.Errorf("label %q is too far for a short jump", f.label)
			}
			c.b[f.at] = byte(d)
		}
	}
	return nil
}

func hexVA(s string) uint32 {
	var v uint32
	if _, err := fmt.Sscanf(s, "%x", &v); err != nil {
		panic(err)
	}
	return v
}

func h(s string) []byte {
	v, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		panic(err)
	}
	return v
}
