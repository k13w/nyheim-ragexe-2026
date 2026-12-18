// re: a small static analysis kit for 32-bit Ragexe files.
//
//	re info <exe>
//	re str <exe> <text>            ASCII text (NUL-terminated match not required) -> VAs
//	re xref <exe> <va hex>         places in executable sections holding the 4-byte VA, with the instruction there
//	re dis <exe> <va hex> [n]      disassemble n instructions (default 30)
//	re find <exe> <hex pattern>    pattern with ?? wildcards -> VAs
//	re call <exe> <va hex>         E8/E9 rel32 calls/jumps to the VA
package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/arch/x86/x86asm"
)

type img struct {
	raw  []byte
	base uint32
	secs []sec
}

type sec struct {
	name       string
	va, vsize  uint32
	off, rsize uint32
	exec       bool
}

func load(p string) *img {
	f, err := pe.Open(p)
	if err != nil {
		panic(err)
	}
	raw, _ := os.ReadFile(p)
	m := &img{raw: raw}
	if oh, ok := f.OptionalHeader.(*pe.OptionalHeader32); ok {
		m.base = oh.ImageBase
	}
	for _, s := range f.Sections {
		m.secs = append(m.secs, sec{s.Name, s.VirtualAddress + m.base, s.VirtualSize, s.Offset, s.Size, s.Characteristics&0x20000000 != 0})
	}
	return m
}

func (m *img) off2va(o uint32) (uint32, bool) {
	for _, s := range m.secs {
		if o >= s.off && o < s.off+s.rsize {
			return s.va + (o - s.off), true
		}
	}
	return 0, false
}

func (m *img) va2off(v uint32) (uint32, bool) {
	for _, s := range m.secs {
		if v >= s.va && v < s.va+s.rsize {
			return s.off + (v - s.va), true
		}
	}
	return 0, false
}

func (m *img) execRanges() [][2]uint32 {
	var r [][2]uint32
	for _, s := range m.secs {
		if s.exec {
			r = append(r, [2]uint32{s.off, s.off + s.rsize})
		}
	}
	return r
}

func hx(s string) uint32 {
	v, err := strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 32)
	if err != nil {
		panic(err)
	}
	return uint32(v)
}

func (m *img) dis(va uint32, n int) {
	o, ok := m.va2off(va)
	if !ok {
		fmt.Println("va not mapped")
		return
	}
	for i := 0; i < n && int(o) < len(m.raw); i++ {
		inst, err := x86asm.Decode(m.raw[o:], 32)
		if err != nil {
			fmt.Printf("%08x  %02x  (bad)\n", va, m.raw[o])
			o++
			va++
			continue
		}
		txt := x86asm.IntelSyntax(inst, uint64(va), nil)
		fmt.Printf("%08x  %-24s %s\n", va, hex.EncodeToString(m.raw[o:o+uint32(inst.Len)]), txt)
		o += uint32(inst.Len)
		va += uint32(inst.Len)
	}
}

// insnAt finds the instruction that contains the byte at off, decoding from up to 15 bytes before.
func (m *img) insnAt(off uint32) (uint32, string) {
	for back := uint32(1); back <= 12; back++ {
		if off < back {
			break
		}
		s := off - back
		inst, err := x86asm.Decode(m.raw[s:], 32)
		if err == nil && s+uint32(inst.Len) > off && s+uint32(inst.Len) >= off+4 {
			va, _ := m.off2va(s)
			return va, x86asm.IntelSyntax(inst, uint64(va), nil)
		}
	}
	return 0, "?"
}

func parsePat(s string) ([]byte, []bool) {
	var b []byte
	var mask []bool
	for _, t := range strings.Fields(s) {
		if t == "??" {
			b, mask = append(b, 0), append(mask, false)
			continue
		}
		v, err := strconv.ParseUint(t, 16, 8)
		if err != nil {
			panic(err)
		}
		b, mask = append(b, byte(v)), append(mask, true)
	}
	return b, mask
}

