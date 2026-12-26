# 自前のタイトルバーの操作を、写しの exe で確かめる。実際のマウスは動かさない。ほかに起動中の Ente Auth Viewer があると確かめられない。
param([Parameter(Mandatory)][string]$Exe, [string]$Shot, [string]$MenuShot, [string]$PinShot, [switch]$OwnMenu)   # OwnMenu: 枠の右クリックでも、標準のメニューだけを合格にする
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
Add-Type 'using System;using System.Text;using System.Runtime.InteropServices;public class T{public delegate bool E(IntPtr h,IntPtr l);[StructLayout(LayoutKind.Sequential)]public struct R{public int l,t,r,b;}
[StructLayout(LayoutKind.Sequential)]public struct GI{public int size,flags;public IntPtr a,f,c,m,s,k;public R r;}
[DllImport("user32.dll")]static extern bool EnumWindows(E e,IntPtr l);[DllImport("user32.dll")]static extern bool EnumChildWindows(IntPtr p,E e,IntPtr l);[DllImport("user32.dll")]static extern uint GetWindowThreadProcessId(IntPtr h,out uint p);[DllImport("user32.dll",CharSet=CharSet.Unicode)]static extern int GetClassName(IntPtr h,StringBuilder s,int n);
[DllImport("user32.dll")]static extern bool GetGUIThreadInfo(uint t,ref GI g);[DllImport("user32.dll")]public static extern bool GetWindowRect(IntPtr h,out R r);
[DllImport("user32.dll")]public static extern bool IsWindowVisible(IntPtr h);[DllImport("user32.dll")]public static extern bool IsIconic(IntPtr h);[DllImport("user32.dll")]public static extern bool IsZoomed(IntPtr h);[DllImport("user32.dll")]public static extern bool ShowWindow(IntPtr h,int n);[DllImport("user32.dll")]public static extern bool PostMessage(IntPtr h,uint m,IntPtr w,IntPtr l);
static string Cls(IntPtr h){var s=new StringBuilder(99);GetClassName(h,s,99);return s.ToString();}
public static IntPtr Find(uint pid){IntPtr r=IntPtr.Zero;EnumWindows((h,l)=>{uint p;GetWindowThreadProcessId(h,out p);if(p==pid&&Cls(h)=="wailsWindow"){r=h;return false;}return true;},IntPtr.Zero);return r;}
public static IntPtr Page(IntPtr w){IntPtr r=IntPtr.Zero;EnumChildWindows(w,(h,l)=>{if(Cls(h)=="Chrome_RenderWidgetHostHWND"){r=h;return false;}return true;},IntPtr.Zero);return r;}
public static bool Moving(IntPtr h){uint p;var g=new GI();g.size=Marshal.SizeOf(g);GetGUIThreadInfo(GetWindowThreadProcessId(h,out p),ref g);return (g.flags&2)!=0;}
public static IntPtr Popup(){IntPtr r=IntPtr.Zero;EnumWindows((h,l)=>{if(IsWindowVisible(h)&&Cls(h)=="#32768"){r=h;return false;}return true;},IntPtr.Zero);return r;}
public static uint Pid(IntPtr h){uint p;GetWindowThreadProcessId(h,out p);return p;}
public static void Esc(IntPtr h){uint p;var g=new GI();g.size=Marshal.SizeOf(g);GetGUIThreadInfo(GetWindowThreadProcessId(h,out p),ref g);PostMessage(g.m,0x100,(IntPtr)0x1B,IntPtr.Zero);}
[DllImport("user32.dll")]public static extern bool SetWindowPos(IntPtr h,IntPtr a,int x,int y,int c,int d,uint f);
public static bool First(IntPtr a,IntPtr b){int r=0;EnumWindows((h,l)=>{if(h==a){r=1;return false;}if(h==b){r=2;return false;}return true;},IntPtr.Zero);return r==1;}
public static IntPtr Tray(uint pid){IntPtr r=IntPtr.Zero;EnumWindows((h,l)=>{uint p;GetWindowThreadProcessId(h,out p);if(p==pid&&Cls(h)=="SystrayClass"){r=h;return false;}return true;},IntPtr.Zero);return r;}
public static bool Menu(IntPtr h){uint p;var g=new GI();g.size=Marshal.SizeOf(g);GetGUIThreadInfo(GetWindowThreadProcessId(h,out p),ref g);return (g.flags&4)!=0;}
public static void Mouse(IntPtr h,uint m,int x,int y,int w){PostMessage(h,m,(IntPtr)w,(IntPtr)((y<<16)|(x&0xffff)));}}'
$p = Start-Process $Exe -PassThru
$script:bad = 0
function Check($text, $ok) { if ($ok) { "OK $text" } else { $script:bad++; "NG $text" } }
function Size { $r = New-Object T+R; [void][T]::GetWindowRect($h, [ref]$r); $r }
function Click($fromRight, $y = 20) { $r = Size; $x = $r.r - $r.l - $fromRight; [T]::Mouse($page, 0x200, $x, $y, 0); [T]::Mouse($page, 0x201, $x, $y, 1); [T]::Mouse($page, 0x202, $x, $y, 0); Start-Sleep -Milliseconds 900 }
function Grab($x, $y) {   # つかんで動かせる状態になるかだけを見て、すぐやめる
    [T]::Mouse($page, 0x200, $x, $y, 0); Start-Sleep -Milliseconds 150; [T]::Mouse($page, 0x201, $x, $y, 1); $w = [Diagnostics.Stopwatch]::StartNew(); $moving = $false
    # 確認中に本物のマウスが動くと、すぐ終わってしまう。つかんだ瞬間を見る
    while ($w.ElapsedMilliseconds -lt 400 -and -not $moving) { $moving = [T]::Moving($h) }
    [void][T]::PostMessage($h, 0x1F, 0, 0); [T]::Mouse($page, 0x202, $x, $y, 0); Start-Sleep -Milliseconds 500; $moving
}
try {
    Start-Sleep 5; $h = [T]::Find($p.Id); $page = [T]::Page($h); if ($page -eq 0) { throw '画面が見つからない' }
    $before = Size
    # 題名をつかんで動かす操作は、Windows が本物のボタンの状態を見るので、ここでは確かめられない。手で確かめる
    Check '右端をつかむと幅を変えられる' (Grab ($before.r - $before.l - 3) 300)
    Check '下端をつかむと高さを変えられる' (Grab 200 ($before.b - $before.t - 3))
    Check '中身をつかんでも動かない' (-not (Grab 30 560))
    Click 59; $r = Size; $area = [Windows.Forms.Screen]::FromHandle($h).WorkingArea
    Check "最大化 ($($r.l),$($r.t),$($r.r),$($r.b))" ([T]::IsZoomed($h))
    if ($Shot) { $b = New-Object Drawing.Bitmap $area.Width, $area.Height; [Drawing.Graphics]::FromImage($b).CopyFromScreen($area.X, $area.Y, 0, 0, $b.Size); $c = $b.Clone((New-Object Drawing.Rectangle ($area.Width - 300), 0, 300, 120), $b.PixelFormat); $c.Save($Shot) }
    # 最大化中は画面の外にはみ出す分があるので、作業領域の右端から数える
    $x = $area.Width - 58; [T]::Mouse($page, 0x200, $x, 20, 0); [T]::Mouse($page, 0x201, $x, 20, 1); [T]::Mouse($page, 0x202, $x, 20, 0); Start-Sleep -Milliseconds 900
    $r = Size; Check '元に戻す(大きさも同じ)' (-not [T]::IsZoomed($h) -and ($r.r - $r.l) -eq ($before.r - $before.l) -and ($r.b - $r.t) -eq ($before.b - $before.t))
    foreach ($want in $true, $false) {
        foreach ($m in 0x201, 0x202, 0x203, 0x202) { [T]::Mouse($page, $m, 150, 20, [int]($m -ne 0x202)) }
        Start-Sleep -Milliseconds 900; Check "題名をダブルクリック → 最大化=$want" ([T]::IsZoomed($h) -eq $want)
    }
    # 出たメニューの持ち主のプロセスを返す。出なければ 0
    function Open-Menu($x = 150, $y = 20) {
        [T]::Mouse($page, 0x200, $x, $y, 0); [T]::Mouse($page, 0x204, $x, $y, 2); [T]::Mouse($page, 0x205, $x, $y, 0)
        $w = [Diagnostics.Stopwatch]::StartNew(); while ($w.ElapsedMilliseconds -lt 900) { if ([T]::Popup() -ne 0) { Start-Sleep -Milliseconds 400; return [T]::Pid([T]::Popup()) } }; 0
    }
    function Close-Menu { $m = [T]::Popup(); if ($m -ne 0) { [T]::Esc($m) }; Start-Sleep -Milliseconds 300; [T]::Popup() -eq 0 }
    function Pick($key) { [void][T]::PostMessage($h, 0x100, [int][char]$key, 0); Start-Sleep -Milliseconds 900 }   # メニューの項目を、かっこ内の文字で選ぶ
    $r = Size; $w = $r.r - $r.l
    foreach ($spot in @('最小化ボタン', ($w - 95), 20), @('最大化ボタン', ($w - 59), 20), @('閉じるボタン', ($w - 23), 20), @('右端', ($w - 3), 300)) {
        $owner = Open-Menu $spot[1] $spot[2]; $kind = if ($owner -eq $p.Id) { '標準' } else { 'ほかのソフト' }
        Check "$($spot[0])を右クリック → メニュー ($kind)" ($owner -ne 0 -and (-not $OwnMenu -or $owner -eq $p.Id))
        Check 'Esc で消え、別のメニューが続けて出ない' (Close-Menu)
    }
    Check '中身の右クリックでは出ない' ((Open-Menu 30 560) -eq 0)
    Check '題名を右クリック → 標準のメニュー' ((Open-Menu) -eq $p.Id)
    if ($MenuShot) { $r = Size; $b = New-Object Drawing.Bitmap 480, 320; [Drawing.Graphics]::FromImage($b).CopyFromScreen($r.l, $r.t, 0, 0, $b.Size); $b.Save($MenuShot) }
    Pick 'X'; Check 'メニューの「最大化」' ([T]::IsZoomed($h))
    [void](Open-Menu); Pick 'R'; Check 'メニューの「元のサイズに戻す」' (-not [T]::IsZoomed($h))
    [void](Open-Menu); [void][T]::PostMessage($h, 0x100, 0x1B, 0); Start-Sleep -Milliseconds 400; Check 'Esc でメニューが消える' (-not [T]::Menu($h))
    [void](Open-Menu); Pick 'C'; Check 'メニューの「閉じる」 → トレイに残る' (-not [T]::IsWindowVisible($h) -and -not $p.HasExited); [void][T]::ShowWindow($h, 5); Start-Sleep -Milliseconds 500
    # 最前面の固定。ほかの窓を手前に出そうとしても、上に残るか
    function Above { [T]::First($h, $cover.Handle) }
    function Tray { [void][T]::PostMessage([T]::Tray($p.Id), 0x401, 0, 0x202); $w = [Diagnostics.Stopwatch]::StartNew(); while ($w.ElapsedMilliseconds -lt 900) { [Windows.Forms.Application]::DoEvents(); Start-Sleep -Milliseconds 20 } }
    $cover = New-Object Windows.Forms.Form -Property @{ Text = 'cover-test'; Width = 500; Height = 500; StartPosition = 'CenterScreen'; ShowInTaskbar = $false }
    $cover.Show(); [void][T]::ShowWindow($cover.Handle, 5)
    function Cover-Up { foreach ($z in -1, -2) { [void][T]::SetWindowPos($cover.Handle, $z, 0, 0, 0, 0, 0x13) }; Start-Sleep -Milliseconds 300 }
    Cover-Up; Check '固定なし → ほかの窓が上に来る' (-not (Above))
    Click 131; Cover-Up; Check 'ピンを押す → ほかの窓より上に残る' (Above)
    Tray; Check '固定中にトレイを押す → しまう' (-not [T]::IsWindowVisible($h))
    Tray; Cover-Up; Check 'もう一度押す → 開いて、固定も続く' ([T]::IsWindowVisible($h) -and (Above))
    if ($PinShot) { $r = Size; $b = New-Object Drawing.Bitmap 440, 200; [Drawing.Graphics]::FromImage($b).CopyFromScreen($r.l, $r.t, 0, 0, $b.Size); $b.Save($PinShot) }
    $p.Kill(); [void]$p.WaitForExit(3000); Start-Sleep 1; $p = Start-Process $Exe -PassThru; Start-Sleep 4; $h = [T]::Find($p.Id); $page = [T]::Page($h)
    Cover-Up; Check '起動し直しても固定が続く' (Above)
    Click 131; Cover-Up; Check 'ピンをもう一度押す → 固定をやめる' (-not (Above)); $cover.Close()
    [void][T]::ShowWindow($h, 5); Click 95; Check '最小化' ([T]::IsIconic($h)); [void][T]::ShowWindow($h, 9); Start-Sleep -Milliseconds 700
    Click 23; Check '閉じる → トレイに残る' (-not [T]::IsWindowVisible($h) -and -not $p.HasExited)
} finally { if (-not $p.HasExited) { $p.Kill() } }
if ($script:bad) { throw "NG が $($script:bad) 件" }
