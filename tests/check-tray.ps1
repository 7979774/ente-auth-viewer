# トレイの動きを、写しの exe で確かめる: × でしまう → もう一度起動すると戻る → トレイの「終了」で終わる
param([Parameter(Mandatory)][string]$Exe)
$ErrorActionPreference = 'Stop'
Add-Type 'using System;using System.Text;using System.Runtime.InteropServices;public class T{public delegate bool E(IntPtr h,IntPtr l);
[DllImport("user32.dll")]static extern bool EnumWindows(E e,IntPtr l);[DllImport("user32.dll")]static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);
[DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern int GetClassName(IntPtr h,StringBuilder s,int n);[DllImport("user32.dll")]public static extern bool IsWindowVisible(IntPtr h);
[DllImport("user32.dll")]public static extern bool PostMessage(IntPtr h,uint m,IntPtr w,IntPtr l);
public static IntPtr Tray(uint pid){IntPtr r=IntPtr.Zero;EnumWindows((h,l)=>{uint p;GetWindowThreadProcessId(h,out p);if(p==pid){var s=new StringBuilder(99);GetClassName(h,s,99);if(s.ToString()=="SystrayClass")r=h;}return true;},IntPtr.Zero);return r;}}'
$p = Start-Process $Exe -PassThru
try {
    Start-Sleep 6; $p.Refresh(); $h = $p.MainWindowHandle
    "起動: 表示=$([T]::IsWindowVisible($h)) トレイ=$([T]::Tray($p.Id) -ne 0)"
    [void]$p.CloseMainWindow(); Start-Sleep 2
    "×のあと: 動作中=$(-not $p.HasExited) 表示=$([T]::IsWindowVisible($h))"
    $second = Start-Process $Exe -PassThru; [void]$second.WaitForExit(5000); Start-Sleep 1
    "2つ目の起動: 2つ目は終了=$($second.HasExited) 表示=$([T]::IsWindowVisible($h))"
    [void]$p.CloseMainWindow(); Start-Sleep 1
    $tray = [T]::Tray($p.Id)
    [void][T]::PostMessage($tray, 0x111, [IntPtr]1, 0); Start-Sleep 1   # 「開く」
    "トレイの「開く」: 表示=$([T]::IsWindowVisible($h))"
    foreach ($id in 4, 3) { if (-not $p.HasExited) { [void][T]::PostMessage($tray, 0x111, [IntPtr]$id, 0); [void]$p.WaitForExit(4000) } }   # 「終了」
    "トレイの「終了」: 終了=$($p.HasExited) コード=$($p.ExitCode)"
} finally { if (-not $p.HasExited) { '終わらないため止めた'; $p.Kill() } }
