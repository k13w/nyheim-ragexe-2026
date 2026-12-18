// Command dbg is a small Win32 debugger for the 32-bit client: it starts the exe under debug, logs crashes
// (address, registers, module, return addresses into the exe found on the stack), OutputDebugString text, and
// optional breakpoints (-bp va[,va...]) with their registers and first stack arguments.
//
// Build as 386 so the x86 CONTEXT is the native one: GOARCH=386 go build -o dbg.exe .
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	k32                  = windows.NewLazySystemDLL("kernel32.dll")
	pWaitForDebugEvent   = k32.NewProc("WaitForDebugEvent")
	pContinueDebugEvent  = k32.NewProc("ContinueDebugEvent")
	pGetThreadContext    = k32.NewProc("GetThreadContext")
	pSetThreadContext    = k32.NewProc("SetThreadContext")
	pFlushInstructionCch = k32.NewProc("FlushInstructionCache")
)

const (
	dbgContinue     = 0x00010002
	dbgNotHandled   = 0x80010001
	contextFull     = 0x10007
	ctxSize         = 0x2cc
	offEdi, offEsi  = 0x9c, 0xa0
	offEbx, offEdx  = 0xa4, 0xa8
	offEcx, offEax  = 0xac, 0xb0
	offEbp, offEip  = 0xb4, 0xb8
	offEFlags       = 0xc0
	offEsp          = 0xc4
	statusBreak     = 0x80000003
	statusSingle    = 0x80000004
	statusAccessVio = 0xc0000005
)

type debugEvent struct {
	Code uint32
	Pid  uint32
	Tid  uint32
	U    [84]byte
}

type module struct {
	name       string
	base, size uint32
}

type dbg struct {
	proc     windows.Handle
	threads  map[uint32]windows.Handle
	mods     []module
	bps      map[uint32]byte   // va -> original byte
	pending  map[uint32]uint32 // tid -> bp to put back after the single step
	hits     map[uint32]int
	maxHits  int
	sawFirst bool
	log      *os.File
	frees    []memFree
	start    time.Time
}

func (d *dbg) printf(f string, a ...any) {
	s := fmt.Sprintf("[%7.2fs] ", time.Since(d.start).Seconds()) + fmt.Sprintf(f, a...)
	fmt.Print(s)
	if d.log != nil {
		d.log.WriteString(s)
	}
}

func (d *dbg) read(va uint32, n int) []byte {
	b := make([]byte, n)
	var got uintptr
	if windows.ReadProcessMemory(d.proc, uintptr(va), &b[0], uintptr(n), &got) != nil {
		return b[:got]
	}
	return b
}

func (d *dbg) write(va uint32, b []byte) error {
	var put uintptr
	var old uint32
	windows.VirtualProtectEx(d.proc, uintptr(va), uintptr(len(b)), windows.PAGE_EXECUTE_READWRITE, &old)
	err := windows.WriteProcessMemory(d.proc, uintptr(va), &b[0], uintptr(len(b)), &put)
	windows.VirtualProtectEx(d.proc, uintptr(va), uintptr(len(b)), old, &old)
	pFlushInstructionCch.Call(uintptr(d.proc), uintptr(va), uintptr(len(b)))
	return err
}

func (d *dbg) u32(va uint32) uint32 {
	b := d.read(va, 4)
	if len(b) < 4 {
		return 0
	}
	return binary.LittleEndian.Uint32(b)
}

func (d *dbg) cstr(va uint32) string {
	b := d.read(va, 64)
	for i, c := range b {
		if c == 0 {
			b = b[:i]
			break
		}
	}
	for _, c := range b {
		if c < 0x20 || c > 0x7e {
			return ""
		}
	}
	return string(b)
}

func (d *dbg) where(va uint32) string {
	for _, m := range d.mods {
		if va >= m.base && va < m.base+m.size {
			return fmt.Sprintf("%s+0x%x", m.name, va-m.base)
		}
	}
	return "?"
}

