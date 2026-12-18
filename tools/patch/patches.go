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

	// SSOLogin: started by the launcher ("-t:<password> <user>") the first login sends 0x0825; typed ones stay on 0x0064.
	// The exe clears its own flag before the login, so ssomark keeps another one in the last byte of the token buffer. It also
	// sets 018f60e0 ("the login window was used"): with 0, a refused password or a logout closes the game; with 1 the
	// exe clears the token and shows the login window.
	{"SSOLogin", 0xe91433, "c60544388f0100", "e8 >ssomark 9090"},
	{"SSOLogin", 0xe920ea, "0f108788010000", "e9 >ssologin 9090"},
	// The parser wants four fields (token, id, c, text) and copies a negative length when only two come.
	{"SSOLogin", 0xf66f52, "8bf889851cf4ffff", "e9 >ssoargs 909090"},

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

	// StorageLoaded: the storage window shows "NOW LOADING" until the list end (0x0b0b) marks it loaded, but for the Kafra storage (type 2)
	// the window is only created by the count (0x00f2), which servers send after the end. The count now marks it too, if still loading.
	{"StorageLoaded", 0x572c44, "8bbd80c5ffff", "e8 >storageloaded 90"},

	// SkillBar: the skill bar (window 0x24) always shows after login, where and as large as it was. The window manager keeps whether
	// it was open (+0x758) and opened it only then; the saved options, read later, did not reach a bar that was already there.
	// Same as FixSkillbarReset in nyheim-patcher; the bar's messages 0x24c and 0x24d are 0x24d and 0x24e here.
	{"SkillBar", 0xc62358, "ffb758070000", "6a01 90909090"},
	{"SkillBar", 0x73beaa, "a2bd628f01", "e8 >skillbar"},

	// LooseFileWrite: CFile::Open(path, len, mode, ...) opened everything read-only, so what asks for mode 0x1001 (write, create) saved
	// nothing: SaveData\OptionInfo.lua lost the resolution at each close. With bit 0 it now creates the file, as the 2025 client does.
	{"LooseFileWrite", 0x6caf57, "6a006880000000", "e9 >openwrite 9090"},

	// StartupEsi: the crash of the first seconds that LooseFileHeap left. A failed start-up check used to show a message and quit; in this exe
	// a jmp (0xf68829) skips the message, but after "lea esi, [esi+0x138fc]", and the code that follows still takes esi for the start
	// of the TLS block: it writes 79 KB past its end, over the heap. Now the check never enters that branch (jnz -> jmp, same target).
	{"StartupEsi", 0xf6873f, "0f85fd000000", "e9 !00f68842 90"},

	// AirplaneOneArg: InsertEndableMap(map) of the 2025 files, as the launcher ships them: an empty table of requirements
	// (needLevel, needClearQuest, needHaveItem) is pushed when the script gives none.
	{"AirplaneOneArg", 0x8106a0, "558bec6aff", "e9 >endable"},

	// MenuWidth: the NPC menu grows to its widest line, which was measured with the ^RRGGBB color codes as text. Same idea as
	// WARP FixSelectMenuWidthExpansion, which only takes lines that start with "^RRGGBB[x]"; here a code counts nowhere.
	{"MenuWidth", 0x9ff997, "e8049d2400", "e8 >menuwidth"},
	{"MenuWidth", 0x9ffe78, "e823982400", "e8 >menuwidth"},

	// SkipAgree: login state 0 opens the Korean age rating box ("Do you agree?"); it now asks for state 3 (login) instead.
	// mov eax, [ebp-0x624] (this); mov dword ptr [eax+0x10], 3; jmp to the end of the state function.
	{"SkipAgree", 0xe90a5a, "6a14b9e8406201e89a14ddff6a008bf86a00", "8b85dcf9ffff c7401003000000 e9 !00e940cd"},

	// TextStyle: the function that picks font, height and charset of a text goes by the client language, 0 (Korean) here;
	// with 1, as in the 2025 client, it picks Arial, height + 3 and charset 0, and the text is converted with 1252.
	// CustomFontName: every CreateFontA asks for Gulim. AlwaysAscii: accents do not switch the charset. Both as in nyheim-patcher.
	{"TextStyle", 0x695637, "8a1da8088a01", "b301 90909090"},
	{"CustomFontName", 0x693364, "ff1528e11f01", "e8 >gulim 90"},
	{"AlwaysAscii", 0xeff344, "7c0b", "9090"},

	// Zoom: camera distance 720 (the exe has 480 with /zoom on, 400 off), in the two places that pick it, on and off.
	{"Zoom", 0x8013a1, "f30f100528692701", "f30f1005 =zoom"},
	{"Zoom", 0x8013b3, "f30f10056c532901", "f30f1005 =zoom"},
	{"Zoom", 0xf0352d, "f30f100d28692701", "f30f100d =zoom"},
	{"Zoom", 0xf03537, "f30f100d6c532901", "f30f100d =zoom"},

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

	c.label("endable") // (lua_State*)
	c.x(`55 8bec ff7508 e8 !00667ef0 59 83f801 75 ~endable_go
		6a00 6a00 ff7508 e8 !00667b50 83c40c`)
	c.label("endable_go")
	c.x("6aff e9 !008106a5")
	c.align()

	c.label("storageloaded") // end of the count handler, edi = storage window: the list-end handler(type 2, flag 0) refreshes and marks it
	c.x("80bf9001000000 75 ~storageloaded_end 6a00 6a02 e8 !005ad9e0")
	c.label("storageloaded_end")
	c.x("8bbd80c5ffff c3") // mov edi, [ebp-0x3a80], replaced by the call
	c.align()

	c.label("skillbar") // the options were read: place (x, y, width, height at 0x1624830) and "active" byte of the skill bar
	c.x(`a2bd628f01 60 9c
		6a24 b9e8406201 e8 !00c71f40 85c0 74 ~skillbar_end
		8bf0
		a130486201 89461c a134486201 894620 a138486201 894614 a13c486201 894618
		6a01 6a24 b9e8406201 e8 !00c76880
		8b06 8bce 6a00 6a00 6a00 6830486201 6a22 6a00 ff9094000000
		8b06 8bce 6a00 6a00 6a00 803dbd628f0100 7407 684d020000 eb05 684e020000 6a06 6a00 ff9094000000`)
	c.label("skillbar_end")
	c.x("9d 61 c3")
	c.align()

	c.label("openwrite") // inside CFile::Open: ebx = this (handle at +8, buffer at +0xc), esi = path, mode at [ebp+0x10]
	c.x("f6451001 75 ~openwrite_yes 6a00 6880000000 e9 !006caf5e")
	c.label("openwrite_yes") // CreateFileA(path, read and write, share read, 0, CREATE_ALWAYS, normal, 0)
	c.x("6a00 6880000000 6a02 6a00 6a01 68000000c0 56 ff15 @011fe354 894308 33c9 894b0c 894b10 894b14 40 74 ~openwrite_end b801000000")
	c.label("openwrite_end")
	c.x("e9 !006cb0a4")
	c.align()

	c.label("menuwidth") // thiscall (text, len, font, height, bold, italic): copies the text without codes and measures that
	c.x("55 8bec 81ec00040000 56 57 51 8b7508 8dbd00fcffff 85f6 74 ~mw_end")
	c.label("mw_next")
	c.x("8d45ff 3bf8 73 ~mw_end 8a06 84c0 74 ~mw_end 3c5e 75 ~mw_copy b901000000")
	c.label("mw_hex") // six hex digits after the ^
	c.x("8a040e 2c30 3c0a 72 ~mw_ok 0c20 2c31 3c06 73 ~mw_caret")
	c.label("mw_ok")
	c.x("41 83f906 76 ~mw_hex 83c607 eb ~mw_next")
	c.label("mw_caret")
	c.x("b05e")
	c.label("mw_copy")
	c.x("8807 46 47 eb ~mw_next")
	c.label("mw_end")
	c.x("c60700 8b0c24 ff751c ff7518 ff7514 ff7510 ff750c 8d8500fcffff 50 e8 !00c496a0 59 5f 5e c9 c21800")
	c.align()

	c.label("gulim") // CreateFontA(14 arguments, the last is the name)
	c.x("c7442438 @012742a0 ff25 @011fe128")
	c.align()

	c.label("ssomark")
	c.x("c605 @018f3844 00 c605 @018f3a38 01 c605 @018f60e0 01 c3")
	c.align()
	c.label("ssologin")
	c.x(`803d @018f3a38 00 74 ~ssologin_old
		c605 @018f3a38 00 e9 !00e92517`)
	c.label("ssologin_old")
	c.x("0f108788010000 e9 !00e920f1")
	c.align()

	// ssoargs: eax = the space after the id (0: none), esi = id. With nothing (or just a space) after the id: copy the id (23 letters), c = '0',
	// empty text, and skip the rest of the parser.
	c.label("ssoargs")
	c.x(`8bf8 89851cf4ffff 85c0 74 ~ssoargs_short
		80780100 74 ~ssoargs_short 80780200 0f85 !00f66f5a`)
	c.label("ssoargs_short")
	c.x(`33c9 807eff00 74 ~ssoargs_end`)
	c.label("ssoargs_char")
	c.x("8a040e 84c0 74 ~ssoargs_end 3c20 74 ~ssoargs_end 8881 @018f3a39 41 83f917 72 ~ssoargs_char")
	c.label("ssoargs_end")
	c.x(`c681 @018f3a39 00 c605 @018f3a51 30
		8bbd64ffffff 33f6 83c414 e9 !00f66fd0`)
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
	c.label("zoom")
	c.x("00003444")          // 720.0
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
