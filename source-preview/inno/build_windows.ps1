# Developer-only build. Requires independently reviewed inputs and security clearance.
# This script neither downloads tools nor launches the resulting installer.
[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)][string]$BinaryInputs,
    [Parameter(Mandatory=$true)][string]$Compiler,
    [Parameter(Mandatory=$true)][string]$ReviewRecord
)
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'Use a reviewed Windows build machine.' }
$Root = Split-Path -Parent $PSScriptRoot
$BinaryInputs = (Resolve-Path -LiteralPath $BinaryInputs).Path
$Compiler = (Resolve-Path -LiteralPath $Compiler).Path
$ReviewRecord = (Resolve-Path -LiteralPath $ReviewRecord).Path
if ((Get-Item -LiteralPath $ReviewRecord).Length -eq 0) { throw 'Review record must not be empty.' }
# The record documents human review; its presence is not proof of malware safety.
if ([IO.Path]::GetFileName($Compiler) -ine 'ISCC.exe') { throw 'Provide the verified Inno Setup ISCC.exe.' }
$v = (Get-Item -LiteralPath $Compiler).VersionInfo
if ($v.FileMajorPart -ne 6 -or $v.FileMinorPart -ne 7 -or $v.FileBuildPart -ne 4) {
    throw "Expected Inno Setup 6.7.4; found $($v.FileVersion). Review compiler changes before changing the pin."
}
$python = (Get-Command python.exe -CommandType Application -ErrorAction Stop).Source
$go = (Get-Command go.exe -CommandType Application -ErrorAction Stop).Source
$LogDir = Join-Path $Root 'build-logs'
$Log = Join-Path $LogDir 'windows-build.log'
$Out = Join-Path $PSScriptRoot 'output\Offline_RPV_Player_Setup_1.0.3_TEST.exe'
foreach ($p in @((Join-Path $PSScriptRoot 'stage'),(Join-Path $PSScriptRoot 'staged-files.iss'),$Out,$LogDir)) {
    if (Test-Path -LiteralPath $p) { throw "Use a fresh extracted source directory; existing output: $p" }
}
New-Item -ItemType Directory -Path $LogDir | Out-Null
Start-Transcript -Path $Log | Out-Null
try {
    Write-Host "Review record SHA256: $((Get-FileHash -LiteralPath $ReviewRecord -Algorithm SHA256).Hash)"
    Write-Host "Compiler version: $($v.FileVersion)"
    Write-Host "Compiler SHA256: $((Get-FileHash -LiteralPath $Compiler -Algorithm SHA256).Hash)"
    & $python --version
    if ($LASTEXITCODE -ne 0) { throw 'Python unavailable.' }
    & $go version
    if ($LASTEXITCODE -ne 0) { throw 'Go unavailable.' }
    & $python (Join-Path $PSScriptRoot 'stage.py') --check-source
    if ($LASTEXITCODE -ne 0) { throw 'Source integrity check failed.' }
    & $python (Join-Path $PSScriptRoot 'stage.py') --binary-inputs $BinaryInputs
    if ($LASTEXITCODE -ne 0) { throw 'Staging failed.' }
    Push-Location $PSScriptRoot
    try {
        & $Compiler 'OfflineRPVPlayer.iss'
        if ($LASTEXITCODE -ne 0) { throw "Inno Setup compiler failed: $LASTEXITCODE" }
    } finally { Pop-Location }
    if (-not (Test-Path -LiteralPath $Out -PathType Leaf)) { throw 'Compiler did not produce the expected installer.' }
    $hash = Get-FileHash -LiteralPath $Out -Algorithm SHA256
    "$($hash.Hash.ToLowerInvariant())  $([IO.Path]::GetFileName($Out))" | Set-Content -LiteralPath (Join-Path $LogDir 'SHA256SUMS.txt') -Encoding ascii
    Write-Host 'Build complete. This is not a security clearance or Windows acceptance test. Do not publish automatically.'
    Write-Host "Candidate: $Out"
} finally { Stop-Transcript | Out-Null }