func (d *dbg) addModule(base uint32, file windows.Handle) {
	name := "?"
	if file != 0 {
		buf := make([]uint16, 512)
		if n, err := windows.GetFinalPathNameByHandle(file, &buf[0], 512, 0); err == nil {
			name = filepath.Base(windows.UTF16ToString(buf[:n]))
		}
		windows.CloseHandle(file)
	}
	lfanew := d.u32(base + 0x3c)
	size := d.u32(base + lfanew + 0x50)
	d.mods = append(d.mods, module{name, base, size})
	sort.Slice(d.mods, func(i, j int) bool { return d.mods[i].base < d.mods[j].base })
}

func (d *dbg) context(tid uint32) ([]byte, windows.Handle) {
	h := d.threads[tid]
	if h == 0 {
		var err error
		h, err = windows.OpenThread(windows.THREAD_GET_CONTEXT|windows.THREAD_SET_CONTEXT|windows.THREAD_QUERY_INFORMATION, false, tid)
		if err != nil {
			return nil, 0
		}
		d.threads[tid] = h
	}
	ctx := make([]byte, ctxSize+16)
	al := ctx[(16-uintptr(unsafe.Pointer(&ctx[0]))%16)%16:][:ctxSize] // 16-aligned is safe for CONTEXT
	binary.LittleEndian.PutUint32(al, contextFull)
	if r, _, _ := pGetThreadContext.Call(uintptr(h), uintptr(unsafe.Pointer(&al[0]))); r == 0 {
		return nil, h
	}
	return al, h
}

func reg(ctx []byte, off int) uint32 { return binary.LittleEndian.Uint32(ctx[off:]) }

func (d *dbg) dumpRegs(ctx []byte) {
	d.printf("  eax=%08x ebx=%08x ecx=%08x edx=%08x esi=%08x edi=%08x\n", reg(ctx, offEax), reg(ctx, offEbx), reg(ctx, offEcx), reg(ctx, offEdx), reg(ctx, offEsi), reg(ctx, offEdi))
	d.printf("  eip=%08x (%s) esp=%08x ebp=%08x\n", reg(ctx, offEip), d.where(reg(ctx, offEip)), reg(ctx, offEsp), reg(ctx, offEbp))
}

// stackScan prints the values on the stack that point into an executable module (likely return addresses).
func (d *dbg) stackScan(esp uint32, words int) {
	st := d.read(esp, words*4)
	n := 0
	for i := 0; i+4 <= len(st) && n < 24; i += 4 {
		v := binary.LittleEndian.Uint32(st[i:])
		w := d.where(v)
		if w != "?" && !strings.HasPrefix(w, "?") {
			d.printf("    [esp+%03x] %08x %s\n", i, v, w)
			n++
		}
	}
}

func (d *dbg) args(esp uint32) {
	var parts []string
	for i := uint32(0); i < 6; i++ {
		v := d.u32(esp + 4*i)
		s := fmt.Sprintf("%08x", v)
		if str := d.cstr(v); len(str) >= 3 {
			s += fmt.Sprintf("=%q", str)
		}
		parts = append(parts, s)
	}
	d.printf("  stack: [ret] %s\n", strings.Join(parts, " "))
	for i := uint32(1); i < 4; i++ {
		v := d.u32(esp + 4*i)
		if b := d.read(v, 24); len(b) == 24 {
			d.printf("  *arg%d %08x: % x\n", i, v, b)
		}
	}
}

