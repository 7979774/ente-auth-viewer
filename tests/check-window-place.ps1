# ウィンドウの位置と大きさを覚えているかを、写しの exe で確かめる。写しの userdata/window.json は書き換わる。
param([Parameter(Mandatory)][string]$Exe)
$ErrorActionPreference = 'Stop'
Add-Type 'using System;using System.Text;using System.Runtime.InteropServices;public class P{public delegate bool E(IntPtr h,IntPtr l);[StructLayout(LayoutKind.Sequential)]public struct R{public int l,t,r,b;}
[DllImport("user32.dll")]static extern bool EnumWindows(E e,IntPtr l);[DllImport("user32.dll")]static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);[DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern int GetClassName(IntPtr h,StringBuilder s,int n);
[DllImport("user32.dll")]public static extern bool GetWindowRect(IntPtr h,out R r);[DllImport("user32.dll")]public static extern bool MoveWindow(IntPtr h,int x,int y,int w,int t,bool p);[DllImport("user32.dll")]public static extern bool ShowWindow(IntPtr h,int n);[DllImport("user32.dll")]public static extern bool IsZoomed(IntPtr h);[DllImport("user32.dll")]public static extern bool PostMessage(IntPtr h,uint m,IntPtr w,IntPtr l);
public static IntPtr Find(uint pid){IntPtr r=IntPtr.Zero;EnumWindows((h,l)=>{uint p;GetWindowThreadProcessId(h,out p);var s=new StringBuilder(99);GetClassName(h,s,99);if(p==pid&&s.ToString()=="wailsWindow"){r=h;return false;}return true;},IntPtr.Zero);return r;}}'
$json = Join-Path (Split-Path $Exe) 'userdata\window.json'
$script:bad = 0
function Check($text, $got, $want) { if ("$got" -eq "$want") { "OK $text ($got)" } else { $script:bad++; "NG $text ($got、期待は $want)" } }
function Open-App { $script:p = Start-Process $Exe -PassThru; Start-Sleep -Milliseconds 3500; $script:h = [P]::Find($p.Id) }
function Stop-App { if (-not $p.HasExited) { $p.Kill(); [void]$p.WaitForExit(3000) }; Start-Sleep -Milliseconds 500 }
function Close-App { [void][P]::PostMessage($h, 0x10, 0, 0); Start-Sleep -Milliseconds 700; Stop-App }   # × と同じ
function Place { $r = New-Object P+R; [void][P]::GetWindowRect($h, [ref]$r); "$($r.l),$($r.t) $($r.r - $r.l)x$($r.b - $r.t)" }
if (Test-Path $json) { [IO.File]::Delete($json) }
try {
    Open-App; $center = Place
    [void][P]::MoveWindow($h, 120, 90, 700, 500, $true); Start-Sleep -Milliseconds 500; Close-App
    Open-App; Check '閉じて開き直す → 同じ位置と大きさ' (Place) '120,90 700x500'
    [void][P]::ShowWindow($h, 3); Start-Sleep -Milliseconds 500; Close-App
    Open-App; Check '最大化で閉じる → 最大化で開く' ([P]::IsZoomed($h)) $true
    [void][P]::ShowWindow($h, 9); Start-Sleep -Milliseconds 500; Check '元に戻す → 前の位置と大きさ' (Place) '120,90 700x500'
    # 動かして少しおき、閉じずに終わらせる (PC を切ったときと同じ)
    [void][P]::MoveWindow($h, 200, 140, 500, 600, $true); Start-Sleep 6; Stop-App
    Open-App; Check '閉じずに終わった → それでも覚えている' (Place) '200,140 500x600'; Stop-App
    '{"width":440,"height":680,"maximised":false,"placed":true,"x":9000,"y":9000}' | Set-Content $json
    Open-App; Check '画面の外の記録 → まん中' (Place) $center; Stop-App
    '{"width":440,"height":680,"maximised":false}' | Set-Content $json
    Open-App; Check '位置のない前の版の記録 → まん中' (Place) $center
} finally { Stop-App }
if ($script:bad) { throw "NG が $($script:bad) 件" }
