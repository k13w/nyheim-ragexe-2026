package main

// edit changes bytes of the original exe. now is written like code.x, so it can jump into the new section.
type edit struct {
	name string
	va   uint32
	was  string
	now  string
}

// Addresses: Ragexe_102126_1792401141_ship_native.exe (BuildDate 20261019).
var edits = []edit{
	// UseOldLogin: the modern login state (0x0ACF, connect mode 0 = port 43121) goes to the old one (0x0064, port of
	// clientinfo.xml), connect included.
	{"UseOldLogin", 0xe90dbd, "e88e5457ff", "e9 !00e9209a"},

	// SelectedServerPort: the loader's connect(this, mode) only knew the map server's endpoint; the char server's
	// one fell into mode 0, which forces port 43121. Now the endpoint pointer goes through.
	{"SelectedServerPort", 0xe33430, "817c2404f0be8e0175046a02eb026a00e8fb385dffc20400",
		"ff742404 e8 !00406d40 c20400 cccccccccccccccccccccccc"}, // push [esp+4]; call connect; ret 4
	{"SelectedServerPort", 0x406df2, "837d08027533", "e9 >endpoint 90"},

	// GRFsFromIni: the only AddPak call of the start-up loads data.grf.
	{"GRFsFromIni", 0xf67f0f, "e8ec1dd5ff", "e8 >grfs"},

	// IgnorePalErr: jnz -> jmp, same target.
	{"IgnorePalErr", 0x8ac252, "0f85aa010000", "90 e9aa010000"},

	// LooseFileHeap: the crash of the first seconds. CFile::Open keeps a loose file (data\\...) in a malloc block, but
	// CFile::Close gives it to VirtualFree(MEM_RELEASE). Windows refuses unless the block is in the first page of a heap
	// segment: then the whole segment goes away, in use. Now Open uses VirtualAlloc, like the GRF path, and Close also
	// releases the buffer when it closes the handle (it returned before).
	{"LooseFileHeap", 0x6cb031, "8d8601000000 50 ff15c0e91f01 83c404", "e8 >filebuf 9090909090909090909090"},
	{"LooseFileHeap", 0x6ca7e9, "5ec3", "9090"},

	// CustomLubs: the three functions that open Lua files by name, see lubs.
	{"CustomLubs", 0x669a10, "558bec81ec14020000", "e9 >loadfile 90909090"},
	{"CustomLubs", 0xcd27d0, "558bec6aff", "e9 >loadpair"},
	{"CustomLubs", 0xcc9e80, "558bec6aff", "e9 >loadstr"},
}

// ignoreRsrc (off by default, -ignore-rsrc): the shared error box becomes OutputDebugString. 108 places use it, Lua
// errors included, so it hides real problems while porting.
var ignoreRsrc = edit{"IgnoreRsrcErr", 0xca579f, "8b450c0d0000010050683c9a2601",
	"ff7508 ff15 @011fe378 33c0 5d c3 90"}

// lubs: what the exe asks for (lower case, backslashes) -> what it gets. Same nine files as nyheim-patcher.
var lubs = [][2]string{
	{`system\iteminfo_true.lub`, "SystemEN/iteminfo.lua"},
	{`system\achievement_list.lub`, "SystemEN/achievements.lub"},
	{`system\towninfo.lub`, "SystemEN/Towninfo.lub"},
	{`system\tipbox.lua`, "SystemEN/tipbox.lub"}, // tried first
	{`system\tipbox.lub`, "SystemEN/tipbox.lub"},
	{`system\mapinfo_true.lub`, "SystemEN/mapInfo.lub"},
	{`system\ongoingquestinfolist_true`, "SystemEN/OngoingQuests"}, // no extension: the exe adds it
	{`system\ongoingquestinfolist_sakray`, "SystemEN/OngoingQuests"},
	{`system\recommendedquestinfolist_true`, "SystemEN/RecommendedQuests"},
	{`system\recommendedquestinfolist_sakray`, "SystemEN/RecommendedQuests"},
	{`system\questclassificationinfo.lub`, "SystemEN/QuestClassificationInfo.lub"},
	{`system\spopup.lub`, spopup},
}

const spopup = "SystemEN/spopup.lub"

