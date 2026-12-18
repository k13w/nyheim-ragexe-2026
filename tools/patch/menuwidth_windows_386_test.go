package main

import (
	"bytes"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

// Runs the menuwidth cave of a patched exe (PATCHED_EXE) with a stand-in for the measure function that returns the
// length of the text it gets: GOARCH=386 PATCHED_EXE=... go test -run MenuWidth .
func TestMenuWidthCave(t *testing.T) {
	path := os.Getenv("PATCHED_EXE")
	if path == "" {
		t.Skip("PATCHED_EXE not set")
	}
	exe, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	head := []byte{0x55, 0x8b, 0xec, 0x81, 0xec, 0x00, 0x04, 0x00, 0x00, 0x56, 0x57, 0x51}
	i := bytes.Index(exe, head)
	if i < 0 {
		t.Fatal("cave not found")
	}
	code := append([]byte{}, exe[i:i+0x80]...)
	call := bytes.Index(code, []byte{0x50, 0xe8}) + 1
	stub := []byte{0x8b, 0x4c, 0x24, 0x04, 0x31, 0xc0, 0x80, 0x3c, 0x08, 0x00, 0x74, 0x03, 0x40, 0xeb, 0xf7, 0xc2, 0x18, 0x00}
	*(*int32)(unsafe.Pointer(&code[call+1])) = int32(0x80 - (call + 5))
	code = append(code, stub...)
	mem, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("VirtualAlloc").Call(0, 4096, 0x3000, 0x40)
	if mem == 0 {
		t.Fatal(err)
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(mem)), 4096), code)
	long := bytes.Repeat([]byte("x"), 3000)
	for _, c := range []struct {
		text string
		want uintptr
	}{
		{"", 0},
		{" - Cidades ^808080[750 z]", uintptr(len(" - Cidades [750 z]"))},
		{"\xdaltimo destino  ^0055FFgl_knt01^000000  ^808080[375 z]", uintptr(len("xltimo destino  gl_knt01  [375 z]"))},
		{"^FF8800Local^000000", 5},
		{"^abcdefx^ABCDEFy", 2},
		{"a^12345", 7},
		{"a^12345Gb", 9},
		{"^", 1},
		{"^^000000b", 2},
		{"50^/b x", 7},
		{string(long), 0x3ff},
	} {
		b := append([]byte(c.text), 0)
		got, _, _ := syscall.SyscallN(mem, uintptr(unsafe.Pointer(&b[0])), 0, 0, 12, 0, 0)
		if got != c.want {
			t.Errorf("%.40q: %d, want %d", c.text, got, c.want)
		}
	}
}
