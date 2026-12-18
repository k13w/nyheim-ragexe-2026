param([int]$ProcId, [switch]$Ok)
Add-Type @"
using System; using System.Collections.Generic; using System.Runtime.InteropServices; using System.Text;
public class E5 {
  public delegate bool P(IntPtr h, IntPtr l);
  [DllImport("user32.dll")] static extern bool EnumWindows(P cb, IntPtr l);
  [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr p, P cb, IntPtr l);
  [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h, out uint pid);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] static extern int GetClassName(IntPtr h, StringBuilder s, int n);
  [DllImport("user32.dll")] static extern bool IsWindowVisible(IntPtr h);
  [DllImport("user32.dll")] static extern bool GetWindowRect(IntPtr h, out R r);
  [DllImport("user32.dll")] static extern bool PostMessage(IntPtr h, uint m, IntPtr w, IntPtr l);
  public struct R { public int L, T, Rt, B; }
  static string Txt(IntPtr h) { var t = new StringBuilder(512); GetWindowText(h, t, 512); return t.ToString(); }
  static string Cls(IntPtr h) { var t = new StringBuilder(256); GetClassName(h, t, 256); return t.ToString(); }
  public static List<string> List(uint pid, bool ok) {
    var o = new List<string>();
    EnumWindows((h, l) => { uint p; GetWindowThreadProcessId(h, out p); if (p == pid && IsWindowVisible(h)) {
      R r; GetWindowRect(h, out r);
      o.Add(string.Format("{0} class='{1}' title='{2}' {3},{4} {5}x{6}", h, Cls(h), Txt(h), r.L, r.T, r.Rt-r.L, r.B-r.T));
      if (Cls(h) == "#32770") {
        EnumChildWindows(h, (c, l2) => { if (Cls(c) == "Static" && Txt(c) != "") o.Add("   text: " + Txt(c)); return true; }, IntPtr.Zero);
        if (ok) { EnumChildWindows(h, (c, l3) => { if (Cls(c) == "Button") { PostMessage(c, 0x00F5, IntPtr.Zero, IntPtr.Zero); o.Add("   -> clicked " + Txt(c)); } return true; }, IntPtr.Zero); }
      }
    } return true; }, IntPtr.Zero);
    return o;
  }
}
"@
[E5]::List([uint32]$ProcId, [bool]$Ok)
