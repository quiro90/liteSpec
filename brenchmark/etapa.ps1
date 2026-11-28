#Requires -Version 7
<#
.SYNOPSIS
  Copia al portapapeles el prompt de una etapa para pegarlo en la sesión de Claude Code.

.EXAMPLE
  pwsh -File etapa.ps1 1
#>
param([Parameter(Mandatory)][ValidateRange(1, 3)][int]$N)
$texto = Get-Content -Raw (Join-Path $PSScriptRoot "etapas\$N.md")
Set-Clipboard -Value $texto
Write-Host "Etapa $N copiada al portapapeles. Pégala en cada sesión (la primera línea 'ETAPA $N' marca la etapa para medir.py)."
