param(
	[int]$ProcId,
	[string]$Action = "shot",   # shot | keys | click | text
	[string]$Arg = "",
	[int]$X = 0, [int]$Y = 0,    # click position, relative to the window
	[string]$Out = ""
)
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
Add-Type @"
using System;
using System.Runtime.InteropServices;
public class G {
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool EnumWindows(EnumProc cb, IntPtr l);
  [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int cmd);
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint x, uint y, uint d, UIntPtr e);
  [DllImport("user32.dll")] public static extern void keybd_event(byte vk, byte scan, uint f, UIntPtr e);
  [DllImport("user32.dll")] public static extern uint MapVirtualKey(uint code, uint type);
  public delegate bool EnumProc(IntPtr h, IntPtr l);
  public struct RECT { public int L, T, R, B; }
}
"@
$wins = New-Object System.Collections.ArrayList
[G]::EnumWindows({ param($h, $l) $p = 0; [G]::GetWindowThreadProcessId($h, [ref]$p) | Out-Null; if ($p -eq $ProcId -and [G]::IsWindowVisible($h)) { [void]$wins.Add($h) }; $true }, [IntPtr]::Zero) | Out-Null
if ($wins.Count -eq 0) { "no window"; exit 1 }
$best = $null; $area = -1
foreach ($h in $wins) { $r = New-Object G+RECT; [G]::GetWindowRect($h, [ref]$r) | Out-Null; $a = ($r.R-$r.L)*($r.B-$r.T); if ($a -gt $area) { $area = $a; $best = $h } }
# a dialog (small window) wins over the main one when asked
if ($Action -eq "dialog") { $best = ($wins | Sort-Object { $r = New-Object G+RECT; [G]::GetWindowRect($_, [ref]$r) | Out-Null; ($r.R-$r.L)*($r.B-$r.T) } | Where-Object { $r = New-Object G+RECT; [G]::GetWindowRect($_, [ref]$r) | Out-Null; ($r.R-$r.L) -gt 0 } | Select-Object -First 1); $Action = "shot" }
[G]::ShowWindow($best, 9) | Out-Null
[G]::SetForegroundWindow($best) | Out-Null
Start-Sleep -Milliseconds 400
$r = New-Object G+RECT; [G]::GetWindowRect($best, [ref]$r) | Out-Null
if ([G]::GetForegroundWindow() -ne $best) { "game is not in front: nothing sent"; exit 2 }
function Press([byte]$vk) { $sc = [byte][G]::MapVirtualKey($vk, 0); [G]::keybd_event($vk, $sc, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 40; [G]::keybd_event($vk, $sc, 2, [UIntPtr]::Zero); Start-Sleep -Milliseconds 60 }
switch ($Action) {
	"click" {
		[G]::SetCursorPos($r.L + $X, $r.T + $Y) | Out-Null; Start-Sleep -Milliseconds 150
		[G]::mouse_event(2, 0, 0, 0, [UIntPtr]::Zero); Start-Sleep -Milliseconds 60; [G]::mouse_event(4, 0, 0, 0, [UIntPtr]::Zero)
		"clicked $X,$Y"
	}
	"text" {
		foreach ($ch in $Arg.ToCharArray()) {
			$vk = [byte][char]::ToUpper($ch)
			if ($ch -match '[0-9a-zA-Z]') { Press $vk } else { [System.Windows.Forms.SendKeys]::SendWait([string]$ch) }
		}
		"typed $($Arg.Length) chars"
	}
	"keys" {
		foreach ($k in $Arg.Split(',')) {
			switch ($k) { "enter" { Press 0x0D } "tab" { Press 0x09 } "esc" { Press 0x1B } "space" { Press 0x20 } default { Press ([byte]([int]$k)) } }
		}
		"keys $Arg"
	}
}
Start-Sleep -Milliseconds 700
if ($Out -ne "") {
	$w = $r.R - $r.L; $hh = $r.B - $r.T
	$bmp = New-Object System.Drawing.Bitmap $w, $hh
	$g = [System.Drawing.Graphics]::FromImage($bmp)
	$g.CopyFromScreen($r.L, $r.T, 0, 0, $bmp.Size)
	$small = New-Object System.Drawing.Bitmap $bmp, ([int]($w/2)), ([int]($hh/2))
	$small.Save($Out, [System.Drawing.Imaging.ImageFormat]::Png)
	"window $($r.L),$($r.T) ${w}x${hh} -> $Out (half size)"
}
