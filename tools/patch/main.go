// Command patch turns the original Ragexe 2026-10-19 (ship_native) into the Nyheim test client.
//
//	go run . [-force] [-ignore-rsrc] <original.exe> <output.exe>
//
// It accepts only that exact exe (SHA-256), checks the bytes before each change and adds one read/execute section,
// .nyh, with the new code. The original is never written.
package main

import (
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
)

const originalSHA = "66b3c5eb5cd56283a9ba723007e1a50b1d73f95a99155afd42c9d58c817b5597"

var le = binary.LittleEndian

func main() {
	force := flag.Bool("force", false, "replace the output file if it exists")
	rsrc := flag.Bool("ignore-rsrc", false, "also send the client's error boxes to OutputDebugString")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: patch [-force] [-ignore-rsrc] <original.exe> <output.exe>")
		os.Exit(2)
	}
	if err := run(flag.Arg(0), flag.Arg(1), *force, *rsrc); err != nil {
		fmt.Fprintln(os.Stderr, "patch:", err)
		os.Exit(1)
	}
}

func run(in, out string, force, rsrc bool) error {
	raw, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	done, err := apply(raw, rsrc)
	if err != nil {
		return err
	}
	if force {
		// remove first: the test client's files are hardlinks, writing in place would change the other one too
		if err := os.Remove(out); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	f, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	if _, err := f.Write(done); err != nil {
		f.Close()
		return err
	}
	fmt.Printf("%s\nsha256 %x\n", out, sha256.Sum256(done))
	return f.Close()
}

// apply returns the patched copy of raw.
func apply(raw []byte, rsrc bool) ([]byte, error) {
	if s := sha256.Sum256(raw); hex.EncodeToString(s[:]) != originalSHA {
		return nil, fmt.Errorf("not the original Ragexe 2026-10-19 ship_native (sha256 %x)", s)
	}
	f, err := pe.NewFile(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	oh := f.OptionalHeader.(*pe.OptionalHeader32)
	last := f.Sections[len(f.Sections)-1]
	up := func(v, a uint32) uint32 { return (v + a - 1) / a * a }
	rva := up(last.VirtualAddress+max(last.VirtualSize, last.Size), oh.SectionAlignment)
	c, err := buildCode(oh.ImageBase + rva)
	if err != nil {
		return nil, err
	}

	o := bytes.Clone(raw)
	list := edits
	if rsrc {
		list = append(list[:len(list):len(list)], ignoreRsrc)
	}
	for _, e := range list {
		off, err := fileOff(f, oh.ImageBase, e.va)
		if err != nil {
			return nil, err
		}
		was := h(e.was)
		if !bytes.Equal(o[off:off+len(was)], was) {
			return nil, fmt.Errorf("%s: unexpected bytes at 0x%x", e.name, e.va)
		}
		n := newCode(e.va)
		n.labels = c.labels
		n.x(e.now)
		if err := n.link(); err != nil {
			return nil, err
		}
		if len(n.b) != len(was) {
			return nil, fmt.Errorf("%s at 0x%x: %d bytes instead of %d", e.name, e.va, len(n.b), len(was))
		}
		copy(o[off:], n.b)
	}

	// the new section, at the end of the file
	nt := int(le.Uint32(o[0x3c:]))
	opt := nt + 24
	hdr := opt + int(f.SizeOfOptionalHeader) + 40*len(f.Sections)
	if hdr+40 > int(oh.SizeOfHeaders) || !bytes.Equal(o[hdr:hdr+40], make([]byte, 40)) {
		return nil, fmt.Errorf("no room for a section header")
	}
	for len(o)%int(oh.FileAlignment) != 0 {
		o = append(o, 0)
	}
	size := up(uint32(len(c.b)), oh.FileAlignment)
	copy(o[hdr:], ".nyh")
	le.PutUint32(o[hdr+8:], uint32(len(c.b)))
	le.PutUint32(o[hdr+12:], rva)
	le.PutUint32(o[hdr+16:], size)
	le.PutUint32(o[hdr+20:], uint32(len(o)))
	le.PutUint32(o[hdr+36:], 0x60000020) // code, read, execute
	o = append(o, c.b...)
	o = append(o, make([]byte, int(size)-len(c.b))...)
	le.PutUint16(o[nt+6:], uint16(len(f.Sections)+1))
	le.PutUint32(o[opt+56:], up(rva+uint32(len(c.b)), oh.SectionAlignment)) // SizeOfImage
	le.PutUint32(o[opt+64:], checksum(o, opt+64))
	return o, nil
}

func fileOff(f *pe.File, base, va uint32) (int, error) {
	for _, s := range f.Sections {
		if a := base + s.VirtualAddress; va >= a && va < a+s.Size {
			return int(va - a + s.Offset), nil
		}
	}
	return 0, fmt.Errorf("0x%x is not in the file", va)
}

// checksum is the PE checksum of o, whose checksum field is at pos.
func checksum(o []byte, pos int) uint32 {
	var s uint32
	for i := 0; i < len(o); i += 2 {
		if i == pos || i == pos+2 {
			continue
		}
		v := uint32(o[i])
		if i+1 < len(o) {
			v |= uint32(o[i+1]) << 8
		}
		s += v
		s = s&0xffff + s>>16
	}
	return s + uint32(len(o))
}
