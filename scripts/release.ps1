# Full release build into dist\:
#   dist\Unserious EcoSim.exe
#   dist\Unserious EcoSim Setup <version>.exe   (Inno Setup)
#   dist\UnseriousEcoSim-<version>-windows.zip  (folder with exe + README.txt)
# Usage:
#   powershell -ExecutionPolicy Bypass -File scripts\release.ps1
#   powershell -ExecutionPolicy Bypass -File scripts\release.ps1 -CopyToDesktop
param([switch]$CopyToDesktop)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

& (Join-Path $PSScriptRoot 'build.ps1')

$pkg = Get-Content (Join-Path $root 'desktop-ui\package.json') -Raw | ConvertFrom-Json
$ver = [string]$pkg.version
$exe = Join-Path $root 'dist\Unserious EcoSim.exe'
$iss = Join-Path $root 'packaging\installer\UnseriousEcoSim.iss'
$readme = Join-Path $root 'packaging\installer\README.txt'
$setup = Join-Path $root "dist\Unserious EcoSim Setup $ver.exe"
$zip = Join-Path $root "dist\UnseriousEcoSim-$ver-windows.zip"

$iscc = (Get-Command iscc -ErrorAction SilentlyContinue).Source
if (-not $iscc) { throw 'iscc (Inno Setup) not found in PATH' }
Write-Host '==> Building installer (Inno Setup)...'
& $iscc $iss
if ($LASTEXITCODE -ne 0) { throw "iscc failed ($LASTEXITCODE)" }
if (-not (Test-Path $setup)) { throw "Installer not found: $setup" }

Write-Host '==> Packing itch.io zip...'
$stage = Join-Path $env:TEMP 'ecosim_itch_stage'
if (Test-Path $stage) { Remove-Item -Recurse -Force $stage }
$dir = Join-Path $stage 'Unserious EcoSim'
New-Item -ItemType Directory -Path $dir -Force | Out-Null
Copy-Item $readme (Join-Path $dir 'README.txt')
Copy-Item $exe (Join-Path $dir 'Unserious EcoSim.exe')
if (Test-Path $zip) { Remove-Item -Force $zip }
Add-Type -AssemblyName System.IO.Compression.FileSystem
[IO.Compression.ZipFile]::CreateFromDirectory($stage, $zip, [IO.Compression.CompressionLevel]::Optimal, $false)

if ($CopyToDesktop) {
    $desktop = [Environment]::GetFolderPath('Desktop')
    $folder = Join-Path $desktop 'Unserious EcoSim'
    if (Test-Path $folder) {
        Copy-Item $exe (Join-Path $folder 'Unserious EcoSim.exe') -Force
    }
    Copy-Item $setup (Join-Path $desktop "Unserious EcoSim Setup $ver.exe") -Force
    Write-Host '==> Copied exe and installer to Desktop'
}

Write-Host ''
Get-Item $exe, $setup, $zip | Select-Object FullName, Length, LastWriteTime | Format-Table -AutoSize
