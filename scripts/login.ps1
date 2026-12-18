# Starts the 2026 test client and walks it to the server list: airplane warning, age screen, password.
# Coordinates are for the window at 1936x1032 (maximized); at 1024x768 the password box is at 480,582 and the
# server list OK at 592,616. The game window must stay in front: the clicks and keys go to the screen.
param(
	[string]$Client = "C:\Users\kiel\Documents\ragnarok\teste-2026",
	[string]$Exe = "ragexe2026.exe",
	[string]$Password = "test01"
)
$s = Join-Path $PSScriptRoot "wins.ps1"
$g = Join-Path $PSScriptRoot "game.ps1"
$p = Start-Process -FilePath (Join-Path $Client $Exe) -WorkingDirectory $Client -PassThru
"pid $($p.Id)"
for ($i = 0; $i -lt 15; $i++) {
	Start-Sleep -Seconds 2
	if (-not (Get-Process -Id $p.Id -ErrorAction SilentlyContinue)) { "exited"; exit 1 }
	$w = & $s -ProcId $p.Id
	if ($w -match 'Airplane') { & $s -ProcId $p.Id -Ok | Out-Null; "airplane warning closed"; break }
	if ($w -match '#32770') { $w; exit 1 }
}
Start-Sleep -Seconds 7
& $g -ProcId $p.Id -Action click -X 1040 -Y 755 | Out-Null   # age screen OK
Start-Sleep -Seconds 4
& $g -ProcId $p.Id -Action click -X 924 -Y 724 | Out-Null    # password box
& $g -ProcId $p.Id -Action text -Arg $Password | Out-Null
& $g -ProcId $p.Id -Action keys -Arg "enter" | Out-Null
Start-Sleep -Seconds 4
"at server list"
