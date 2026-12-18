param([int]$ProcId, [int]$Seconds = 12)
$seen = @{}
$end = (Get-Date).AddSeconds($Seconds)
while ((Get-Date) -lt $end) {
	Get-NetTCPConnection -OwningProcess $ProcId -ErrorAction SilentlyContinue | ForEach-Object {
		$k = "$($_.LocalPort)->$($_.RemoteAddress):$($_.RemotePort) $($_.State)"
		if (-not $seen.ContainsKey($k)) { $seen[$k] = 1; "$((Get-Date).ToString('HH:mm:ss.fff')) $k" }
	}
	Start-Sleep -Milliseconds 100
}
"done"
