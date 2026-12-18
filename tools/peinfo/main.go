package main

import (
	"debug/pe"
	"fmt"
	"math"
	"os"
)

func main() {
	f, _ := pe.Open(os.Args[1])
	oh := f.OptionalHeader.(*pe.OptionalHeader32)
	fmt.Printf("entry %08x\n", oh.AddressOfEntryPoint+oh.ImageBase)
	for i, d := range oh.DataDirectory[:16] {
		if d.Size > 0 {
			fmt.Printf("  dir %2d va %08x size %d\n", i, d.VirtualAddress+oh.ImageBase, d.Size)
		}
	}
	for _, s := range f.Sections {
		b, _ := s.Data()
		var c [256]float64
		for _, x := range b {
			c[x]++
		}
		e := 0.0
		for _, n := range c {
			if n > 0 {
				p := n / float64(len(b))
				e -= p * math.Log2(p)
			}
		}
		fmt.Printf("  %-8q entropy %.2f\n", s.Name, e)
	}
}
