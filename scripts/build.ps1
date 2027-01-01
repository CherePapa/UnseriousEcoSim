# Builds the Svelte UI, refreshes Windows resources and compiles the desktop exe.
# Output: dist\Unserious EcoSim.exe
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

Write-Host '==> Building desktop-ui (Svelte/Vite)...'
npm run build --prefix desktop-ui
if ($LASTEXITCODE -ne 0) { throw "npm run build failed ($LASTEXITCODE)" }

$windres = (Get-Command windres -ErrorAction SilentlyContinue).Source
if (-not $windres -and (Test-Path 'G:\MSYS2\mingw64\bin\windres.exe')) {
    $windres = 'G:\MSYS2\mingw64\bin\windres.exe'
}
if ($windres) {
    Write-Host '==> Refreshing Windows resources (windres)...'
    & $windres -I assets -i assets\app.rc -O coff -o cmd\desktop\rsrc_windows_amd64.syso --target=pe-x86-64
    if ($LASTEXITCODE -ne 0) { throw "windres failed ($LASTEXITCODE)" }
} else {
    Write-Warning 'windres not found: using the existing cmd\desktop\rsrc_windows_amd64.syso'
}

Write-Host '==> Building desktop exe...'
New-Item -ItemType Directory -Path dist -Force | Out-Null
go build -tags 'desktop,production' -ldflags='-H=windowsgui -s -w' -o 'dist\Unserious EcoSim.exe' ./cmd/desktop
if ($LASTEXITCODE -ne 0) { throw "go build failed ($LASTEXITCODE)" }

Get-Item 'dist\Unserious EcoSim.exe' | Select-Object FullName, Length, LastWriteTime | Format-Table -AutoSize
