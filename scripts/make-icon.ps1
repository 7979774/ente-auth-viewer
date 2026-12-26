# アプリとトレイのアイコン(紫の盾に白い「e」)を描く。座標は 64x64 の枠で書いてある。
# icon.ico は 32px 以上に白と黒のフチを付け、それより小さい絵はフチなしにする(つぶれて読めなくなるため)。
# tray.ico はトレイ用。トレイは 32px の絵を縮めて使うことがあるので、すべてフチなしにする。
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
$build = Join-Path (Split-Path -Parent $PSScriptRoot) 'app\build'
function New-Shield {
    $p = New-Object Drawing.Drawing2D.GraphicsPath
    $k = 14 / 3   # 角の丸み(2次曲線を3次曲線に直した値)
    $p.AddLine(18, 4, 46, 4)
    $p.AddBezier(46, 4, 60 - $k, 4, 60, 4 + $k, 60, 18)
    $p.AddLine(60, 18, 60, 31)
    $p.AddBezier(60, 31, 60, 46, 48, 54, 38, 59.5)
    $p.AddBezier(38, 59.5, 34, 61.5, 30, 61.5, 26, 59.5)
    $p.AddBezier(26, 59.5, 16, 54, 4, 46, 4, 31)
    $p.AddLine(4, 31, 4, 18)
    $p.AddBezier(4, 18, 4, 4 + $k, 4 + $k, 4, 18, 4)
    $p.CloseFigure(); , $p
}
function Draw([int]$n, [bool]$rim) {
    $b = New-Object Drawing.Bitmap $n, $n, ([Drawing.Imaging.PixelFormat]::Format32bppArgb)
    $g = [Drawing.Graphics]::FromImage($b); $g.SmoothingMode = 'AntiAlias'; $g.PixelOffsetMode = 'HighQuality'
    $g.ScaleTransform($n / 64, $n / 64)
    $g.TranslateTransform(32, 32); $g.RotateTransform(6); $g.TranslateTransform(-32, -32)
    if ($rim) { $g.TranslateTransform(4.2, 4.6); $g.ScaleTransform(0.82, 0.82) }
    else { $g.TranslateTransform(1.3, 1); $g.ScaleTransform(0.96, 0.96) }
    $shield = New-Shield
    if ($rim) {
        # 盾を右へ少しずつずらして重ね、厚みのあるフチにする。外側が白、その内側が黒
        foreach ($layer in @([Drawing.Color]::White, 10), @([Drawing.Color]::FromArgb(17, 17, 17), 5)) {
            $brush = New-Object Drawing.SolidBrush $layer[0]; $pen = New-Object Drawing.Pen $layer[0], $layer[1]; $pen.LineJoin = 'Round'
            foreach ($i in 0..16) {
                $s = $g.Save(); $g.TranslateTransform($i / 4, $i / 16)
                $g.FillPath($brush, $shield); $g.DrawPath($pen, $shield); $g.Restore($s)
            }
            $brush.Dispose(); $pen.Dispose()
        }
    }
    $g.FillPath((New-Object Drawing.SolidBrush ([Drawing.Color]::FromArgb(180, 30, 230))), $shield)
    $pen = New-Object Drawing.Pen ([Drawing.Color]::White), 8.5; $pen.StartCap = 'Round'; $pen.EndCap = 'Round'
    if ($n -le 20) {
        # とても小さい絵では文字を水平にし、横線をドットの境目に合わせて、にじみを防ぐ
        $g.ResetTransform(); $g.ScaleTransform($n / 64, $n / 64); $pen.Width = 8
        $g.DrawArc($pen, [single]19.5, [single]19.5, [single]25, [single]25, [single]0, [single]-310)
        $pen.Width = 2 * 64 / $n; $g.DrawLine($pen, [single]20, [single]32, [single]44, [single]32)
    } else {
        # 輪の下端と横線の下端をそろえて、つなぎ目をなめらかにしている
        $g.TranslateTransform(32, 31); $g.RotateTransform(-10); $g.TranslateTransform(-32, -31)
        $g.DrawArc($pen, [single]19.014, [single]18.606, [single]26, [single]26, [single]-2.67, [single]-311.06)
        $pen.Width = 7; $g.DrawLine($pen, [single]19, [single]31.75, [single]45, [single]31.75)
    }
    $pen.Dispose(); $g.Dispose(); , $b
}
function Save-Ico([string]$path, [int[]]$sizes, [int]$rimFrom) {
    $frames = foreach ($n in $sizes) {
        $b = Draw $n ($n -ge $rimFrom); $m = New-Object IO.MemoryStream; $w = New-Object IO.BinaryWriter $m
        if ($n -eq 256) { $b.Save($m, [Drawing.Imaging.ImageFormat]::Png) } else {
            $mask = [int]([math]::Ceiling($n / 32)) * 4
            $w.Write([int]40); $w.Write([int]$n); $w.Write([int]($n * 2)); $w.Write([int16]1); $w.Write([int16]32)
            $w.Write([int]0); $w.Write([int]($n * $n * 4 + $mask * $n)); 1..4 | ForEach-Object { $w.Write([int]0) }
            for ($y = $n - 1; $y -ge 0; $y--) { for ($x = 0; $x -lt $n; $x++) { $w.Write([int]$b.GetPixel($x, $y).ToArgb()) } }
            $w.Write((New-Object byte[] ($mask * $n)))
        }
        , $m.ToArray()
    }
    $m = New-Object IO.MemoryStream; $w = New-Object IO.BinaryWriter $m
    $w.Write([int16]0); $w.Write([int16]1); $w.Write([int16]$sizes.Count); $offset = 6 + 16 * $sizes.Count
    for ($i = 0; $i -lt $sizes.Count; $i++) {
        $n = $sizes[$i] % 256; $w.Write([byte]$n); $w.Write([byte]$n); $w.Write([int16]0); $w.Write([int16]1); $w.Write([int16]32)
        $w.Write([int]$frames[$i].Length); $w.Write([int]$offset); $offset += $frames[$i].Length
    }
    foreach ($f in $frames) { $w.Write([byte[]]$f) }
    [IO.File]::WriteAllBytes($path, $m.ToArray())
}
(Draw 1024 $true).Save((Join-Path $build 'appicon.png'))
(Draw 192 $true).Save((Join-Path (Split-Path -Parent $build) 'frontend\logo.png'))   # ログイン画面用
Save-Ico (Join-Path $build 'windows\icon.ico') @(16, 20, 24, 32, 48, 64, 128, 256) 32
Save-Ico (Join-Path $build 'windows\tray.ico') @(16, 20, 24, 32, 48, 64) 999
