#Requires -Version 7
<#
.SYNOPSIS
  Prepara una corrida limpia del benchmark para cada variante.

.EXAMPLE
  pwsh -File setup.ps1                 # repetición 1 de las tres variantes
  pwsh -File setup.ps1 -Repeticion 2
  pwsh -File setup.ps1 -Variantes litespec
#>
param(
    [int]$Repeticion = 1,
    [string[]]$Variantes = @('openspec', 'litespec', 'litespec_automode'),
    [string]$Destino = (Join-Path $PSScriptRoot '..\..\liteSpec-bench-corridas'),
    [string]$TinydbTag = 'v4.9.0'
)
$ErrorActionPreference = 'Stop'
# Con pwsh -File, "a,b" llega como un solo string
$Variantes = $Variantes | ForEach-Object { $_ -split ',' } | Where-Object { $_ }

$bench = $PSScriptRoot
$cache = Join-Path $bench '.cache\tinydb'
New-Item -ItemType Directory -Force $Destino | Out-Null
$Destino = (Resolve-Path $Destino).Path

if (-not (Test-Path (Join-Path $cache '.git'))) {
    Write-Host "Descargando tinydb $TinydbTag..."
    git clone --quiet --depth 1 --branch $TinydbTag https://github.com/msiemens/tinydb.git $cache
    if ($LASTEXITCODE) { throw 'git clone falló' }
}

$settings = @{
    permissions = @{
        defaultMode = 'acceptEdits'
        allow       = @(
            'Bash(.venv/Scripts/python:*)', 'Bash(.venv\Scripts\python:*)',
            'Bash(git status:*)', 'Bash(git diff:*)', 'Bash(git log:*)',
            'Bash(openspec:*)', 'Bash(ls:*)', 'Bash(cat:*)', 'Bash(grep:*)',
            'Bash(find:*)', 'Bash(mkdir:*)', 'Bash(mv:*)'
        )
    }
} | ConvertTo-Json -Depth 5

foreach ($v in $Variantes) {
    $plantilla = Join-Path $bench $v
    if (-not (Test-Path $plantilla)) { throw "No existe la plantilla $plantilla" }
    $run = Join-Path $Destino "$v-$Repeticion"
    if (Test-Path $run) { throw "Ya existe $run. Bórrala o usa otra -Repeticion." }

    Write-Host "== $v-$Repeticion"
    New-Item -ItemType Directory $run | Out-Null

    # 1. Código base de tinydb (sin su .git)
    Get-ChildItem -Force $cache | Where-Object Name -ne '.git' |
        Copy-Item -Destination $run -Recurse -Force

    # 2. Skills y estructura de la variante
    Get-ChildItem -Force $plantilla | Copy-Item -Destination $run -Recurse -Force

    # 3. CLAUDE.md con el mapa del flujo y las reglas del benchmark
    $mapa = if ($v -eq 'openspec') { 'openspec.md' } else { 'litespec.md' }
    (Get-Content -Raw (Join-Path $bench "variantes\$mapa")) +
    (Get-Content -Raw (Join-Path $bench 'variantes\comun.md')) |
        Set-Content -NoNewline -Encoding utf8 (Join-Path $run 'CLAUDE.md')

    $claudeDir = Join-Path $run '.claude'
    New-Item -ItemType Directory -Force $claudeDir | Out-Null
    $settings | Set-Content -Encoding utf8 (Join-Path $claudeDir 'settings.local.json')

    # 4. Entorno de Python aislado
    python -m venv (Join-Path $run '.venv')
    & (Join-Path $run '.venv\Scripts\python.exe') -m pip install --quiet --disable-pip-version-check pytest pytest-cov
    if ($LASTEXITCODE) { throw 'pip install falló' }

    # 5. Commit base para medir el diff después
    Push-Location $run
    try {
        git init --quiet
        Add-Content .git/info/exclude ".venv/`n__pycache__/`n.coverage`n.claude/settings.local.json"
        git add -A
        git -c user.name=bench -c user.email=bench@localhost commit --quiet -m 'baseline'
        git tag bench-base
    } finally { Pop-Location }
}

Write-Host ''
Write-Host "Listo. Corridas en: $Destino"
Write-Host 'Siguiente paso: abre una terminal por carpeta y ejecuta  claude  (ver README.md, paso 2).'
