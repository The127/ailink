# Fetches the release that ailink.cmd asks for and puts it at AILINK_BINARY,
# only if it matches its checksum.
$ErrorActionPreference = 'Stop'
# The progress bar makes downloads many times slower in Windows PowerShell.
$ProgressPreference = 'SilentlyContinue'

$binary = $env:AILINK_BINARY
$name = Split-Path $binary -Leaf
$folder = Split-Path $binary
$base = 'https://github.com/The127/ailink/releases/download'
if ($env:AILINK_DOWNLOAD_BASE) { $base = $env:AILINK_DOWNLOAD_BASE }
$base = "$base/v$env:AILINK_VERSION"

$work = Join-Path $folder ('download-' + [guid]::NewGuid())
New-Item -ItemType Directory -Force $work | Out-Null
try {
    Invoke-WebRequest -UseBasicParsing "$base/$name" -OutFile (Join-Path $work $name)
    Invoke-WebRequest -UseBasicParsing "$base/SHA256SUMS" -OutFile (Join-Path $work 'SHA256SUMS')

    $expected = Get-Content (Join-Path $work 'SHA256SUMS') |
        ForEach-Object { , ($_ -split '\s+') } |
        Where-Object { $_[1] -eq $name } |
        ForEach-Object { $_[0] }
    # Get-FileHash is missing when Windows PowerShell starts below PowerShell 7,
    # because it inherits the module path of 7.
    $bytes = [System.IO.File]::ReadAllBytes((Join-Path $work $name))
    $hash = [System.Security.Cryptography.SHA256]::Create().ComputeHash($bytes)
    $actual = [System.BitConverter]::ToString($hash) -replace '-', ''
    if (-not $expected -or $actual -ne $expected) {
        throw "ailink: the download of $name doesn't match its checksum"
    }

    # A release without a signature gets the warning of ailink.cmd.
    try {
        Invoke-WebRequest -UseBasicParsing "$base/SHA256SUMS.sigstore.json" -OutFile (Join-Path $work 'SHA256SUMS.sigstore.json')
    }
    catch {
        Write-Output "ailink: $name has no signature"
    }
    Remove-Item -Force -ErrorAction SilentlyContinue "$binary.verified"
    Get-ChildItem $work -Filter 'SHA256SUMS*' | Move-Item -Force -Destination $folder

    Move-Item -Force (Join-Path $work $name) $binary
}
finally {
    Remove-Item -Recurse -Force $work
}
