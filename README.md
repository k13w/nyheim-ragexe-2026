# Nyheim: cliente Ragexe 2026-10-19

Pesquisa para trocar o cliente do Nyheim do **Ragexe 2025-07-16** (o atual) para o **Ragexe 2026-10-19**
(`Ragexe_102126_1792401141_ship_native.exe`, build "10-21-26 unpacked with native data.grf loader" do CrazyBebop).

Este repositório guarda o que foi descoberto, as correções que fazem o exe novo abrir e logar no servidor do
Nyheim, as ferramentas usadas e como repetir o teste. Ele **não** tem o exe, GRFs nem arquivos da Gravity:
esses ficam só na máquina.

## Estado (2026-12-18)

| Etapa | Estado |
|---|---|
| Abrir o exe 2026 | ✅ abre e lê arquivos soltos de `data\`. O original só carrega o `data.grf`; com `tools/patch` ele lê o `DATA.ini` |
| Erros de Lua na abertura | ✅ 3 corrigidos (capas, monster_size_effect, dirigível) |
| Ligar no servidor de login local | ✅ com `data\clientinfo.xml` solto |
| Login | ✅ o servidor aceita a conta (pacote `0x0064`, senha em texto) |
| Lista de servidores | ✅ mostra "Nyheim" |
| Entrar no servidor de personagens | ✅ testado no jogo: conecta na 6121, mostra a seleção e cria personagem |
| Entrar no mapa | ✅ testado no jogo: entra em `new_1-1` com NPC, status, itens iniciais e chat |
| Pacotes do mapa (andar, NPC, loja, skill, armazém...) | ⚠️ sem conferência sistemática; o servidor fala PACKETVER 20211103 |
| Patches WARP | ⚠️ 27 de 47 aplicam, 20 falham (lista abaixo) |
| 57 patches do `nyheim-patcher` | ⚠️ portados: GRFsFromIni, IgnorePalErr, os 9 caminhos de Lua em `SystemEN`, CustomFontName, AlwaysAscii e Zoom. Os outros entram conforme forem pedidos |
| Crash intermitente | ✅ causa achada e corrigida em `tools/patch` (veja "O crash") |

## Como rodar o teste

### 1. Pasta de cliente separada

Não use o cliente de verdade. A pasta de teste foi feita com hardlinks (sem copiar os GRFs):

```bash
cp -al nyheim/nyheim teste-2026          # hardlinks: não ocupa espaço
cd teste-2026
# arquivos que o cliente escreve ou que vamos trocar: quebrar o link antes de mexer
for f in DATA.ini RagnarokKR.ini Patch.inf patcher.toml; do cp "$f" "$f.tmp" && rm "$f" && mv "$f.tmp" "$f"; done
rm -f launcher.exe                       # o launcher atualizaria a pasta
cd ../nyheim-ragexe-2026/tools/patch
go run . ../../../ragexe/Ragexe_102126_1792401141_ship_native.exe ../../../teste-2026/nyheim2026.exe
```

O `ragexe2026.exe` antigo (original com a porta trocada à mão) tem o crash: use o `nyheim2026.exe`.

**Atenção:** antes de trocar qualquer arquivo em `System\` ou `data\` da pasta de teste, apague o arquivo
(`rm`) e crie de novo. Escrever por cima de um hardlink altera o cliente original também.

### 2. Correções de dados (pasta `client-fixes/`)

| Arquivo no cliente | De onde vem | Por quê |
|---|---|---|
| `data\msgstringtable.csv` | `go run . <entrada.csv> <saída.csv>` em `tools/msgstring` | o exe 2026 procura as mensagens pelo nome e usa 93 que a tabela de 2025 não tem; sem elas aparece "NO MSG" (o balão do item é a `MSI_EA2_STR`) |
| `data\clientinfo.xml` | `client-fixes/data/clientinfo.xml` | o `data.grf` coreano traz um `clientinfo.xml` vazio (`<no_free_server>`) e o exe 2026 lê esse antes do nosso; solto em `data\` ele ganha |
| `data\luafiles514\lua files\datainfo\spriterobename_f.lub` | `client-fixes/data/spriterobename_f.lua` (texto; renomeie para `.lub`) | o exe 2026 chama `ReqRobSprTopId()`, `IsSideLayer()` e, com o LooseFileWrite, `SaveRobeTopLayer()`, que não existem no Lua de 2025 → erro "attempt to call a nil value" |
| `System\monster_size_effect_new.lub` | gerado com `tools/luawrap` + `pro_mse.lua` | o `AddEffect` do exe 2026 pede 4 argumentos (número, número, booleano, decimal); o arquivo de 2025 passa 2 → "3rd argment is must boolean" e depois "ChampionMonster file Init" (fatal) |
| `System\PrivateAirplane_true.lub` | `client-fixes/System/PrivateAirplane_true.lua` (texto; renomeie para `.lub`) | desliga o dirigível particular: o arquivo de 2024 adaptado ao `InsertEndableMap(nome, tabela)` novo mostrava aviso de erro. (A queda atribuída a ele era outra: veja "O crash")  |

Gerar o `monster_size_effect_new.lub` (embrulha o bytecode original num Lua de texto, sem mudar os dados):

```bash
cd tools/luawrap && go build -o luawrap.exe .
./luawrap.exe <cliente>/System/monster_size_effect_new.lub pro_mse.lua out_mse.lub
rm <teste>/System/monster_size_effect_new.lub && cp out_mse.lub <teste>/System/monster_size_effect_new.lub
```

### 3. Servidor local

Do `nyheim-server` (branch `dev`), sem banco (contas em memória, somem ao fechar):

```bash
go build -o server.exe ./cmd/server
./server.exe -rathena ./data -log-web ""
# login 127.0.0.1:6900, char 127.0.0.1:6121, map 127.0.0.1:5121
```

### 4. Abrir e logar

Abra `nyheim2026.exe` **sem argumentos**. Ordem das telas:

1. Tela de classificação etária coreana ("Do you agree?") → 확인 (OK).
2. Login: o tipo de conta só mostra "Integrated Account", mas funciona. O cliente pede
   pelo menos 6 caracteres, então `test`/`test` não entra: crie a conta com ID `teste01_M` (ou `_F`) e senha `teste01`; depois
   o ID é só `teste01`.
3. Lista de servidores → "Nyheim" → OK. Use o botão com o mouse: Enter fecha o jogo.
4. Seleção de personagem → criar → Game Start → mapa.

`scripts/login.ps1` está desatualizado (espera o aviso do dirigível e usa coordenadas da janela maximizada). Ele fazia isso sozinho (clica e digita na tela; o jogo tem de estar na frente e ninguém pode usar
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
  (eles vêm da janela de login, que fica vazia). Resolvido pelo patch SSOLogin.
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

## Histórico: por que não entrava no servidor de personagens (resolvido)

- Com os 128 bytes de texto da lista (`0x0AC4`) zerados: ao escolher "Nyheim" → **"Failed to Connect to Server"**.
- Com `127.0.0.1` nesses 128 bytes (teste local): ficava em **"Please wait..."**, porque o loader conectava na porta fixa
  43121, onde nada escuta.
- Com a porta corrigida para 6121: **"Failed to Connect to Server"** sem nem tentar conectar.
- Detalhes, endereços e próximos passos: seção "Conexão com o servidor de personagens", no fim.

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
e aplica **57 patches em Go** (`patches/`), cada um um patch de bytes num endereço fixo com conferência
`was`/`now`. Incluem os derivados do WARP e os próprios do Nyheim: zoom, attendance (janela do Passe de
Temporada), attendancexp, changematerial, bank, organize, turbo, menucursor, vending.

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

## O patcher (`tools/patch`)

```bash
cd tools/patch && go test . && go run . [-force] [-ignore-rsrc] <original.exe> <saida.exe>
```

Só aceita o exe original (SHA-256 `66b3c5eb…`), confere os bytes antes de cada troca e põe o código novo numa seção
`.nyh` (leitura e execução). Os endereços do login antigo, dos
endpoints, do `AddPak` e da paleta vêm de outra pesquisa sobre o mesmo exe (documento não publicado).

| Patch | O que faz |
|---|---|
| SSOLogin | aberto pelo launcher (`-t:<senha> <usuário>`), o primeiro login sai pelo `0x0825` e pula a tela de login; digitado, continua no `0x0064`. Senha recusada volta à tela de login (o original fechava o jogo: `0x018f60e0`). Corrige o parser, que caía com menos de quatro campos (`0x00f66f52`) |
| AirplaneOneArg | aceita o `PrivateAirplane_true.lub` de 2025, que o launcher distribui (`InsertEndableMap` com um argumento, `0x008106a0`) |
| TextStyle, CustomFontName, AlwaysAscii | letra igual à do cliente de 2025. A função que escolhe fonte, altura e charset (`0x00695630`) vai pelo idioma do cliente, que aqui é 0 (coreano); com 1 ela usa Arial, altura +3 e charset 0, e os acentos saem certos (`0x00695637`). Gulim e ASCII como no nyheim (`0x00693364`, `0x00eff344`) |
| Zoom | distância da câmera 720, com ou sem `/zoom` (original: 480 e 400; `0x008013a1`, `0x00f0352d`) |
| MenuWidth | o menu de NPC cresce até a linha mais larga, que era medida com os códigos de cor `^RRGGBB` como se fossem texto; agora eles não contam (`0x009ff997`, `0x009ffe78`). O FixSelectMenuWidthExpansion do WARP só trata linhas que começam com `^RRGGBB[x]` |
| SkipAgree | tira a tela etária coreana (`Do you agree?`): o estado 0 do login passa direto para o 3 (`0x00e90a5a`) |
| UseOldLogin | o login moderno (`0x00e90dbd`) desvia para o antigo (`0x00e9209a`), com a porta do `clientinfo.xml` |
| SelectedServerPort | o connect do loader passa a usar o endpoint recebido (personagens `0x018ebf88`, mapas `0x018ebef0`: `char ip[16]; int porta`), em vez da porta fixa 43121. Aceita nome DNS |
| GRFsFromIni | o exe chamava `AddPak` uma vez só, com `data.grf`. Agora lê `[Data]` 9..0 do `DATA.INI`; a chave 0 ganha |
| LooseFileHeap | corrige o crash (seção abaixo) |
| StorageLoaded | o armazém ficava em `NOW LOADING`: o fim da lista (`0x0b0b`) desliga o aviso, mas a janela do armazém comum só nasce com a contagem (`0x00f2`), que chega depois. Agora a contagem também desliga (`0x00572c44`) |
| SkillBar | a barra de habilidades não aparecia ao entrar: o exe só a abria se já estivesse aberta. Agora abre sempre (`0x00c62358`) e, quando as opções da conta carregam, volta à posição salva (`0x0073beaa`). Mesmo do `FixSkillbarReset` do `nyheim-patcher`; as mensagens `0x24c`/`0x24d` da janela são `0x24d`/`0x24e` aqui |
| LooseFileWrite | o `CFile::Open` (`0x006caec0`) abria tudo só para leitura, então nada do que o jogo salva por ele era gravado: a resolução do `SaveData\OptionInfo.lua` sumia a cada fechamento. Com o modo 0x1001 agora cria o arquivo, como no cliente de 2025 (`0x006caf57`) |
| StartupEsi | corrige o segundo crash da abertura (seção abaixo) |
| IgnorePalErr | sem aviso de paleta ausente |
| CustomLubs | troca o nome nas três funções que abrem Lua (`0x00669a10`, `0x00cd27d0`, `0x00cc9e80`) por uma tabela: os 9 arquivos de `SystemEN` do `nyheim-patcher` |
| `-icon arquivo.ico` | opcional: troca o ícone do programa. O exe 2026 só traz o genérico do Windows; os recursos são regravados numa seção nova, `.nyhres` |
| `-ignore-rsrc` | opcional: as caixas de erro viram `OutputDebugString`. São 108 lugares, então esconde erros reais |

## O crash (heap corruption): resolvido

**Causa:** o loader embutido no exe mistura dois alocadores ao ler arquivos soltos de `data\`. `CFile::Open`
(`0x006cb038`) guarda o arquivo num bloco de `malloc`; `CFile::Close` (`0x006ca7d0` → `0x00cba380`) devolve com
`VirtualFree(MEM_RELEASE)`. Quase sempre o Windows recusa. Quando o bloco cai no começo de um segmento do heap, o
segmento inteiro é liberado em uso, e o jogo cai logo depois em qualquer lugar (Lua, TLS, driver de vídeo, áudio).

**Correção (LooseFileHeap):** `Open` usa `VirtualAlloc`, como o caminho dos GRFs, e `Close` também libera o buffer quando
fecha o arquivo (antes saía sem liberar).

| Medição (2026-12-18) | Antes | Depois |
|---|---|---|
| Sem depurador (`scripts/runs.ps1`, 13-14 s) | 2 quedas em 4 (e 1 em 4 no `ragexe2026.exe`) | 0 em 4 |
| Com `tools/dbg` | 4 quedas em 5 | 0 em 5 |

**Como foi achado:** `dbg -frees` registra cada `NtFreeVirtualMemory`/`NtUnmapViewOfSection`, avisa (`WILD RELEASE`) quando o
endereço não é o começo de uma alocação e, na queda, diz quem liberou o endereço que falhou.

**Descartado:** o dirigível, o `monster_size_effect`, o tamanho do TLS e a falta dos GRFs. O `_tls_index` que o código lê
(`0x018f6a34`) não é o que o diretório TLS manda preencher (`0x01a43bc8`); como o índice do exe é 0 nas medições, não faz
diferença hoje.

## O segundo crash da abertura (StartupEsi): resolvido

**Causa:** numa verificação da abertura que falha, o exe mostrava um aviso e fechava. Neste exe um `jmp` (`0x00f68829`) pula o
aviso, mas depois de `lea esi, [esi+0x138fc]`. O código seguinte ainda usa `esi` como início do bloco TLS e grava 79 KB além do
fim dele, por cima do heap. Dependendo do que está lá, abre bem, cai em 3 s ou fica preso sem janela (e bloqueia a próxima abertura).

**Correção:** o `jnz` em `0x00f6873f` vira `jmp` para o mesmo destino, e o trecho que estraga `esi` não roda.

| Medição (2026-12-18, cópia da pasta do cliente, argumentos do launcher) | Antes | Depois |
|---|---|---|
| Aberturas sem depurador | 2 quedas em 12 | 0 em 24 |
| Com page heap (`NtGlobalFlag` 0x02000000 no PEB) | para em `0x00f68a7c` | 48 s sem acesso inválido |

## Ferramentas novas

- `tools/dbg`: depurador de 32 bits (compile com `GOARCH=386`). `-bp va,va` breakpoints, `-hits N`, `-peek va,va`
  lê dwords a cada breakpoint, `-log arquivo`. Registra exceções com registradores e os endereços do exe na pilha,
  e o texto de `OutputDebugString`. Os breakpoints são re-armados depois de cada acerto (passo único com trap flag).
- `tools/re`: comandos novos `imports` (lê a tabela de imports à mão; o `debug/pe` do Go não lê a do exe 2026),
  `tls` (diretório TLS) e `tlszero` (muda o `SizeOfZeroFill`).
- `scripts/runs.ps1`: abre o cliente N vezes sem depurador (ele só aceita uma instância) e conta as quedas.
- `scripts/soak.ps1`: teste de estabilidade. Roda o jogo N segundos, fecha avisos e diz se caiu.
- `scripts/game.ps1`: agora se recusa a clicar ou digitar se o jogo não estiver na frente.

## Conexão com o servidor de personagens (histórico)

O `tools/patch` (SelectedServerPort) substitui a troca manual de bytes descrita aqui. Testado no jogo em 2026-12-18: conecta na 6121 e
depois no mapa, na 5121.

### A porta fixa 43121 (achada e corrigida no exe de teste)

O loader do CrazyBebop tem sua própria função de conexão, `0x00406d40(modo)`:

| Endereço | O que faz |
|---|---|
| `0x00406d9b`..`0x00406de6` | cria o socket e liga o modo não bloqueante (`ioctlsocket FIONBIO`) |
| `0x00406df2` | modo 2 (map server): se `[0x18ebf00]` (porta) não for 0, usa `inet_addr(0x18ebef0)` e `htons([0x18ebf00])` |
| `0x00407060` | outros modos: IP e porta do `data\clientinfo.xml` |
| `0x00406e5b` | se o clientinfo falhar: porta `0x94a7` = **42900** (bytes de rede `a7 94`) |
| `0x00406e6e` | **modo 0 (servidor de personagens): `mov word [ebx+0xa], 0x71a8`, ou seja, porta fixa 43121** (bytes `a8 71`) |
| `0x00406e85` | `connect` |

Ou seja, no modo 0 o loader ignora o IP e a porta que o servidor mandou na lista (`0x0AC4`): conecta no **IP do
clientinfo** e na **porta 43121**. O Nyheim usa 6121.

Quem chama `0x00406d40`:

| Chamada | Modo | Quando |
|---|---|---|
| `0x00e920a3` | 1 | login (confirmado no depurador: conecta em 127.0.0.1:6900) |
| `0x00e90dc6` | 0 | servidor de personagens |
| `0x00e33440` (thunk `0x00e33430`, chamado de `0x00403a53`) | 2 se o endereço for `0x018ebef0`, senão 0 | map server |

**Correção no exe de teste:** os 2 bytes da porta no offset do arquivo **25714** (`0x6472`, dentro da instrução em
`0x00406e6e`, que começa no offset 25710) trocados de `a8 71` para `17 e9` (porta 6121):

```bash
printf '\x17\xe9' | dd of=ragexe2026.exe bs=1 seek=25714 conv=notrunc
```

Alternativa sem mexer no exe: o servidor de personagens escutar também na 43121.

### Depois da correção: "Failed to Connect to Server" sem tentar conectar

Com a porta 6121, ao escolher "Nyheim" aparece **"Failed to Connect to Server"** na hora (antes ficava em
"Please wait..."). No depurador, `0x00406d40` só roda uma vez, no login: o cliente **nem chama** o connect do
servidor de personagens. Então alguma checagem anterior falha. Breakpoints usados que **não** foram atingidos:
`0x00e928eb`/`0x00e928ff` (outro estado que chama o connect por vtable) e o `connect` em `0x00406e85` na segunda vez.

Ramos de erro conhecidos que mostram a mensagem `0x25f` com o texto em `0x01267364`: `0x00e92afd` (falha de
`0x00e928ff`), `0x00e9128c` (falha do modo 0, `0x00e90dd3`), `0x00e9281f` (falha do login).

Próximos passos:
1. Breakpoints em `0x00e90dbd` (entrada do modo 0), `0x00e9128c`, `0x00e92afd` e `0x00e9281f` para ver qual ramo
   mostra o erro. (`0x00cd5a90` não serve: é uma função genérica chamada o tempo todo.)
2. Comparar o pacote `0x0AC4` que o servidor manda com o que o exe 2026 espera (ele copia a entrada escolhida para
   `0x018ebf88` com `rep movsd` em `0x00e9a26e`).

### Imports ws2_32 (IAT)

connect `011fe924`, inet_addr `011fe914`, getaddrinfo `011fe8ec`, gethostbyname `011fe918`, socket `011fe8fc`,
ioctlsocket `011fe928`, htons `011fe92c`, closesocket `011fe920`. Os thunks ficam em `0x00f6a040` e não têm chamada
direta.

### Outro detalhe do login

Na lista de servidores, **Enter fecha o jogo** em vez de escolher o servidor (e na saída o exe ainda cai com
`0xC0000409`, um `_invalid_parameter` num destrutor em `0x0050717b`). Use o botão 확인 (OK) com o mouse.