func main() {
	runtime.LockOSThread() // Windows gives the debug events only to the thread that started the process
	bpList := flag.String("bp", "", "breakpoints: hex VAs, comma separated")
	maxHits := flag.Int("hits", 20, "log at most this many hits per breakpoint")
	logPath := flag.String("log", "", "also write the log to this file")
	peekList := flag.String("peek", "", "dwords to print at each breakpoint hit: hex VAs, comma separated")
	frees := flag.Bool("frees", false, "log memory releases; at the first access violation say who released that address, then end")
	dir := flag.String("dir", "", "working directory (default: the exe's)")
	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Println("usage: dbg [-bp va,va] [-log file] exe [args...]")
		os.Exit(2)
	}
	exe, _ := filepath.Abs(flag.Arg(0))
	wd := *dir
	if wd == "" {
		wd = filepath.Dir(exe)
	}
	d := &dbg{threads: map[uint32]windows.Handle{}, bps: map[uint32]byte{}, pending: map[uint32]uint32{}, hits: map[uint32]int{}, maxHits: *maxHits, start: time.Now()}
	if *logPath != "" {
		d.log, _ = os.Create(*logPath)
	}
	cmd := `"` + exe + `"`
	for _, a := range flag.Args()[1:] {
		cmd += " " + a
	}
	var si windows.StartupInfo
	var pi windows.ProcessInformation
	si.Cb = uint32(unsafe.Sizeof(si))
	cl, _ := syscall.UTF16PtrFromString(cmd)
	wdp, _ := syscall.UTF16PtrFromString(wd)
	if err := windows.CreateProcess(nil, cl, nil, nil, false, 0x2 /*DEBUG_ONLY_THIS_PROCESS*/, nil, wdp, &si, &pi); err != nil {
		fmt.Println("CreateProcess:", err)
		os.Exit(1)
	}
	d.printf("started pid %d\n", pi.ProcessId)
	var want []uint32
	for _, s := range strings.Split(*bpList, ",") {
		if s = strings.TrimSpace(s); s != "" {
			v, _ := strconv.ParseUint(strings.TrimPrefix(s, "0x"), 16, 32)
			want = append(want, uint32(v))
		}
	}
	memAPI := map[uint32]string{}
	if *frees {
		for _, n := range []string{"NtFreeVirtualMemory", "NtUnmapViewOfSection", "NtUnmapViewOfSectionEx"} {
			if p := ntdll.NewProc(n); p.Find() == nil {
				memAPI[uint32(p.Addr())] = n
				want = append(want, uint32(p.Addr()))
			}
		}
	}
	var ev debugEvent
	for {
		if r, _, err := pWaitForDebugEvent.Call(uintptr(unsafe.Pointer(&ev)), 0xffffffff); r == 0 {
			d.printf("WaitForDebugEvent failed: %v\n", err)
			break
		}
		status := uint32(dbgContinue)
		u := ev.U[:]
		le := binary.LittleEndian
		switch ev.Code {
		case 3: // CREATE_PROCESS
			d.proc = windows.Handle(le.Uint32(u[4:]))
			d.threads[ev.Tid] = windows.Handle(le.Uint32(u[8:]))
			d.addModule(le.Uint32(u[12:]), windows.Handle(le.Uint32(u[0:])))
		case 2: // CREATE_THREAD
			d.threads[ev.Tid] = windows.Handle(le.Uint32(u[0:]))
		case 4: // EXIT_THREAD
			delete(d.threads, ev.Tid)
		case 6: // LOAD_DLL
			d.addModule(le.Uint32(u[4:]), windows.Handle(le.Uint32(u[0:])))
		case 8: // OUTPUT_DEBUG_STRING
			ptr, n := le.Uint32(u[0:]), le.Uint16(u[6:])
			if n > 0 && n < 2048 {
				s := strings.TrimRight(string(d.read(ptr, int(n))), "\x00\r\n")
				d.printf("debug: %s\n", s)
			}
		case 5: // EXIT_PROCESS
			d.printf("process exited, code 0x%x\n", le.Uint32(u[0:]))
			return
		case 1: // EXCEPTION
			code, addr := le.Uint32(u[0:]), le.Uint32(u[12:])
			first := le.Uint32(u[80:]) != 0
			status = dbgNotHandled
			switch {
			case code == statusBreak && !d.sawFirst:
				d.sawFirst = true
				status = dbgContinue
				for _, va := range want {
					if b := d.read(va, 1); len(b) == 1 {
						d.bps[va] = b[0]
						d.write(va, []byte{0xcc})
					}
				}
				d.printf("loader breakpoint; %d breakpoints set\n", len(d.bps))
			case code == statusBreak && d.bps[addr-0] != 0 || (code == statusBreak && hasKey(d.bps, addr)):
				status = dbgContinue
				ctx, h := d.context(ev.Tid)
				if ctx != nil {
					d.hits[addr]++
					if n := memAPI[addr]; n != "" {
						d.onMem(n, reg(ctx, offEsp), ev.Tid)
					} else if d.hits[addr] <= d.maxHits {
						d.printf("BP %08x (%s) hit %d, tid %d\n", addr, d.where(addr), d.hits[addr], ev.Tid)
						d.dumpRegs(ctx)
						d.args(reg(ctx, offEsp))
						for _, s := range strings.Split(*peekList, ",") {
							if v, err := strconv.ParseUint(strings.TrimSpace(s), 16, 32); err == nil {
								d.printf("  [%08x] = %08x\n", v, d.u32(uint32(v)))
							}
						}
					}
					d.write(addr, []byte{d.bps[addr]})
					binary.LittleEndian.PutUint32(ctx[offEip:], addr)
					binary.LittleEndian.PutUint32(ctx[offEFlags:], reg(ctx, offEFlags)|0x100) // trap flag
					pSetThreadContext.Call(uintptr(h), uintptr(unsafe.Pointer(&ctx[0])))
					d.pending[ev.Tid] = addr
				}
			case code == statusSingle && d.pending[ev.Tid] != 0:
				status = dbgContinue
				d.write(d.pending[ev.Tid], []byte{0xcc})
				delete(d.pending, ev.Tid)
			case first && code != statusAccessVio:
				// other first-chance exceptions (C++ throws, guard pages): let the program handle them quietly
			default:
				ctx, h := d.context(ev.Tid)
				d.printf("EXCEPTION 0x%08x at %08x (%s), first-chance=%v, tid %d\n", code, addr, d.where(addr), first, ev.Tid)
				if code == statusAccessVio {
					d.printf("  access: %s %08x\n", map[uint32]string{0: "read", 1: "write", 8: "execute"}[le.Uint32(u[20:])], le.Uint32(u[24:]))
				}
				if ctx != nil {
					d.dumpRegs(ctx)
					d.tlsState(h)
					d.code(reg(ctx, offEip))
					d.stackScan(reg(ctx, offEsp), 2048)
					if *frees && code == statusAccessVio {
						d.faultInfo(le.Uint32(u[24:]))
						windows.TerminateProcess(d.proc, 1)
					}
				}
			}
		}
		pContinueDebugEvent.Call(uintptr(ev.Pid), uintptr(ev.Tid), uintptr(status))
	}
}

func hasKey(m map[uint32]byte, k uint32) bool { _, ok := m[k]; return ok }

var pNtQueryInformationThread = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtQueryInformationThread")

// tlsState prints the thread's TLS vector and first blocks, and both index variables of the 2026 exe: the one its
// TLS directory names (01a43bc8) and the one its code reads (018f6a34).
func (d *dbg) tlsState(h windows.Handle) {
	var tbi [7]uint32 // THREAD_BASIC_INFORMATION; [1] is the TEB
	if r, _, _ := pNtQueryInformationThread.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&tbi[0])), unsafe.Sizeof(tbi), 0); r != 0 {
		return
	}
	v := d.u32(tbi[1] + 0x2c)
	d.printf("  tls: teb=%08x vector=%08x blocks=%08x %08x %08x %08x; index loader=%x code=%x\n",
		tbi[1], v, d.u32(v), d.u32(v+4), d.u32(v+8), d.u32(v+12), d.u32(0x1a43bc8), d.u32(0x18f6a34))
}

func (d *dbg) code(eip uint32) { d.printf("  code: % x\n", d.read(eip, 16)) }
