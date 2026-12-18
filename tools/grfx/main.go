package main

// Lists and extracts entries of a GRF 0x200 whose name contains a filter.
import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	f, _ := os.Open(os.Args[1])
	defer f.Close()
	h := make([]byte, 46)
	f.ReadAt(h, 0)
	le := binary.LittleEndian
	tableOff := int64(le.Uint32(h[30:])) + 46
	seed, raw := le.Uint32(h[34:]), le.Uint32(h[38:])
	n := int(raw - seed - 7)
	fmt.Printf("version %#x files %d\n", le.Uint32(h[42:]), n)
	th := make([]byte, 8)
	f.ReadAt(th, tableOff)
	csize := le.Uint32(th[0:])
	ct := make([]byte, csize)
	f.ReadAt(ct, tableOff+8)
	zr, err := zlib.NewReader(bytes.NewReader(ct))
	if err != nil {
		panic(err)
	}
	t, _ := io.ReadAll(zr)
	p := 0
	for i := 0; i < n && p < len(t); i++ {
		e := bytes.IndexByte(t[p:], 0)
		name := string(t[p : p+e])
		p += e + 1
		cs, al, rs, fl, off := le.Uint32(t[p:]), le.Uint32(t[p+4:]), le.Uint32(t[p+8:]), t[p+12], le.Uint32(t[p+13:])
		p += 17
		if !strings.Contains(strings.ToLower(name), os.Args[2]) {
			continue
		}
		fmt.Printf("%s comp=%d real=%d flags=%d\n", name, cs, rs, fl)
		if len(os.Args) > 3 && fl == 1 {
			b := make([]byte, al)
			f.ReadAt(b, int64(off)+46)
			r, err := zlib.NewReader(bytes.NewReader(b))
			if err != nil {
				fmt.Println(" ", err)
				continue
			}
			d, _ := io.ReadAll(r)
			base := name[strings.LastIndexByte(name, '\\')+1:]
			os.WriteFile(os.Args[3]+"/"+base, d, 0o644)
		}
	}
}
