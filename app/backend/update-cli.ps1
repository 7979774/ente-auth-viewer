# 公式の Ente CLI (ente.exe) を取得または更新する。Windows 標準の PowerShell 5.1 で動く。
# 確認がすべて済むまで、今ある ente.exe には触らない。
param(
    [Parameter(Mandatory)][string]$AppDir,   # ente.exe を置くフォルダー
    [switch]$Check,              # 新しい版があるかを調べるだけ
    [string]$Lang = (Get-UICulture).TwoLetterISOLanguageName,   # ja なら日本語、それ以外は英語
    [switch]$Json,               # Ente Auth Viewer から呼ぶとき用。結果を JSON 1行で返す
    [string]$LocalRelease = '',  # テスト用: 通信せず、このフォルダーの release.json とファイルを使う
    [string]$Signer = 'Ente'     # テスト用: 署名した人の名前
)
$ErrorActionPreference = 'Stop'
if ($Json) { [Console]::OutputEncoding = New-Object Text.UTF8Encoding $false }
function T($ja, $en) { if ($Lang -eq 'ja') { $ja } else { $en } }
function Say($text) { if (-not $Json) { Write-Host $text } }
function Finish($current, $latest, $updated, $failure) {
    if ($Json) { [Console]::WriteLine((ConvertTo-Json -Compress @{ current = $current; latest = $latest; updated = $updated; error = $failure })) }
}
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

$target = Join-Path $AppDir 'ente.exe'
$versionFile = Join-Path $AppDir 'ente-version.txt'
$work = Join-Path $AppDir ('cli-download-' + [Guid]::NewGuid().ToString('N'))

function Get-ReleaseFile($asset, $path) {
    if ($LocalRelease) { Copy-Item -LiteralPath (Join-Path $LocalRelease $asset.name) -Destination $path; return }
    if ($asset.browser_download_url -notlike 'https://github.com/ente/ente/releases/download/*') { throw (T "取得元が公式ではありません: $($asset.browser_download_url)" "The download is not from the official site: $($asset.browser_download_url)") }
    Invoke-WebRequest -UseBasicParsing -Uri $asset.browser_download_url -OutFile $path -TimeoutSec 300
}

