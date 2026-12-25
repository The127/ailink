# Does one step for ailink.cmd with the release that AILINK_BINARY belongs to:
#   program    fetches the program, only if it matches its checksum
#   signature  fetches what is missing of the checksums and their signature
#   mark       marks the program as verified, only if it matches the checksums
param(
    [Parameter(Mandatory)]
    [ValidateSet('program', 'signature', 'mark')]
    [string]$step
)
$ErrorActionPreference = 'Stop'
# The progress bar makes downloads many times slower in Windows PowerShell.
$ProgressPreference = 'SilentlyContinue'

$binary = $env:AILINK_BINARY
$name = Split-Path $binary -Leaf
$folder = Split-Path $binary
$base = 'https://github.com/The127/ailink/releases/download'
if ($env:AILINK_DOWNLOAD_BASE) { $base = $env:AILINK_DOWNLOAD_BASE }
$base = "$base/v$env:AILINK_VERSION"

function Save-File($file) {
    Invoke-WebRequest -UseBasicParsing "$base/$file" -OutFile (Join-Path $work $file)
}

function Assert-Checksum($program, $checksums) {
    $expected = Get-Content $checksums |
        ForEach-Object { , ($_ -split '\s+') } |
        Where-Object { $_[1] -eq $name } |
        ForEach-Object { $_[0] }
    # Get-FileHash is missing when Windows PowerShell starts below PowerShell 7,
    # because it inherits the module path of 7.
    $bytes = [System.IO.File]::ReadAllBytes($program)
    $hash = [System.Security.Cryptography.SHA256]::Create().ComputeHash($bytes)
    $actual = [System.BitConverter]::ToString($hash) -replace '-', ''
    if (-not $expected -or $actual -ne $expected) {
        throw "ailink: the checksum doesn't match for $program"
    }
}

if ($step -eq 'mark') {
    try {
        Assert-Checksum $binary (Join-Path $folder 'SHA256SUMS')
    }
    catch {
        throw "$_. Delete $folder to download it again."
    }
    New-Item -ItemType File -Force "$binary.verified" | Out-Null
    exit
}

# Downloads go to a folder of their own first, so sessions that start together
# don't see half a file.
$work = Join-Path $folder ('download-' + [guid]::NewGuid())
New-Item -ItemType Directory -Force $work | Out-Null
try {
    if ($step -eq 'program') {
        Save-File $name
        Save-File 'SHA256SUMS'
        Assert-Checksum (Join-Path $work $name) (Join-Path $work 'SHA256SUMS')

        Remove-Item -Force -ErrorAction SilentlyContinue "$binary.verified"
        Move-Item -Force (Join-Path $work 'SHA256SUMS') $folder
        Move-Item -Force (Join-Path $work $name) $binary
    }
    else {
        foreach ($file in 'SHA256SUMS', 'SHA256SUMS.sigstore.json') {
            if (Test-Path (Join-Path $folder $file)) { continue }
            Save-File $file
            if ($file -like '*.json') {
                # Fails if the download was cut off.
                Get-Content -Raw (Join-Path $work $file) | ConvertFrom-Json | Out-Null
            }
            # Move-Item -Force would take away the file of a session that was
            # faster, so this one only ever adds it.
            $target = Join-Path $folder $file
            try { [System.IO.File]::Move((Join-Path $work $file), $target) }
            catch { if (-not (Test-Path $target)) { throw } }
        }
    }
}
finally {
    Remove-Item -Recurse -Force $work
}
