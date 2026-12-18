package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

func main() {
	b, _ := os.ReadFile(os.Args[1])
	n := int(binary.LittleEndian.Uint16(b[4:]))
	off := 8
	for i := 0; i < n; i++ {
		name := string(bytes.TrimRight(b[off:off+12], "\x00"))
		xs := int(binary.LittleEndian.Uint16(b[off+12:]))
		l := int(binary.LittleEndian.Uint32(b[off+16:]))
		if name == "main_office" {
			r, _ := zlib.NewReader(bytes.NewReader(b[off+20 : off+20+l]))
			c, _ := io.ReadAll(r)
			fmt.Print("    ")
			for x := 72; x <= 117; x++ {
				fmt.Print(x % 10)
			}
			fmt.Println()
			for y := 312; y >= 266; y-- {
				fmt.Printf("%3d ", y)
				for x := 72; x <= 117; x++ {
					g := c[x+y*xs]
					ch := "#"
					if g != 1 && g != 5 {
						ch = "."
					}
					fmt.Print(ch)
				}
				fmt.Println()
			}
		}
		off += 20 + l
	}
}