try {
    # アプリから呼ばれたときは、アプリ側が ente.exe を止めているので調べない
    if (-not $Json -and -not $Check) { if (Get-Process -Name EnteAuthViewer, ente -ErrorAction SilentlyContinue | Where-Object { $_.Path -and (Split-Path -Parent $_.Path) -eq $AppDir }) {
        throw (T 'Ente Auth Viewer を終了してから、もう一度実行してください。' 'Quit Ente Auth Viewer and run this again.')
    } }
    Say (T '公式の最新版を調べています...' 'Checking the latest official version...')
    if ($LocalRelease) {
        $releases = Get-Content -LiteralPath (Join-Path $LocalRelease 'release.json') -Raw -Encoding UTF8 | ConvertFrom-Json
    } else {
        $releases = Invoke-RestMethod -UseBasicParsing -Uri 'https://api.github.com/repos/ente/ente/releases?per_page=100' -Headers @{ 'User-Agent' = 'ente-cli-updater' } -TimeoutSec 60
    }
    $release = $releases | Where-Object { $_.tag_name -match '^ente-cli-v\d+\.\d+\.\d+$' -and -not $_.prerelease -and -not $_.draft } |
        Sort-Object { [version]($_.tag_name -replace '^ente-cli-v', '') } -Descending | Select-Object -First 1
    if (-not $release) { throw (T 'CLI のリリースが見つかりません。' 'No CLI release was found.') }
    $version = $release.tag_name -replace '^ente-cli-v', ''
    $current = if ((Test-Path -LiteralPath $target) -and (Test-Path -LiteralPath $versionFile)) { (Get-Content -LiteralPath $versionFile -Raw).Trim() } else { '' }
    if ($current -eq $version) { Say (T "すでに最新版です (v$version)。" "Already up to date (v$version)."); Finish $current $version $false ''; exit 0 }
    if ($Check) { Say (T "新しい版があります: v$version" "A new version is available: v$version"); Finish $current $version $false ''; exit 0 }

    $zipName = "ente-cli-v$version-windows-amd64.zip"
    $zipAsset = $release.assets | Where-Object { $_.name -eq $zipName }
    $sumAsset = $release.assets | Where-Object { $_.name -eq 'SHA256SUMS' }
    if (-not $zipAsset -or -not $sumAsset) { throw (T "v$version に Windows 版のファイルが見つかりません。" "v$version has no files for Windows.") }

    New-Item -ItemType Directory -Path $work | Out-Null
    $zip = Join-Path $work $zipName
    $sums = Join-Path $work 'SHA256SUMS'
    Say ((T "取得しています: {0} ({1:N1} MB)" "Downloading: {0} ({1:N1} MB)") -f $zipName, ($zipAsset.size / 1MB))
    Get-ReleaseFile $sumAsset $sums
    Get-ReleaseFile $zipAsset $zip

    $line = Get-Content -LiteralPath $sums | Where-Object { ($_ -split '\s+', 2)[1] -replace '^\*', '' -eq $zipName }
    if (@($line).Count -ne 1) { throw (T 'SHA256SUMS に対象のファイルがありません。' 'The file is not listed in SHA256SUMS.') }
    $expected = ($line -split '\s+')[0]
    $actual = (Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash
    if ($actual -ne $expected) { throw (T 'SHA-256 が一致しません。ファイルが壊れているか、すり替えられています。' 'SHA-256 does not match. The file is damaged or has been replaced.') }

    $unpacked = Join-Path $work 'unpacked'
    Expand-Archive -LiteralPath $zip -DestinationPath $unpacked
    $new = Join-Path $unpacked 'ente.exe'
    if (-not (Test-Path -LiteralPath $new)) { throw (T 'zip の中に ente.exe がありません。' 'ente.exe is not in the zip.') }
    $signature = Get-AuthenticodeSignature -LiteralPath $new
    $subject = if ($signature.SignerCertificate) { $signature.SignerCertificate.Subject } else { (T '(なし)' '(none)') }
    if ($signature.Status -ne 'Valid') { throw (T "署名が正しくありません: $($signature.Status) / $subject" "The signature is not valid: $($signature.Status) / $subject") }
    if ($subject -notmatch ('(^|[ ="])' + [regex]::Escape($Signer) + '\b')) { throw (T "署名した人が $Signer ではありません: $subject" "The file is not signed by ${Signer}: $subject") }

    if (Test-Path -LiteralPath $target) {
        $old = Join-Path $AppDir 'old-cli'
        New-Item -ItemType Directory -Path $old -Force | Out-Null
        $label = if ($current) { "v$current" } else { 'unknown' }
        $backup = Join-Path $old ("ente-{0}-{1:yyyyMMdd-HHmmss}.exe" -f $label, (Get-Date))
        Move-Item -LiteralPath $target -Destination $backup
        try { Move-Item -LiteralPath $new -Destination $target }
        catch { Move-Item -LiteralPath $backup -Destination $target; throw }
    } else {
        Move-Item -LiteralPath $new -Destination $target
    }
    Set-Content -LiteralPath $versionFile -Value $version -Encoding Ascii
    Say (T "ente.exe を v$version にしました。" "ente.exe is now v$version.")
    Say (T "署名: $subject" "Signed by: $subject")
    Finish $current $version $true ''
    exit 0
} catch {
    Say ''
    Say (T "更新できませんでした: $($_.Exception.Message)" "Could not update: $($_.Exception.Message)")
    Say (T '今ある ente.exe は、そのままです。' 'Your current ente.exe was not changed.')
    Finish '' '' $false $_.Exception.Message
    exit 1
} finally {
    # 自分で作った作業フォルダーだけを片付ける
    if (Test-Path -LiteralPath $work) { Remove-Item -LiteralPath $work -Recurse -Force }
}
