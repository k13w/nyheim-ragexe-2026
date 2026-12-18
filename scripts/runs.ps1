# Opens the client N times, one after the other (it allows a single instance), with no debugger, and says whether
# each one was still alive after S seconds. Message boxes are printed and closed. Only closes what it started.
param([int]$N = 4, [int]$S = 14, [string]$Exe = "nyheim2026.exe", [string]$Client = "C:\Users\kiel\Documents\ragnarok\teste-2026")
$bad = 0
for ($i = 1; $i -le $N; $i++) {
	$p = Start-Process (Join-Path $Client $Exe) -WorkingDirectory $Client -PassThru
	$null = $p.Handle # keeps ExitCode readable
	$end = (Get-Date).AddSeconds($S)
	while (-not $p.HasExited -and (Get-Date) -lt $end) {
		Start-Sleep -Milliseconds 700
		$w = & "$PSScriptRoot\wins.ps1" -ProcId $p.Id
		if ($w -match '#32770') { "  dialog: " + (($w | Select-String 'title=|text:') -join ' / '); & "$PSScriptRoot\wins.ps1" -ProcId $p.Id -Ok | Out-Null }
	}
	if ($p.HasExited) { $bad++; "run ${i}: died after {0:n0} s, code 0x{1:x8}" -f ($p.ExitTime - $p.StartTime).TotalSeconds, $p.ExitCode }
	else { "run ${i}: alive, {0:n0} MB" -f ((Get-Process -Id $p.Id).WorkingSet64 / 1MB); Stop-Process -Id $p.Id -Force; $null = $p.WaitForExit(3000) }
}
"$Exe`: $bad of $N died"
