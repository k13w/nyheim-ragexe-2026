package main

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// memFree is one call that releases or unmaps memory (-frees).
type memFree struct {
	what       string
	base, size uint32
	typ        uint32
	tid        uint32
	at         float64  // seconds since the start
	stack      []uint32 // values on the stack that point into code
}

const memFreed = 0x10000 // MEM_FREE

var ntdll = windows.NewLazySystemDLL("ntdll.dll")

// onMem logs the call whose entry breakpoint was hit. The region is queried before it goes away.
func (d *dbg) onMem(what string, esp, tid uint32) {
	f := memFree{what: what, tid: tid, at: time.Since(d.start).Seconds()}
	switch what {
	case "NtUnmapViewOfSection", "NtUnmapViewOfSectionEx": // (process, base)
		f.base, f.typ = d.u32(esp+8), 0x8000
	case "NtFreeVirtualMemory": // (process, *base, *size, type)
		f.base, f.size, f.typ = d.u32(d.u32(esp+8)), d.u32(d.u32(esp+12)), d.u32(esp+16)
	}
	if f.size == 0 {
		f.size = d.allocSize(f.base)
	}
	st := d.read(esp, 1024)
	for i := 0; i+4 <= len(st) && len(f.stack) < 14; i += 4 {
		v := uint32(st[i]) | uint32(st[i+1])<<8 | uint32(st[i+2])<<16 | uint32(st[i+3])<<24
		if w := d.where(v); w != "?" {
			f.stack = append(f.stack, v)
		}
	}
	d.frees = append(d.frees, f)
	if f.typ == 0x8000 && f.base&0xffff != 0 { // no allocation starts there: it takes away memory that is not the caller's
		d.printf("WILD RELEASE %s %08x size %x tid %d\n", what, f.base, f.size, tid)
		d.stackScan(esp, 160)
	}
}

// faultInfo says what the faulting address is now and which logged calls released it.
func (d *dbg) faultInfo(addr uint32) {
	var mi windows.MemoryBasicInformation
	windows.VirtualQueryEx(d.proc, uintptr(addr), &mi, unsafe.Sizeof(mi))
	state := map[uint32]string{windows.MEM_COMMIT: "committed", windows.MEM_RESERVE: "reserved", memFreed: "FREE"}[mi.State]
	d.printf("  memory at %08x: %s, %08x-%08x, allocation %08x, protect %x\n", addr, state, mi.BaseAddress, mi.BaseAddress+mi.RegionSize, mi.AllocationBase, mi.Protect)
	for _, f := range d.frees {
		if f.base>>25 == addr>>25 {
			d.printf("  near: %.2fs %s %08x size %x type %x tid %d\n", f.at, f.what, f.base, f.size, f.typ, f.tid)
		}
	}
	for i, f := range d.frees {
		if addr >= f.base && addr-f.base < f.size {
			s := ""
			for _, v := range f.stack {
				s += fmt.Sprintf("\n      %08x %s", v, d.where(v))
			}
			d.printf("  call %d of %d at %.2fs: %s %08x size %x type %x tid %d%s\n", i+1, len(d.frees), f.at, f.what, f.base, f.size, f.typ, f.tid, s)
		}
	}
}

// allocSize is the size of the whole allocation that starts at base.
func (d *dbg) allocSize(base uint32) (n uint32) {
	var mi windows.MemoryBasicInformation
	for a := base; ; a = uint32(mi.BaseAddress + mi.RegionSize) {
		if windows.VirtualQueryEx(d.proc, uintptr(a), &mi, unsafe.Sizeof(mi)) != nil || mi.State == memFreed || uint32(mi.AllocationBase) != base&^0xfff {
			return n
		}
		n += uint32(mi.RegionSize)
	}
}
