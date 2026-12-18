package main

import (
	"bytes"
	"debug/pe"
	"os"
	"testing"
)

// The icon is the only resource that changes, and the code is the same with and without it.
func TestIcon(t *testing.T) {
	raw, err := os.ReadFile(original)
	if err != nil {
		t.Skip("original exe not here")
	}
	pic := bytes.Repeat([]byte{7}, 100)
	ico := append([]byte{0, 0, 1, 0, 2, 0, 16, 16, 0, 0, 1, 0, 32, 0, 100, 0, 0, 0, 38, 0, 0, 0, 32, 32, 0, 0, 1, 0, 32, 0, 50, 0, 0, 0, 88, 0, 0, 0}, pic...)
	plain, err := apply(raw, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	a, err := apply(raw, false, ico)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a[0x1000:len(plain)], plain[0x1000:]) {
		t.Fatal("more than the headers and the new section changed")
	}
	read := func(b []byte) []*resNode {
		f, err := pe.NewFile(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		root, err := fileOff(f, 0, f.OptionalHeader.(*pe.OptionalHeader32).DataDirectory[2].VirtualAddress)
		if err != nil {
			t.Fatal(err)
		}
		top, err := readRes(b, f, uint32(root), 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		return top
	}
	var same func(x, y []*resNode) bool
	same = func(x, y []*resNode) bool {
		if len(x) != len(y) {
			return false
		}
		for i := range x {
			if (x[i].name == nil && x[i].id != y[i].id) || !bytes.Equal(x[i].name, y[i].name) || !bytes.Equal(x[i].data, y[i].data) || x[i].cp != y[i].cp || !same(x[i].kids, y[i].kids) {
				return false
			}
		}
		return true
	}
	was, now := read(raw), read(a)
	if len(was) != len(now) {
		t.Fatal("resource types changed")
	}
	for i, n := range now {
		switch {
		case n.name == nil && n.id == rtIcon:
			if len(n.kids) != 2 || !bytes.Equal(n.kids[0].kids[0].data, pic) || len(n.kids[1].kids[0].data) != 50 {
				t.Error("pictures are wrong")
			}
		case n.name == nil && n.id == rtGroupIcon:
			if g := n.kids[0]; len(n.kids) != 2 || g.id != appIcon || n.kids[1].id != windowIcon || !same(g.kids, n.kids[1].kids) || len(g.kids[0].data) != 6+2*14 || g.kids[0].data[18] != 1 || g.kids[0].data[32] != 2 {
				t.Error("group is wrong")
			}
		default:
			if !same(was[i:i+1], now[i:i+1]) {
				t.Errorf("resource type %d changed", n.id)
			}
		}
	}
	for _, bad := range [][]byte{{}, pic, ico[:30], ico[:100]} {
		if _, err := apply(raw, false, bad); err == nil {
			t.Error("a broken .ico was accepted")
		}
	}
}
