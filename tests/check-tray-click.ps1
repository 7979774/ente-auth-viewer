# トレイアイコンのクリックでの出し入れを、写しの exe で確かめる。ほかに起動中の Ente Auth Viewer があると確かめられない。
param([Parameter(Mandatory)][string]$Exe)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type 'using System;using System.Text;using System.Runtime.InteropServices;public class K{public delegate bool E(IntPtr h,IntPtr l);
[DllImport("user32.dll")]static extern bool EnumWindows(E e,IntPtr l);[DllImport("user32.dll")]static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);[DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern int GetClassName(IntPtr h,StringBuilder s,int n);
[DllImport("user32.dll")]public static extern bool IsWindowVisible(IntPtr h);[DllImport("user32.dll")]public static extern bool IsIconic(IntPtr h);[DllImport("user32.dll")]public static extern bool IsZoomed(IntPtr h);[DllImport("user32.dll")]public static extern bool ShowWindow(IntPtr h,int n);[DllImport("user32.dll")]public static extern bool PostMessage(IntPtr h,uint m,IntPtr w,IntPtr l);[DllImport("user32.dll")]public static extern bool SetWindowPos(IntPtr h,IntPtr a,int x,int y,int c,int d,uint f);[DllImport("user32.dll")]public static extern int GetWindowLong(IntPtr h,int i);
public static IntPtr Find(uint pid,string c){IntPtr r=IntPtr.Zero;EnumWindows((h,l)=>{uint p;GetWindowThreadProcessId(h,out p);var s=new StringBuilder(99);GetClassName(h,s,99);if(p==pid&&s.ToString()==c){r=h;return false;}return true;},IntPtr.Zero);return r;}
public static bool Above(IntPtr a,IntPtr b){int r=0;EnumWindows((h,l)=>{if(h==a){r=1;return false;}if(h==b){r=2;return false;}return true;},IntPtr.Zero);return r==1;}}'
$p = Start-Process $Exe -PassThru
$cover = New-Object Windows.Forms.Form -Property @{ Text = 'cover-test'; Width = 700; Height = 700; StartPosition = 'CenterScreen' }
$script:bad = 0
function Pump($ms) { $end = [DateTime]::Now.AddMilliseconds($ms); while ([DateTime]::Now -lt $end) { [Windows.Forms.Application]::DoEvents(); Start-Sleep -Milliseconds 20 } }
function Click($wait = 900) { [void][K]::PostMessage($tray, 0x401, [IntPtr]0, [IntPtr]0x202); Pump $wait }
function Check($text, $ok) { if ($ok) { "OK $text" } else { $script:bad++; "NG $text" } }
function Shown { [K]::IsWindowVisible($h) -and -not [K]::IsIconic($h) }
try {
    Start-Sleep 5; $h = [K]::Find($p.Id, 'wailsWindow'); $tray = [K]::Find($p.Id, 'SystrayClass')
    $cover.Show(); [void][K]::ShowWindow($cover.Handle, 5); Pump 300
    foreach ($n in 1, 2) {
        [void][K]::SetWindowPos($h, $cover.Handle, 0, 0, 0, 0, 0x13); Pump 400   # 別の窓のすぐ後ろに置く
        Check "前提: 別の窓が手前 ($n)" ([K]::Above($cover.Handle, $h))
        Click; Check "後ろにあるとき → 手前に出る ($n)" ((Shown) -and [K]::Above($h, $cover.Handle))
    }
    Check '常に手前のままになっていない' (([K]::GetWindowLong($h, -20) -band 8) -eq 0)
    $cover.Close()
    # 確認中にほかのアプリを操作すると、そちらが手前に来る。押す直前に手前へ戻す
    [void][K]::SetWindowPos($h, [IntPtr](-1), 0, 0, 0, 0, 0x13); [void][K]::SetWindowPos($h, [IntPtr](-2), 0, 0, 0, 0, 0x13)
    Click; Check '手前にあるとき → しまう' (-not (Shown))
    Click; Check 'しまってあるとき → 開く' (Shown)
    [void][K]::ShowWindow($h, 6); Pump 700; Click; Check '最小化のとき → 開く' (Shown)
    Click 60; Click; Check 'ダブルクリックは1回分' (-not (Shown))
    Click; [void][K]::ShowWindow($h, 3); Pump 600; Click; Click; Check '最大化したまま戻る' ((Shown) -and [K]::IsZoomed($h))
} finally { $cover.Dispose(); if (-not $p.HasExited) { $p.Kill() } }
if ($script:bad) { throw "NG が $($script:bad) 件" }
