# Time FTL on the owner's Windows machine and write JSON.
# Core Ultra 9 275HX: 24 threads, AVX2 + AVX-VNNI, no AVX-512.
# RTX 5070 Ti is not used; this script does not claim a GPU result.
# Picoseconds are amortized throughput. One dependent op is not faster than one clock.
# Usage, from the repo root:
#   powershell -File bench/msi.ps1
#   powershell -File bench/msi.ps1 -Out bench/out/msi.json

param(
    [string]$Out = "bench/out/msi.json"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root
New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Out) | Out-Null

Write-Host "ftl bench msi -> $Out"
& go run ./compiler/cmd/ftl bench msi -o $Out
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

function Time-Compiler($name, $cmd) {
    if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
        Write-Host "$name not on PATH"
        return
    }
    Write-Host "present: $name"
}

Time-Compiler "gcc" "gcc"
Time-Compiler "clang" "clang"
Time-Compiler "rustc" "rustc"

Write-Host "JSON:"
Get-Content $Out
