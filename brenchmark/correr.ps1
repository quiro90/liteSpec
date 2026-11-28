#Requires -Version 7
<#
.SYNOPSIS
  Corre las etapas de una corrida sin interacción (claude -p) y evalúa cada una.
  Como nadie contesta, el agente debe decidir solo (lo pide CLAUDE.md).

.EXAMPLE
  pwsh -File correr.ps1 -Corrida ..\..\liteSpec-bench-corridas\litespec-1
  pwsh -File correr.ps1 -Corrida ... -Desde 2 -Modelo sonnet
#>
param(
    [Parameter(Mandatory)][string]$Corrida,
    [int]$Desde = 1,
    [int]$Hasta = 3,
    [string]$Modelo = 'sonnet'
)
$ErrorActionPreference = 'Stop'
$bench = $PSScriptRoot
$run = (Resolve-Path $Corrida).Path
$out = Join-Path $bench "resultados\$(Split-Path -Leaf $run)"
New-Item -ItemType Directory -Force $out | Out-Null

$permitidos = @(
    'Bash(.venv/Scripts/python:*)', 'Bash(.venv\Scripts\python:*)', 'Bash(python:*)',
    'Bash(git status:*)', 'Bash(git diff:*)', 'Bash(git log:*)', 'Bash(git show:*)',
    'Bash(openspec:*)', 'Bash(ls:*)', 'Bash(cat:*)', 'Bash(grep:*)', 'Bash(find:*)',
    'Bash(head:*)', 'Bash(tail:*)', 'Bash(wc:*)', 'Bash(mkdir:*)', 'Bash(mv:*)',
    'Bash(cp:*)', 'Bash(cd:*)', 'Bash(pwd)', 'Bash(echo:*)', 'Bash(date:*)',
    'PowerShell(Get-ChildItem:*)', 'PowerShell(Get-Content:*)', 'PowerShell(openspec:*)',
    'PowerShell(.venv/Scripts/python:*)', 'PowerShell(.venv\Scripts\python:*)',
    'PowerShell(Move-Item:*)', 'PowerShell(New-Item:*)', 'PowerShell(git status:*)',
    'PowerShell(git diff:*)', 'Skill', 'Agent', 'Task'
) -join ','

Push-Location $run
try {
    foreach ($n in $Desde..$Hasta) {
        $prompt = Get-Content -Raw (Join-Path $bench "etapas\$n.md")
        $args_ = @('-p', '--model', $Modelo, '--permission-mode', 'acceptEdits',
                   '--allowedTools', $permitidos, '--output-format', 'json')
        if ($n -gt 1) { $args_ += '--continue' }
        $ini = Get-Date
        $prompt | claude @args_ | Set-Content -Encoding utf8 (Join-Path $out "etapa$n-claude.json")
        Write-Host "etapa $n terminada en $([int]((Get-Date) - $ini).TotalSeconds)s"
        python (Join-Path $bench 'evaluar.py') $run --etapa $n
    }
} finally { Pop-Location }
