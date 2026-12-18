# Stability test: runs the client under tools\dbg for N seconds, closes (and prints) any message box, then reports
# whether it is still alive or how it died. Build the debugger first: cd tools\dbg; $env:GOARCH="386"; go build -o dbg.exe .
param([string]$Log, [int]$Seconds = 60, [string]$Bp = "", [string]$Exe = "C:\Users\kiel\Documents\ragnarok\teste-2026\ragexe2026.exe")
$Root = Split-Path $PSScriptRoot -Parent
$a = @("-log", $Log)
if ($Bp) { $a += @("-bp", $Bp) }
$a += $Exe
$d = Start-Process -FilePath "$Root\tools\dbg\dbg.exe" -ArgumentList $a -PassThru -WindowStyle Hidden
$end = (Get-Date).AddSeconds($Seconds)
while ((Get-Date) -lt $end -and -not $d.HasExited) {
	Start-Sleep -Seconds 2
	$g = Get-Process ([IO.Path]::GetFileNameWithoutExtension($Exe)) -ErrorAction SilentlyContinue | Select-Object -First 1
	if ($g) {
		$w = & "$PSScriptRoot\wins.ps1" -ProcId $g.Id
		if ($w -match '#32770') { "dialog: " + (($w | Select-String 'title=|text:') -join ' / '); & "$PSScriptRoot\wins.ps1" -ProcId $g.Id -Ok | Out-Null }
	}
}
if (-not $d.HasExited) { Stop-Process -Id $d.Id -Force; Start-Sleep -Seconds 1; if ($g) { Stop-Process -Id $g.Id -Force -ErrorAction SilentlyContinue }; "alive after $Seconds s" } else { "debugger ended early" }
Get-Content $Log | Select-String "process exited|EXCEPTION 0xc0000005|c0000374" | Select-Object -First 3 | ForEach-Object { "  " + $_.Line.Substring(0, [Math]::Min(110, $_.Line.Length)) }