func buildCode(base uint32) (*code, error) {
	c := newCode(base)

	// endpoint: inside connect(this, arg) after the socket is made. ebx = connection (sockaddr_in at +8), arg at
	// [ebp+8] = 0, 1, 2 or the endpoint {char ip[16]; int port}. esi was saved by the function.
	c.label("endpoint")
	c.x(`8b7508
		83fe02         7505     be @018ebef0
		81fe @018ebef0 7408
		81fe @018ebf88 75 ~endpoint_xml
		837e1000       74 ~endpoint_xml
		56             ff15 @011fe914
		83f8ff         7512
		56             ff15 @011fe918
		85c0           74 ~endpoint_xml
		8b400c 8b00 8b00
		89430c         0fb74610 50 ff15 @011fe92c
		6689430a       e9 !00406e68`)
	c.label("endpoint_xml")
	c.x("e9 !00406e2b") // clientinfo.xml, as before
	c.align()

	// filebuf: eax = VirtualAlloc(0, esi+1, commit|reserve, read-write). esi = file size.
	c.label("filebuf")
	c.x("6a04 6800300000 8d4601 50 6a00 ff15 @011fe2c0 c3")
	c.align()

	// grfs: AddPak(this, name) replacement. DATA.INI [Data] 9..0: AddPak puts each file in front, so 0 wins.
	c.label("grfs")
	c.x(`55 8bec 53 56 57
		81ec20010000      8bd9
		68 =kernel32      ff15 @011fe308 85c0 0f84 >grfs_default
		68 =getprofile    50 ff15 @011fe384 85c0 0f84 >grfs_default
		8945f0 c745ec39000000 33f6`)
	c.label("grfs_next")
	c.x(`68 =ini 6804010000 8d85e0feffff 50 68 =empty 8d45ec 50 68 =data ff55f0
		85c0 74 ~grfs_skip
		8d85e0feffff 50 8bcb e8 !00cb9d00 46`)
	c.label("grfs_skip")
	c.x("fe4dec 807dec30 73 ~grfs_next 85f6 75 ~grfs_done")
	c.label("grfs_default")
	c.x("ff7508 8bcb e8 !00cb9d00")
	c.label("grfs_done")
	c.x("8d65f4 5f 5e 5b 5d c20400")
	c.align()

	// Entries of the three Lua loaders: the replaced prologue, with the file name swapped in the argument.
	c.label("loadfile") // (lua_State*, const char*)
	c.x("55 8bec 8b450c e8 >remap 89450c 81ec14020000 e9 !00669a19")
	c.align()
	c.label("loadpair") // this(const char*, ...)
	c.x("55 8bec 8b4508 e8 >remap 894508 6aff e9 !00cd27d5")
	c.align()
	c.label("loadstr") // (lua_State*, const std::string*, bool): only spopup comes through here with a fixed name
	c.x(`55 8bec 8b450c 83781410 7202 8b00
		e8 >remap 3d =spopup 75 ~loadstr_go c7450c =spopup_string`)
	c.label("loadstr_go")
	c.x("6aff e9 !00cc9e85")
	c.align()

	// remap: eax = file name -> eax = the new name, or the same pointer. Keeps every other register.
	c.label("remap")
	c.x("85c0 74 ~remap_ret 53 51 52 56 57 bf =lubs")
	c.label("remap_entry")
	c.x("8b37 85f6 74 ~remap_end 8bd0")
	c.label("remap_char")
	c.x(`8a0a 80f941 7208 80f95a 7703 80c920
		80f92f 7502 b15c
		3a0e 75 ~remap_miss 84c9 74 ~remap_hit 42 46 eb ~remap_char`)
	c.label("remap_miss")
	c.x("83c708 eb ~remap_entry")
	c.label("remap_hit")
	c.x("8b4704")
	c.label("remap_end")
	c.x("5f 5e 5a 59 5b")
	c.label("remap_ret")
	c.x("c3")
	c.align()

	to := map[string]string{spopup: "spopup"}
	c.label("lubs")
	for _, l := range lubs {
		if to[l[1]] == "" {
			to[l[1]] = "to " + l[1]
		}
	}
	for i, l := range lubs {
		c.fix = append(c.fix, fixup{len(c.b), "from " + lubs[i][0], 'a'}, fixup{len(c.b) + 4, to[l[1]], 'a'})
		c.b = append(c.b, make([]byte, 8)...)
	}
	c.b = append(c.b, make([]byte, 8)...)
	c.label("spopup_string") // a std::string: pointer, 12 unused bytes, length, capacity
	c.x("=spopup 000000000000000000000000")
	c.b = append(c.b, byte(len(spopup)), 0, 0, 0, 31, 0, 0, 0)
	done := map[string]bool{}
	for _, l := range lubs {
		c.str("from "+l[0], l[0])
		if !done[l[1]] {
			done[l[1]] = true
			c.str(to[l[1]], l[1])
		}
	}
	c.str("kernel32", "kernel32.dll")
	c.str("getprofile", "GetPrivateProfileStringA")
	c.str("ini", `.\DATA.INI`)
	c.str("data", "Data")
	c.str("empty", "")
	return c, c.link()
}
