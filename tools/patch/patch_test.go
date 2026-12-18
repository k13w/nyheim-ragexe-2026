package main

import (
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"os"
	"testing"

	"golang.org/x/arch/x86/x86asm"
)

const original = "../../../ragexe/Ragexe_102126_1792401141_ship_native.exe"

// Every instruction of the new code decodes, and every jump or call lands on an instruction or on the exe.
func TestCode(t *testing.T) {
	const base = 0x3af6000
	c, err := buildCode(base)
	if err != nil {
		t.Fatal(err)
	}
	end := c.labels["lubs"]
	starts := map[uint32]bool{}
	var targets [][2]uint32
	for va := uint32(base); va < end; {
		in, err := x86asm.Decode(c.b[va-base:], 32)
		if err != nil {
			t.Fatalf("0x%x: %v", va, err)
		}
		starts[va] = in.Op != x86asm.INT
		next := va + uint32(in.Len)
		if r, ok := in.Args[0].(x86asm.Rel); ok {
			targets = append(targets, [2]uint32{va, next + uint32(r)})
		}
		t.Logf("%08x  %s", va, x86asm.IntelSyntax(in, uint64(va), nil))
		va = next
	}
	for _, g := range targets {
		if g[1] >= base && !starts[g[1]] {
			t.Errorf("0x%x jumps to 0x%x, not an instruction", g[0], g[1])
		}
		if g[1] < base && (g[1] < 0x401000 || g[1] >= 0x11fe000) {
			t.Errorf("0x%x jumps to 0x%x, outside .text", g[0], g[1])
		}
	}
}

func TestApply(t *testing.T) {
	raw, err := os.ReadFile(original)
	if err != nil {
		t.Skip("original exe not here")
	}
	before := sha256.Sum256(raw)
	for _, rsrc := range []bool{false, true} {
		a, err := apply(raw, rsrc, nil)
		if err != nil {
			t.Fatal(err)
		}
		if sha256.Sum256(raw) != before {
			t.Fatal("apply changed its input")
		}
		f, err := pe.NewFile(bytes.NewReader(a))
		if err != nil {
			t.Fatal(err)
		}
		s := f.Section(".nyh")
		if s == nil || int(s.Offset+s.Size) != len(a) {
			t.Fatal(".nyh is wrong")
		}
		// outside the headers, only the declared bytes change
		o, _ := pe.NewFile(bytes.NewReader(raw))
		ok := map[int]bool{}
		for _, e := range append(edits[:len(edits):len(edits)], ignoreRsrc) {
			off, _ := fileOff(o, 0x400000, e.va)
			for i := range h(e.was) {
				ok[off+i] = true
			}
		}
		for i := 0x600; i < len(raw); i++ {
			if raw[i] != a[i] && !ok[i] {
				t.Fatalf("undeclared change at file offset 0x%x", i)
			}
		}
		if _, err := apply(a, rsrc, nil); err == nil {
			t.Error("a patched exe was accepted again")
		}
	}
}