func main() {
	m := load(os.Args[2])
	switch os.Args[1] {
	case "info":
		fmt.Printf("base %08x\n", m.base)
		for _, s := range m.secs {
			fmt.Printf("%-8q va %08x-%08x off %08x raw %08x exec %v\n", s.name, s.va, s.va+s.vsize, s.off, s.rsize, s.exec)
		}
	case "str":
		pat := []byte(os.Args[3])
		for i := 0; ; {
			j := bytes.Index(m.raw[i:], pat)
			if j < 0 {
				break
			}
			o := uint32(i + j)
			va, _ := m.off2va(o)
			end := bytes.IndexByte(m.raw[o:], 0)
			if end < 0 || end > 80 {
				end = 80
			}
			start := o
			for start > 0 && m.raw[start-1] >= 0x20 && m.raw[start-1] < 0x7f && o-start < 60 {
				start--
			}
			sva, _ := m.off2va(start)
			fmt.Printf("%08x (string starts %08x) %q\n", va, sva, m.raw[start:o+uint32(end)])
			i += j + 1
		}
	case "xref":
		v := hx(os.Args[3])
		var k [4]byte
		binary.LittleEndian.PutUint32(k[:], v)
		for _, r := range m.execRanges() {
			for i := r[0]; i+4 <= r[1]; {
				j := bytes.Index(m.raw[i:r[1]], k[:])
				if j < 0 {
					break
				}
				o := i + uint32(j)
				iva, txt := m.insnAt(o)
				fmt.Printf("%08x  %s\n", iva, txt)
				i = o + 1
			}
		}
	case "dis":
		n := 30
		if len(os.Args) > 4 {
			n, _ = strconv.Atoi(os.Args[4])
		}
		m.dis(hx(os.Args[3]), n)
	case "find":
		pat, mask := parsePat(strings.Join(os.Args[3:], " "))
		cnt := 0
		for i := 0; i+len(pat) <= len(m.raw); i++ {
			ok := true
			for k := range pat {
				if mask[k] && m.raw[i+k] != pat[k] {
					ok = false
					break
				}
			}
			if ok {
				va, _ := m.off2va(uint32(i))
				fmt.Printf("%08x\n", va)
				cnt++
				if cnt > 50 {
					fmt.Println("...")
					return
				}
			}
		}
	case "tlszero":
		v, _ := strconv.ParseUint(os.Args[3], 0, 32)
		tlsZeroFill(os.Args[2], m, uint32(v))
	case "tls":
		tlsInfo(os.Args[2], m)
	case "imports":
		m.imports(hx(os.Args[3]))
	case "sr":
		m.strRange(hx(os.Args[3]), hx(os.Args[4]))
	case "s":
		for _, a := range os.Args[3:] {
			fmt.Println(a, m.strAt(hx(a)))
		}
	case "jmp": // relative jumps and calls (e8/e9/0f 8x/7x/eb) to a target
		t := hx(os.Args[3])
		for _, r := range m.execRanges() {
			for o := r[0]; o+6 <= r[1]; o++ {
				va, _ := m.off2va(o)
				b := m.raw[o]
				switch {
				case b == 0xe8 || b == 0xe9:
					if uint32(int32(va)+5+int32(binary.LittleEndian.Uint32(m.raw[o+1:]))) == t {
						fmt.Printf("%08x  %02x\n", va, b)
					}
				case b == 0x0f && m.raw[o+1] >= 0x80 && m.raw[o+1] <= 0x8f:
					if uint32(int32(va)+6+int32(binary.LittleEndian.Uint32(m.raw[o+2:]))) == t {
						fmt.Printf("%08x  0f %02x\n", va, m.raw[o+1])
					}
				case (b >= 0x70 && b <= 0x7f) || b == 0xeb:
					if uint32(int32(va)+2+int32(int8(m.raw[o+1]))) == t {
						fmt.Printf("%08x  %02x (short)\n", va, b)
					}
				}
			}
		}
	case "call":
		t := hx(os.Args[3])
		for _, r := range m.execRanges() {
			for o := r[0]; o+5 <= r[1]; o++ {
				if m.raw[o] != 0xe8 && m.raw[o] != 0xe9 {
					continue
				}
				va, _ := m.off2va(o)
				rel := int32(binary.LittleEndian.Uint32(m.raw[o+1:]))
				if uint32(int32(va)+5+rel) == t {
					fmt.Printf("%08x  %02x\n", va, m.raw[o])
				}
			}
		}
	}
}
