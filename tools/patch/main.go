// Command patch turns the original Ragexe 2026-10-19 (ship_native) into the Nyheim test client.
//
//	go run . [-force] [-ignore-rsrc] [-icon file.ico] <original.exe> <output.exe>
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
	icon := flag.String("icon", "", ".ico file to use as the program's icon")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: patch [-force] [-ignore-rsrc] [-icon file.ico] <original.exe> <output.exe>")
		os.Exit(2)
	}
	if err := run(flag.Arg(0), flag.Arg(1), *force, *rsrc, *icon); err != nil {
		fmt.Fprintln(os.Stderr, "patch:", err)
		os.Exit(1)
	}
}

func run(in, out string, force, rsrc bool, icon string) error {
	raw, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	var ico []byte
	if icon != "" {
		if ico, err = os.ReadFile(icon); err != nil {
			return err
		}
	}
	done, err := apply(raw, rsrc, ico)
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

// apply returns the patched copy of raw, with the program's icon from ico (.ico file) when it is not nil.
func apply(raw []byte, rsrc bool, ico []byte) ([]byte, error) {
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

	// the new sections, at the end of the file
	nt := int(le.Uint32(o[0x3c:]))
	opt := nt + 24
	count := len(f.Sections)
	add := func(name string, b []byte, flags uint32) error {
		hdr := opt + int(f.SizeOfOptionalHeader) + 40*count
		if hdr+40 > int(oh.SizeOfHeaders) || !bytes.Equal(o[hdr:hdr+40], make([]byte, 40)) {
			return fmt.Errorf("no room for a section header")
		}
		for len(o)%int(oh.FileAlignment) != 0 {
			o = append(o, 0)
		}
		size := up(uint32(len(b)), oh.FileAlignment)
		copy(o[hdr:], name)
		le.PutUint32(o[hdr+8:], uint32(len(b)))
		le.PutUint32(o[hdr+12:], rva)
		le.PutUint32(o[hdr+16:], size)
		le.PutUint32(o[hdr+20:], uint32(len(o)))
		le.PutUint32(o[hdr+36:], flags)
		o = append(o, b...)
		o = append(o, make([]byte, int(size)-len(b))...)
		count++
		le.PutUint16(o[nt+6:], uint16(count))
		rva = up(rva+uint32(len(b)), oh.SectionAlignment)
		le.PutUint32(o[opt+56:], rva) // SizeOfImage
		return nil
	}
	if err := add(".nyh", c.b, 0x60000020); err != nil { // code, read, execute
		return nil, err
	}
	if ico != nil {
		res, at := []byte(nil), rva
		if res, err = withIcon(raw, f, ico, at); err != nil {
			return nil, err
		}
		if err := add(".nyhres", res, 0x40000040); err != nil { // data, read
			return nil, err
		}
		le.PutUint32(o[opt+96+8*pe.IMAGE_DIRECTORY_ENTRY_RESOURCE:], at)
		le.PutUint32(o[opt+100+8*pe.IMAGE_DIRECTORY_ENTRY_RESOURCE:], uint32(len(res)))
	}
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
