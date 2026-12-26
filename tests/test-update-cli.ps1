$ErrorActionPreference = 'Stop'
$root = Join-Path (Split-Path -Parent $PSScriptRoot) ('tmp\update-test-' + [Guid]::NewGuid().ToString('N'))
$app = Join-Path $root 'app 日本語'; $rel = Join-Path $root 'release'
New-Item -ItemType Directory -Path $app, $rel, (Join-Path $root 'zip') | Out-Null
$script = Join-Path (Split-Path -Parent $PSScriptRoot) 'app\backend\update-cli.ps1'
$zipName = 'ente-cli-v0.4.10-windows-amd64.zip'
function New-Release($exe, [switch]$BadHash) {
    Copy-Item -LiteralPath $exe -Destination (Join-Path $root 'zip\ente.exe') -Force
    Compress-Archive -Path (Join-Path $root 'zip\ente.exe') -DestinationPath (Join-Path $rel $zipName) -Force
    $hash = (Get-FileHash -LiteralPath (Join-Path $rel $zipName)).Hash.ToLower()
    if ($BadHash) { $hash = '0' * 64 }
    "$hash  $zipName" | Set-Content (Join-Path $rel 'SHA256SUMS') -Encoding Ascii
}
@'
[{"tag_name":"photos-v9.9.9","assets":[]},
 {"tag_name":"ente-cli-v0.4.9","prerelease":false,"draft":false,"assets":[]},
 {"tag_name":"ente-cli-v0.4.10","prerelease":false,"draft":false,"assets":[{"name":"ente-cli-v0.4.10-windows-amd64.zip","size":1},{"name":"SHA256SUMS","size":1}]}]
'@ | Set-Content (Join-Path $rel 'release.json') -Encoding UTF8
'old' | Set-Content (Join-Path $app 'ente.exe')
function Expect($name, $code, $text) {
    $out = & powershell.exe -NoProfile -ExecutionPolicy Bypass -File $script -Lang ja -AppDir $app -LocalRelease $rel 2>&1 | Out-String
    if ($LASTEXITCODE -ne $code -or $out -notmatch $text) { throw "NG ${name}: $LASTEXITCODE $out" }
    if ((Get-Content (Join-Path $app 'ente.exe') -Raw).Trim() -ne 'old') { throw "NG ${name}: 旧版が変わった" }
    if (Get-ChildItem $app -Filter 'cli-download-*') { throw "NG ${name}: 作業フォルダーが残った" }
    "OK $name"
}
New-Release "$env:SystemRoot\System32\where.exe" -BadHash; Expect 'ハッシュ違い' 1 'SHA-256'
$unsigned = Join-Path $root 'unsigned.exe'; [IO.File]::WriteAllBytes($unsigned, [byte[]](77, 90, 0, 0)); New-Release $unsigned; Expect '署名なし' 1 '署名が正しくありません'
New-Release (Get-Command powershell.exe).Source; Expect '別の会社の署名' 1 'Ente ではありません'
'0.4.10' | Set-Content (Join-Path $app 'ente-version.txt'); Expect 'すでに最新' 0 '最新版です'

# 差し替えまで通す。Ente の署名付きファイルは手元にないので、Microsoft の署名で代用する
'0.4.9' | Set-Content (Join-Path $app 'ente-version.txt')
$out = & powershell.exe -NoProfile -ExecutionPolicy Bypass -File $script -Lang ja -AppDir $app -LocalRelease $rel -Signer Microsoft 2>&1 | Out-String
if ($LASTEXITCODE -ne 0) { throw "NG 差し替え: $out" }
$expected = (Get-FileHash -LiteralPath (Get-Command powershell.exe).Source).Hash
if ((Get-FileHash -LiteralPath (Join-Path $app 'ente.exe')).Hash -ne $expected) { throw 'NG 差し替え: 新しい版になっていない' }
if ((Get-Content (Join-Path $app 'ente-version.txt') -Raw).Trim() -ne '0.4.10') { throw 'NG 差し替え: 版の記録' }
$kept = @(Get-ChildItem (Join-Path $app 'old-cli') -Filter 'ente-v0.4.9-*.exe')
if ($kept.Count -ne 1 -or (Get-Content -LiteralPath $kept[0].FullName -Raw).Trim() -ne 'old') { throw 'NG 差し替え: 旧版が残っていない' }
if (Get-ChildItem $app -Filter 'cli-download-*') { throw 'NG 差し替え: 作業フォルダーが残った' }
'OK 差し替えと旧版の保存'
# 自分で作った確認用のフォルダーだけを片付ける
Remove-Item -LiteralPath $root -Recurse -Force
