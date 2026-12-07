param(
  [switch]$SkipAppBuild
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$root = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$wailsConfigPath = Join-Path $root "wails.json"
$installerScript = Join-Path $root "installer\windows.iss"
$appExe = Join-Path $root "build\bin\zhilu-notes.exe"
$mcpAliasExe = Join-Path $root "build\bin\notes.exe"
$installerOutput = Join-Path $root "build\installer"

function Get-InnoCompiler {
  $command = Get-Command "iscc.exe" -ErrorAction SilentlyContinue
  if ($command) {
    return $command.Source
  }

  $candidates = @(
    (Join-Path $root ".cache\tools\Tools.InnoSetup.6.7.3\tools\ISCC.exe"),
    "${env:ProgramFiles(x86)}\Inno Setup 6\ISCC.exe",
    "${env:ProgramFiles}\Inno Setup 6\ISCC.exe",
    "${env:LocalAppData}\Programs\Inno Setup 6\ISCC.exe"
  )
  foreach ($candidate in $candidates) {
    if ($candidate -and (Test-Path $candidate)) {
      return $candidate
    }
  }
  return $null
}

if (!(Test-Path $installerScript)) {
  throw "Installer script not found: $installerScript"
}

$config = Get-Content $wailsConfigPath -Raw | ConvertFrom-Json
$version = $config.info.productVersion
if (!$version) {
  $version = "0.1.0"
}

if (!$SkipAppBuild) {
  Push-Location $root
  try {
    $env:GOCACHE = (Resolve-Path ".").Path + "\.cache\go-build"
    wails build
  } finally {
    Pop-Location
  }
}

if (!(Test-Path $appExe)) {
  throw "Application executable not found: $appExe"
}

Copy-Item -LiteralPath $appExe -Destination $mcpAliasExe -Force

$compiler = Get-InnoCompiler
if (!$compiler) {
  throw "Inno Setup compiler not found. Install Inno Setup 6, then rerun: .\scripts\build-installer.ps1"
}

New-Item -ItemType Directory -Force -Path $installerOutput | Out-Null
& $compiler "/DMyAppVersion=$version" $installerScript
if ($LASTEXITCODE -ne 0) {
  throw "Inno Setup failed with exit code $LASTEXITCODE"
}

$setupPath = Join-Path $installerOutput "zhilu-notes-setup-$version.exe"
Write-Host "Installer created: $setupPath"
