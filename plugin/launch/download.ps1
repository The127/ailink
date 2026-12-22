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
    $actual = (Get-FileHash -Algorithm SHA256 (Join-Path $work $name)).Hash
    if (-not $expected -or $actual -ne $expected) {
        throw "ailink: the download of $name doesn't match its checksum"
    }

    Move-Item -Force (Join-Path $work $name) $binary
}
finally {
    Remove-Item -Recurse -Force $work
}
