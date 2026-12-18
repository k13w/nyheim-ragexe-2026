// Wraps a compiled Lua 5.1 chunk in a text Lua file: a prologue, then the chunk run through loadstring.
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	chunk, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	pro, err := os.ReadFile(os.Args[2])
	if err != nil {
		panic(err)
	}
	var b strings.Builder
	b.Write(pro)
	b.WriteString("\nlocal __chunk = \"")
	for _, c := range chunk {
		switch {
		case c == '"' || c == '\\':
			b.WriteString("\\" + string(c))
		case c >= 0x20 && c < 0x7f:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "\\%03d", c) // always 3 digits, so a following digit is not read into it
		}
	}
	b.WriteString("\"\nlocal __f = assert(loadstring(__chunk))\n__f()\n")
	out := b.String()
	if err := os.WriteFile(os.Args[3], []byte(out), 0644); err != nil {
		panic(err)
	}
}
