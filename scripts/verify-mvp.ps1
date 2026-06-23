$ErrorActionPreference = 'Stop'

function Write-VerifyStep {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Message
  )

  Write-Host "[verify] $Message"
}

function Write-VerifyWarning {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Message
  )

  Write-Warning "[verify] $Message"
}

function Assert-RequiredPath {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Path
  )

  if (-not (Test-Path -LiteralPath $Path)) {
    throw "Required path not found: $Path"
  }
}

function Invoke-CheckedNative {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Label,

    [Parameter(Mandatory = $true)]
    [string]$FilePath,

    [string[]]$ArgumentList = @(),

    [string]$WorkingDirectory = (Get-Location).Path
  )

  Write-VerifyStep $Label
  Push-Location -LiteralPath $WorkingDirectory
  try {
    & $FilePath @ArgumentList
    $exitCode = $LASTEXITCODE
    if ($null -eq $exitCode) {
      $exitCode = 0
    }
    if ($exitCode -ne 0) {
      throw "$Label failed with exit code $exitCode"
    }
  }
  finally {
    Pop-Location
  }
}

function Get-PythonCommand {
  $python = Get-Command python -ErrorAction SilentlyContinue
  if ($null -ne $python) {
    return @{
      FilePath = $python.Source
      PrefixArgs = @()
    }
  }

  $pyLauncher = Get-Command py -ErrorAction SilentlyContinue
  if ($null -ne $pyLauncher) {
    return @{
      FilePath = $pyLauncher.Source
      PrefixArgs = @('-3')
    }
  }

  return $null
}

function Test-PythonYamlAvailable {
  param(
    [Parameter(Mandatory = $true)]
    [hashtable]$PythonCommand
  )

  $args = @($PythonCommand.PrefixArgs) + @('-c', 'import yaml')
  $null = & $PythonCommand.FilePath @args 2>&1
  $available = ($LASTEXITCODE -eq 0)
  if (-not $available) {
    $global:LASTEXITCODE = 0
  }
  return $available
}

function Invoke-YamlParseCheck {
  param(
    [Parameter(Mandatory = $true)]
    [string[]]$Paths
  )

  Write-VerifyStep 'Check YAML parser availability'
  foreach ($path in $Paths) {
    Assert-RequiredPath -Path $path
  }

  $pythonCommand = Get-PythonCommand
  if ($null -eq $pythonCommand) {
    Write-VerifyWarning 'environment-blocked: Python is unavailable; skipping YAML parse'
    return
  }

  if (-not (Test-PythonYamlAvailable -PythonCommand $pythonCommand)) {
    Write-VerifyWarning 'environment-blocked: PyYAML is unavailable; skipping YAML parse'
    return
  }

  $yamlParseScript = @'
import pathlib
import sys

import yaml

for path_text in sys.argv[1:]:
    path = pathlib.Path(path_text)
    yaml.safe_load(path.read_text())
'@

  $args = @($pythonCommand.PrefixArgs) + @('-c', $yamlParseScript) + $Paths
  Invoke-CheckedNative `
    -Label 'Validate YAML parse with PyYAML' `
    -FilePath $pythonCommand.FilePath `
    -ArgumentList $args
}

function Invoke-PSParserCheck {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Path
  )

  Write-VerifyStep "Parse $Path with PowerShell PSParser"
  Assert-RequiredPath -Path $Path

  $source = Get-Content -LiteralPath $Path -Raw
  $parseErrors = $null
  $null = [System.Management.Automation.PSParser]::Tokenize($source, [ref]$parseErrors)

  if ($parseErrors.Count -gt 0) {
    foreach ($parseError in $parseErrors) {
      Write-Error "${Path}:$($parseError.Token.StartLine):$($parseError.Message)"
    }
    throw "PowerShell parse failed for $Path"
  }
}

function Invoke-MvpVerification {
  $scriptPath = if ($PSCommandPath) { $PSCommandPath } else { $MyInvocation.MyCommand.Path }
  $scriptDirectory = Split-Path -Parent $scriptPath
  $repoRoot = (Resolve-Path -LiteralPath (Join-Path $scriptDirectory '..')).Path
  Set-Location -LiteralPath $repoRoot
  Write-VerifyStep "Repo root: $repoRoot"

  $goToolchainBin = $env:PANDA_GO_TOOLCHAIN_BIN
  if ([string]::IsNullOrWhiteSpace($goToolchainBin) -and -not [string]::IsNullOrWhiteSpace($env:LOCALAPPDATA)) {
    $goToolchainBin = Join-Path $env:LOCALAPPDATA 'Temp\codex-go-toolchain\go\bin'
  }
  if ((-not [string]::IsNullOrWhiteSpace($goToolchainBin)) -and (Test-Path -LiteralPath $goToolchainBin -PathType Container)) {
    $env:PATH = "$goToolchainBin$([System.IO.Path]::PathSeparator)$env:PATH"
    Write-VerifyStep "Prepended Go toolchain: $goToolchainBin"
  }
  else {
    Write-VerifyStep "Go toolchain path not found, using PATH go: $goToolchainBin"
  }

  $apiDirectory = Join-Path $repoRoot 'apps\api'
  Assert-RequiredPath -Path $apiDirectory
  Invoke-CheckedNative -Label 'Run backend tests: go test -count=1 ./...' -FilePath 'go' -ArgumentList @('test', '-count=1', './...') -WorkingDirectory $apiDirectory
  Invoke-CheckedNative -Label 'Run backend vet: go vet ./...' -FilePath 'go' -ArgumentList @('vet', './...') -WorkingDirectory $apiDirectory
  Invoke-CheckedNative -Label 'Check backend module tidiness: go mod tidy -diff' -FilePath 'go' -ArgumentList @('mod', 'tidy', '-diff') -WorkingDirectory $apiDirectory

  Invoke-YamlParseCheck -Paths @(
    'docker-compose.panda.yml',
    'configs\livekit\livekit.local.yaml',
    'configs\livekit\egress.local.yaml'
  )

  Invoke-PSParserCheck -Path 'scripts\panda-smoke.ps1'
  Invoke-PSParserCheck -Path 'scripts\verify-mvp.ps1'

  $webPackageJson = Join-Path $repoRoot 'apps\web\package.json'
  if (Test-Path -LiteralPath $webPackageJson) {
    Invoke-CheckedNative -Label 'Run web build: npm run build' -FilePath 'npm' -ArgumentList @('run', 'build') -WorkingDirectory (Join-Path $repoRoot 'apps\web')
  }
  else {
    Write-VerifyStep 'Skip web build: apps\web\package.json not found'
  }

  if (Get-Command docker -ErrorAction SilentlyContinue) {
    Invoke-CheckedNative -Label 'Validate docker compose config' -FilePath 'docker' -ArgumentList @('compose', '-f', 'docker-compose.panda.yml', 'config') -WorkingDirectory $repoRoot
  }
  else {
    Write-VerifyWarning 'environment-blocked: docker is unavailable; skipping docker compose config'
  }

  Invoke-CheckedNative -Label 'Run git diff --check' -FilePath 'git' -ArgumentList @('diff', '--check') -WorkingDirectory $repoRoot
  Invoke-CheckedNative -Label 'Show git status --short --branch' -FilePath 'git' -ArgumentList @('status', '--short', '--branch') -WorkingDirectory $repoRoot
}

try {
  Invoke-MvpVerification
  Write-VerifyStep 'MVP verification completed'
}
catch {
  Write-Error "[verify] failed: $($_.Exception.Message)"
  exit 1
}
