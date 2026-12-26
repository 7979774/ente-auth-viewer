# EnteAuthViewer.exe の写しを起動し、画面と、子プロセスすべての外部接続を調べて閉じる。
param([Parameter(Mandatory)][string]$Exe, [Parameter(Mandatory)][string]$Shot, [int]$Seconds = 15)
$ErrorActionPreference = 'Stop'
$p = Start-Process -FilePath $Exe -PassThru
$seen = @{}
try {
    $until = (Get-Date).AddSeconds($Seconds)
    while ((Get-Date) -lt $until) {
        $all = Get-CimInstance Win32_Process | Select-Object ProcessId, ParentProcessId, Name, CommandLine
        $ids = @($p.Id)
        do { $n = $ids.Count; $ids = @($ids + ($all | Where-Object { $_.ParentProcessId -in $ids }).ProcessId | Select-Object -Unique) } while ($ids.Count -ne $n)
        Get-NetTCPConnection -ErrorAction SilentlyContinue | Where-Object { $_.OwningProcess -in $ids -and $_.RemotePort -ne 0 } |
            ForEach-Object { $seen["$($_.RemoteAddress):$($_.RemotePort)"] = $true }
        Start-Sleep -Milliseconds 300
    }
    $p.Refresh()
    "プロセス数=$($ids.Count) title=$($p.MainWindowTitle)"
    '指定が届いている=' + [bool]($all | Where-Object { $_.ProcessId -in $ids -and $_.CommandLine -like '*NOTFOUND*' })
    "外部接続=$($seen.Count) $($seen.Keys -join ', ')"
    Add-Type -AssemblyName System.Drawing
    Add-Type 'using System;using System.Runtime.InteropServices;public class W{[StructLayout(LayoutKind.Sequential)]public struct R{public int l,t,r,b;}[DllImport("user32.dll")]public static extern bool GetWindowRect(IntPtr h,out R r);[DllImport("user32.dll")]public static extern bool PrintWindow(IntPtr h,IntPtr d,uint f);}'
    $r = New-Object W+R; [void][W]::GetWindowRect($p.MainWindowHandle, [ref]$r)
    $b = New-Object Drawing.Bitmap ($r.r - $r.l), ($r.b - $r.t); $g = [Drawing.Graphics]::FromImage($b); $d = $g.GetHdc()
    [void][W]::PrintWindow($p.MainWindowHandle, $d, 2); $g.ReleaseHdc($d); $b.Save($Shot)
} finally {
    if (-not $p.HasExited) { [void]$p.CloseMainWindow(); if (-not $p.WaitForExit(5000)) { '閉じないため終了させた'; $p.Kill() } else { "終了コード=$($p.ExitCode)" } }
}
