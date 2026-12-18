# Nyheim: cliente Ragexe 2026-10-19

Pesquisa para trocar o cliente do Nyheim do **Ragexe 2025-07-16** (o atual) para o **Ragexe 2026-10-19**
(`Ragexe_102126_1792401141_ship_native.exe`, build "10-21-26 unpacked with native data.grf loader" do CrazyBebop).

Este repositório guarda o que foi descoberto, as correções que fazem o exe novo abrir e logar no servidor do
Nyheim, as ferramentas usadas e como repetir o teste. Ele **não** tem o exe, GRFs nem arquivos da Gravity:
esses ficam só na máquina.

## Estado (2026-12-18)

| Etapa | Estado |
|---|---|
| Abrir o exe 2026 | ✅ abre, lê os GRFs do `DATA.ini` e arquivos soltos de `data\` |
| Erros de Lua na abertura | ✅ 3 corrigidos (capas, monster_size_effect, dirigível) |
| Ligar no servidor de login local | ✅ com `data\clientinfo.xml` solto |
| Login (`test01`/`test01`) | ✅ o servidor aceita a conta (pacote `0x0064`, senha em texto) |
| Lista de servidores | ✅ mostra "Nyheim" |
| Entrar no servidor de personagens | ❌ o cliente não conecta (investigando) |
| Patches WARP | ⚠️ 27 de 47 aplicam, 20 falham (lista abaixo) |
| 67 patches do `nyheim-patcher` | ❌ não portados (endereços fixos do 2025-07-16) |
| Crash intermitente | ✅ resolvido: era o arquivo do dirigível adaptado (veja "O crash"); 9 de 9 testes, até 120 s, sem crash |

## Como rodar o teste

### 1. Pasta de cliente separada

Não use o cliente de verdade. A pasta de teste foi feita com hardlinks (sem copiar os GRFs):

```bash
cp -al nyheim/nyheim teste-2026          # hardlinks: não ocupa espaço
cd teste-2026
# arquivos que o cliente escreve ou que vamos trocar: quebrar o link antes de mexer
for f in DATA.ini RagnarokKR.ini Patch.inf patcher.toml; do cp "$f" "$f.tmp" && rm "$f" && mv "$f.tmp" "$f"; done
rm -f launcher.exe                       # o launcher atualizaria a pasta
cp ../ragexe/Ragexe_102126_1792401141_ship_native.exe ragexe2026.exe
```

**Atenção:** antes de trocar qualquer arquivo em `System\` ou `data\` da pasta de teste, apague o arquivo
(`rm`) e crie de novo. Escrever por cima de um hardlink altera o cliente original também.

### 2. Correções de dados (pasta `client-fixes/`)

| Arquivo no cliente | De onde vem | Por quê |
|---|---|---|
| `data\clientinfo.xml` | `client-fixes/data/clientinfo.xml` | o `data.grf` coreano traz um `clientinfo.xml` vazio (`<no_free_server>`) e o exe 2026 lê esse antes do nosso; solto em `data\` ele ganha |
| `data\luafiles514\lua files\datainfo\spriterobename_f.lub` | `client-fixes/data/spriterobename_f.lua` (texto; renomeie para `.lub`) | o exe 2026 chama `ReqRobSprTopId()` e `IsSideLayer()`, que não existem no Lua de 2025 → erro "attempt to call a nil value" |
| `System\monster_size_effect_new.lub` | gerado com `tools/luawrap` + `pro_mse.lua` | o `AddEffect` do exe 2026 pede 4 argumentos (número, número, booleano, decimal); o arquivo de 2025 passa 2 → "3rd argment is must boolean" e depois "ChampionMonster file Init" (fatal) |
| `System\PrivateAirplane_true.lub` | `client-fixes/System/PrivateAirplane_true.lua` (texto; renomeie para `.lub`) | desliga o dirigível particular: o arquivo de 2024 adaptado ao `InsertEndableMap(nome, tabela)` novo corrompe o estado Lua e o jogo fecha sozinho (veja "O crash") |

Gerar o `monster_size_effect_new.lub` (embrulha o bytecode original num Lua de texto, sem mudar os dados):

```bash
cd tools/luawrap && go build -o luawrap.exe .
./luawrap.exe <cliente>/System/monster_size_effect_new.lub pro_mse.lua out_mse.lub
rm <teste>/System/monster_size_effect_new.lub && cp out_mse.lub <teste>/System/monster_size_effect_new.lub
```

### 3. Servidor local

Do `nyheim-server` (branch `dev`), sem banco (contas em memória; `test01`/`test01` é GM):

```bash
go build -o server.exe ./cmd/server
./server.exe -rathena ./data -log-web "" -web-addr ""
# login 127.0.0.1:6900, char 127.0.0.1:6121, map 127.0.0.1:5121
```

### 4. Abrir e logar

Abra `ragexe2026.exe` **sem argumentos**. Ordem das telas:

1. Tela de classificação etária coreana ("Do you agree?") → 확인 (OK).
2. Login: o tipo de conta só mostra "Integrated Account", mas funciona; ID `test01`, senha `test01`.
3. Lista de servidores → "Nyheim" → 확인. **Aqui ele trava** (veja "Problema atual").

`scripts/login.ps1` faz isso sozinho (clica e digita na tela; o jogo tem de estar na frente e ninguém pode usar
o PC enquanto roda).

## O que se descobriu no exe 2026

Endereços são do `Ragexe_102126_1792401141_ship_native.exe` (BuildDate 20261019, entry `0x00f6d2c0`).

### Estrutura

- Seções: `.text` 00401000-011fe000, três sem nome, `.edata`, `.idata`, `.tls`, `.rsrc`, **`.SCY`** (03ae0000, executável)
  e **`.gcx`** (03af0000, executável). O diretório de imports aponta para `.SCY` (03ae0ee4); a IAT fica em 011fe000.
  O `debug/pe` do Go não acha os imports.
- Entropia normal (não está criptografado), mas várias strings sumiram ou estão ofuscadas:
  não existem `"america"`, `"DATA.INI"`, `"%d.%d.%d.%d"`; `"ws2_32.dll"` só aparece dentro de `.SCY`.
- O exe guarda strings sensíveis (token, senha, IP) criptografadas na memória e decifra na hora com
  `call 0x5300d0` (padrão `push chave2; push chave1; push 0; push tamanho; push buffer`).
- `data\clientinfo.xml` e `data\sclientinfo.xml` são lidos por um carregador injetado em `0x004075xx` (no começo da
  `.text`), que é o "native data.grf loader" do CrazyBebop.

### Login

- O exe original só tem os pacotes **`0x0C0E`** (login novo) e **`0x0825`** (SSO com token do site Stove/Gate8).
  Escolha em `0x00e92254`: `cmp byte [0x18f3a6a], 0` → `0x0C0E`, senão `0x0825` (`0x00e92517`).
- O CrazyBebop já deixou um caminho forçado para o **`0x0064`** antigo (NOPs em `0x00e920d0`..`0x00e920e9`,
  pacote montado em `0x00e920f1`). É ele que sai hoje, com ID e senha em texto: o servidor já aceita.
- Linha de comando do launcher coreano: `-t:<token> <id> <c> <texto>`
  (parser em `0x00f66ece`; token → `0x18f3845`, ID → `0x18f3a39`, `<c>` → `0x18f3a51`, texto → `0x18f3a52`;
  flag `0x18f3844 = 1`). Com ela o cliente pula a tela de login, **mas** o `0x0064` sai com lixo nos campos
  (eles vêm da janela de login, que fica vazia). Não use o `-t:` com o servidor do Nyheim.
- Exemplo do pacote que o servidor recebeu (login pela janela):
  ```
  64 00 37 00 00 00 74 65 73 74 30 31 00 ... 74 65 73 74 30 31 00 ... 01
  cmd   versão=55   ID "test01" (24)          senha "test01" (24)     clienttype
  ```

### Lua: funções que mudaram

| Gerenciador | Arquivo | Mudança |
|---|---|---|
| capas | `datainfo\spriterobename_f.lub` | novas: `ReqRobSprTopId()`, `IsSideLayer(id)` (chamadas em `0x00f44214`/`0x00f44376`) |
| `ChampionMonsterMgr` | `System\monster_size_effect_new.lub` | `AddEffect(id, efeito, bool, float)` (era `(id, efeito)`), registrado em `0x00cadc0d`; `AddItem` igual; `main()` tem de devolver `(true, texto)` |
| `CPrivateAirplaneMgr` | `System\PrivateAirplane_True.lub` | `InsertEndableMap(nome, {needLevel, needClearQuest, needHaveItem})` (era `(nome)`) |

### Lista de servidores (`0x0AC4`)

- Entrada de 160 bytes igual à de 2025: IP (4), porta (2), nome (20), usuários, tipo, novo, e 128 bytes de texto
  (o rAthena chama de "unknown"; o cliente copia como "%s" junto do IP).
- O cliente copia o servidor escolhido para a estrutura global `0x18ebf88` (`rep movsd` de 0x26 dwords em
  `0x00e9a26e`), igual ao 2025 (`0x15f8320`). O IP vira texto com um `sprintf` de formato ofuscado
  (`call [0x11fe760]`).

## Problema atual: não entra no servidor de personagens

- Com os 128 bytes de texto zerados (servidor atual): ao escolher "Nyheim" → **"Failed to Connect to Server"**, e
  o servidor de personagens não registra conexão.
- Com `127.0.0.1` nesses 128 bytes (teste só local): fica em **"Please wait..."** sem conectar.
- Próximos passos:
  1. Medir se ele tenta conectar (`scripts/watchtcp.ps1` a cada 100 ms) e em qual IP/porta.
  2. Seguir o código depois de `0x00e9a281` até o `connect` (o `ws2_32` é resolvido pela `.SCY`).
  3. Ver se o 2026 quer um pacote de lista diferente (ex. `0x0B60`/`0x0C32`) ou outro formato no campo de texto.

## Patches WARP

WARP0716 só aceita BuildDate 20250716. A cópia de teste aceita 20261019 (`warp/Initializer.qjs.diff`).
Rodando pelo console a mesma lista de 47 patches que gerou o `sakaray.exe`
(`win32/WARP_console.exe -using <caminho absoluto>/warp/Sessao_20261019.yml`): **27 aplicam, 20 falham**.
Log: `warp/console_20261019.log`.

| Patch | Por que falha |
|---|---|
| EnableWho, UseSSOLogin, PlainTextDesc, LoadKrExtSettings, NoHelpMsg | LANGTYPE: string `'america'` não existe |
| GRFsFromIni | DGRF: `'data.grf'` não achado no formato esperado |
| DataFolderFirst | padrão novo (2025+) não achado |
| CallKoreaClientInfo | string de mensagem não achada |
| NoNagle | `'ws2_32.dll'` só existe em `.SCY` |
| CustomWinTitle | `'Ragnarok'` não achado |
| No1and1Arg | `'1rag1'` não achado |
| SkipServiceSelect | `passwordencrypt`/`extendedslot` não achados |
| OpenToServiceSelect | tabela do switch não achada |
| RestoreChatFocus | WINMGR `NUMACCOUNT` não achado |
| FixSkillbarReset | referência ao `GetWindow` não achada |
| IgnorePalErr | string `CPaletteRes` não achada |
| RestoreSongsEffect | código "Borrow" não achado |
| MediumCamAngle | CALL não achado |
| EnableSysMenu | erro de script (TypeError) |
| RestoreIcon | subpastas de `icongrp` faltando |

O exe gerado (`Ragexe_20261019_nyheim_warp.exe`) **não deve ser usado**.

## Patches do Nyheim (`nyheim-patcher`)

O `nyheim.exe` sai do `nyheim-patcher` (`main.go` na raiz): parte de `base/2025-07-16_Ragexe_175220998_clientinfo.exe`
e aplica **67 patches em Go** (`patches/`), cada um um patch de bytes num endereço fixo com conferência
`was`/`now`. Incluem os derivados do WARP e os próprios do Nyheim: zoom, attendance (janela do Passe de
Temporada), attendancexp, changematerial, bank, organize, turbo, menucursor, vending, cashshop.

No exe 2026 todos param no `was` (os bytes não batem) e não gravam nada. Para portar, cada patch tem de ser
reencontrado no exe novo, por padrão de bytes ou pela lógica.

Também o servidor (`nyheim-server`) fala o protocolo PACKETVER 20211103; o cliente 2026 deve mudar pacotes
(o primeiro achado é a lista de servidores acima).

## Ferramentas (`tools/`)

Todas em Go, sem dependências fora `golang.org/x/arch` (só a `re`).

| Ferramenta | Uso |
|---|---|
| `re` | análise do exe: `info` (seções), `str <exe> <texto>`, `s <exe> <va>...` (string num endereço), `sr <exe> <va1> <va2>` (strings num intervalo), `xref <exe> <va>` (quem usa um endereço absoluto), `jmp <exe> <va>` (jumps/calls relativos até um endereço), `call <exe> <va>`, `dis <exe> <va> [n]` (disassembler x86), `find <exe> "8B ?? 0F 84"` (padrão com curinga) |
| `grfx` | lista/extrai arquivos de um GRF 0x200: `go run . <grf> <filtro> [pasta-saída]` |
| `luawrap` | embrulha um `.lub` (bytecode Lua 5.1) num Lua de texto com um prólogo, para adaptar funções sem descompilar |
| `mapcache` | mostra a grade andável de um mapa a partir do `map_cache.dat` do servidor |
| `peinfo` | entry point, data directories e entropia das seções de um PE |

## Scripts (`scripts/`, PowerShell)

| Script | Uso |
|---|---|
| `game.ps1` | traz o jogo para frente e tira print só da janela (`-Action shot -Out x.png`), clica (`click -X -Y`, relativo à janela), digita (`text -Arg`), teclas (`keys -Arg enter,esc`) |
| `wins.ps1` | lista as janelas do processo e o texto das caixas de mensagem; `-Ok` clica no botão delas |
| `login.ps1` | abre o cliente de teste e leva até a lista de servidores |
| `watchtcp.ps1` | lista as conexões TCP do processo a cada 100 ms |
| `shot.ps1` | print de uma janela por `PrintWindow` (não pega DirectX: sai branco) |

O DirectX não aparece em captura de janela: os prints só saem certos com o jogo na frente da tela.

## Referências

- [Ragexe 2026-02-19 (rAthena)](https://rathena.org/board/topic/149264-client-2026-02-19_ragexe/)
- [WARP0219](https://github.com/GodKnowsJhomz/WARP0219)
- [WARP0716 (CrazyBebop)](https://github.com/CrazyBebop/WARP0716)
- [2026-01-07 Ragexe Clientinfo + WARP (rAthena)](https://rathena.org/board/topic/149414-2026-01-07-ragexe-clientinfo-warp/)

## O crash (heap corruption) e como foi achado

**Sintoma:** o jogo fechava sozinho de 6 a 15 segundos depois de abrir, ou alguns minutos depois, com
`STATUS_HEAP_CORRUPTION` (`0xC0000374`), access violation no `ntdll.dll` ou exceção C++ `0xE06D7363`. Acontecia
mesmo sem mexer no jogo.

**Causa:** o `PrivateAirplane_true.lub` de 2024 adaptado para o `InsertEndableMap(nome, tabela)` novo. O exe
aceita a chamada, mas o estado Lua fica corrompido, e a corrupção aparece mais tarde em lugares aleatórios
(dentro da VM Lua em `0x0067d9e4`/`0x00682a25`/`0x006821c0`, ou no `WinMain` em `0x00f68a7c`).

**Correção:** `client-fixes/System/PrivateAirplane_true.lua`. Ele desliga o dirigível particular (recurso do
Renewal): não registra mapas, só define `main()`. O exe exige `main()` devolvendo `(true, texto)`; com um arquivo
vazio aparece `CPrivateAirplaneMgr: attempt to call a nil value`.

**Testes** (`scripts/soak.ps1`, com `tools/dbg`):

| Configuração | Resultado |
|---|---|
| dirigível adaptado + monster_size_effect adaptado | 1 crash em 3 |
| dirigível adaptado + monster_size_effect vazio | 2 crashes em 3 |
| **dirigível desligado** + monster_size_effect adaptado | **0 crashes em 9** (6 × 60 s, 3 × 120 s) |

**Descartado:**
- O TLS estático do exe 2026 é enorme (80.833 bytes, contra 8 no exe 2025), mas aumentar o `SizeOfZeroFill`
  (`re tlszero`) não mudou nada.
- Desligar `main_rune`/`main_runeset_reward` em `System\Rune\runesystem_f.lub` não mudou nada.

**Page heap:** com o page heap do Windows ligado o exe ainda cai dentro da VM Lua de vez em quando, mesmo com o
dirigível desligado. O page heap deixa o jogo bem mais lento e pega leituras fora do bloco que normalmente não
fazem mal; fica anotado, sem efeito visto no uso normal. Ligar e desligar (PowerShell como admin):

```powershell
$k = "HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\ragexe2026.exe"
New-Item $k -Force; New-ItemProperty $k GlobalFlag -PropertyType DWord -Value 0x02000000 -Force; New-ItemProperty $k PageHeapFlags -PropertyType DWord -Value 3 -Force
Remove-Item $k -Recurse -Force   # desligar (não esqueça)
```

## Ferramentas novas

- `tools/dbg`: depurador de 32 bits (compile com `GOARCH=386`). `-bp va,va` breakpoints, `-hits N`, `-peek va,va`
  lê dwords a cada breakpoint, `-log arquivo`. Registra exceções com registradores e os endereços do exe na pilha,
  e o texto de `OutputDebugString`.
- `tools/re`: comandos novos `imports` (lê a tabela de imports à mão; o `debug/pe` do Go não lê a do exe 2026),
  `tls` (diretório TLS) e `tlszero` (muda o `SizeOfZeroFill`).
- `scripts/soak.ps1`: teste de estabilidade. Roda o jogo N segundos, fecha avisos e diz se caiu.
- `scripts/game.ps1`: agora se recusa a clicar ou digitar se o jogo não estiver na frente.

## Conexão com o servidor de personagens (em andamento)

- O loader do CrazyBebop trocou o `Connect` do jogo por um thunk em `0x00e33430`: se o endereço é a estrutura do
  map server (`0x018ebef0`), usa o modo 2; senão, o modo 0. Depois chama `0x00406d40`.
- Em `0x00406d40`: cria o socket e liga o modo não bloqueante (`FIONBIO`). No modo 2 usa `inet_addr(0x18ebef0)` e
  `htons([0x18ebf00])`. Nos outros, usa o endereço e a porta do `clientinfo.xml` (função `0x00407060`; se falhar,
  127.0.0.1). O `connect` fica em `0x00406e85`.
- O servidor de personagens escolhido na lista é copiado para `0x018ebf88` (`rep movsd` em `0x00e9a26e`), e o estado
  de conexão (`0x00e928eb`) chama o connect com ele. Pela leitura do código, o loader ignora essa estrutura e
  conecta de novo no endereço do login. Falta confirmar com breakpoints em `0x406d40` e `0x406e85`.
- Imports ws2_32 (IAT): connect `011fe924`, inet_addr `011fe914`, getaddrinfo `011fe8ec`, gethostbyname `011fe918`,
  socket `011fe8fc`, ioctlsocket `011fe928`, htons `011fe92c`, closesocket `011fe920`.
