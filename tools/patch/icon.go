package main

import (
	"debug/pe"
	"fmt"
)

const (
	rtIcon      = 3
	rtGroupIcon = 14
	appIcon     = 114 // the only icon group of the 2026 exe: what Explorer shows
	windowIcon  = 119 // what the game window asks for (0xf61360); the 2026 exe does not have it
	appLang     = 1042
)

// resNode is a resource directory entry: a directory (kids) or, at the third level, data.
type resNode struct {
	id   uint32
	name []byte // UTF-16 with its length in front, when the entry has a name
	kids []*resNode
	data []byte
	cp   uint32
}

// readRes reads the directory at offset off of the resources that start at file offset root.
func readRes(o []byte, f *pe.File, root, off uint32, depth int) ([]*resNode, error) {
	var out []*resNode
	p := root + off
	for i, n := uint32(0), uint32(le.Uint16(o[p+12:]))+uint32(le.Uint16(o[p+14:])); i < n; i++ {
		id, sub := le.Uint32(o[p+16+8*i:]), le.Uint32(o[p+20+8*i:])
		e := &resNode{id: id}
		if id>>31 != 0 {
			s := root + id&0x7fffffff
			e.name = o[s : s+2+2*uint32(le.Uint16(o[s:]))]
		}
		switch {
		case sub>>31 != 0 && depth < 2:
			k, err := readRes(o, f, root, sub&0x7fffffff, depth+1)
			if err != nil {
				return nil, err
			}
			e.kids = k
		case sub>>31 == 0 && depth == 2:
			d := root + sub
			at, err := fileOff(f, 0, le.Uint32(o[d:]))
			if err != nil {
				return nil, err
			}
			e.data, e.cp = o[at:at+int(le.Uint32(o[d+4:]))], le.Uint32(o[d+8:])
		default:
			return nil, fmt.Errorf("resource directory with an unexpected depth")
		}
		out = append(out, e)
	}
	return out, nil
}

// writeRes lays the tree out for address rva: directories, then names, data entries and data.
func writeRes(top []*resNode, rva uint32) []byte {
	var dirs, names, leaves []*resNode
	queue := []*resNode{{kids: top}}
	at, size := map[*resNode]uint32{}, uint32(0)
	for len(queue) > 0 {
		d := queue[0]
		queue = queue[1:]
		dirs, at[d] = append(dirs, d), size
		size += 16 + 8*uint32(len(d.kids))
		for _, k := range d.kids {
			if k.name != nil {
				names = append(names, k)
			}
			if k.kids != nil {
				queue = append(queue, k)
			} else {
				leaves = append(leaves, k)
			}
		}
	}
	nameAt := map[*resNode]uint32{}
	for _, n := range names {
		nameAt[n] = size
		size += uint32(len(n.name))
	}
	size = (size + 3) &^ 3
	for _, l := range leaves {
		at[l] = size
		size += 16
	}
	out := make([]byte, size)
	for n, p := range nameAt {
		copy(out[p:], n.name)
	}
	for _, d := range dirs {
		p := at[d]
		for i, k := range d.kids {
			id, sub := k.id, at[k]
			if k.name != nil {
				id = nameAt[k] | 1<<31
				le.PutUint16(out[p+12:], le.Uint16(out[p+12:])+1)
			} else {
				le.PutUint16(out[p+14:], le.Uint16(out[p+14:])+1)
			}
			if k.kids != nil {
				sub |= 1 << 31
			}
			le.PutUint32(out[p+16+8*uint32(i):], id)
			le.PutUint32(out[p+20+8*uint32(i):], sub)
		}
	}
	for _, l := range leaves {
		for len(out)%8 != 0 {
			out = append(out, 0)
		}
		p := at[l]
		le.PutUint32(out[p:], rva+uint32(len(out)))
		le.PutUint32(out[p+4:], uint32(len(l.data)))
		le.PutUint32(out[p+8:], l.cp)
		out = append(out, l.data...)
	}
	return out
}

// withIcon returns the resources of o (for a section at rva) with the pictures of the .ico file as the program's icon.
func withIcon(o []byte, f *pe.File, ico []byte, rva uint32) ([]byte, error) {
	dir := f.OptionalHeader.(*pe.OptionalHeader32).DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_RESOURCE]
	root, err := fileOff(f, 0, dir.VirtualAddress)
	if err != nil {
		return nil, err
	}
	top, err := readRes(o, f, uint32(root), 0, 0)
	if err != nil {
		return nil, err
	}
	if len(ico) < 6 || le.Uint32(ico) != 1<<16 || le.Uint16(ico[4:]) == 0 {
		return nil, fmt.Errorf("not an .ico file")
	}
	n := int(le.Uint16(ico[4:]))
	if len(ico) < 6+16*n {
		return nil, fmt.Errorf(".ico file cut short")
	}
	leaf := func(id uint32, b []byte) *resNode {
		return &resNode{id: id, kids: []*resNode{{id: appLang, data: b}}}
	}
	group, icons := append([]byte{}, ico[:6]...), []*resNode{}
	for i := 0; i < n; i++ {
		e := ico[6+16*i:]
		size, off := uint64(le.Uint32(e[8:])), uint64(le.Uint32(e[12:]))
		if size == 0 || off+size > uint64(len(ico)) {
			return nil, fmt.Errorf(".ico file cut short")
		}
		group = append(append(group, e[:12]...), byte(i+1), byte((i+1)>>8))
		icons = append(icons, leaf(uint32(i+1), ico[off:off+size]))
	}
	for _, t := range top {
		switch {
		case t.name != nil:
		case t.id == rtIcon:
			t.kids, icons = icons, nil
		case t.id == rtGroupIcon:
			t.kids, group = []*resNode{leaf(appIcon, group), leaf(windowIcon, group)}, nil
		}
	}
	if icons != nil || group != nil {
		return nil, fmt.Errorf("the exe has no icon to replace")
	}
	return writeRes(top, rva), nil
}
