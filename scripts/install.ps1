# SPDX-License-Identifier: LGPL-2.1-only
# Copyright (c) 2026 buntatoes
#
# Install Cinderboot on Windows (x86_64) into %LOCALAPPDATA%\Programs\cinderboot
# (or C:\Program Files\cinderboot with -System), add to PATH, and register a Start Menu shortcut.
#
# Remote usage:
#   irm https://raw.githubusercontent.com/buntatoes/cinderboot/main/scripts/install.ps1 | iex

[CmdletBinding()]
param(
  [switch]$System,
  [string]$Prefix = "",
  [string]$Version = "latest"
)

$ErrorActionPreference = "Stop"
$Repo = if ($env:CINDERBOOT_REPO) { $env:CINDERBOOT_REPO } else { "buntatoes/cinderboot" }

if (-not $Prefix) {
  if ($System) {
    $Prefix = Join-Path $env:ProgramFiles "cinderboot"
  } else {
    $Prefix = Join-Path $env:LOCALAPPDATA "Programs\cinderboot"
  }
}

$BinDir = Join-Path $Prefix "bin"
New-Item -ItemType Directory -Force -Path $BinDir | Out-Null

$DestExe = Join-Path $BinDir "cinderboot.exe"
$ApiUrl = if ($Version -eq "latest") {
  "https://api.github.com/repos/$Repo/releases/latest"
} else {
  "https://api.github.com/repos/$Repo/releases/tags/$Version"
}

Write-Host "Checking release metadata from $ApiUrl..."
$Release = Invoke-RestMethod -Uri $ApiUrl -Headers @{ "User-Agent" = "cinderboot-installer" }
$Asset = $Release.assets | Where-Object { $_.name -like "*win64*.exe" } | Select-Object -First 1
if (-not $Asset) {
  throw "cinderboot install: no Windows x86_64 release executable found in $Repo ($Version)."
}

Write-Host "Downloading $($Asset.browser_download_url)..."
Invoke-WebRequest -Uri $Asset.browser_download_url -OutFile $DestExe -UseBasicParsing

$Scope = if ($System) { "Machine" } else { "User" }
$CurrentPath = [Environment]::GetEnvironmentVariable("Path", $Scope)
$Parts = if ($CurrentPath) { $CurrentPath -split ";" | Where-Object { $_ -ne "" } } else { @() }
if (-not ($Parts | Where-Object { $_.TrimEnd("\") -ieq $BinDir.TrimEnd("\") })) {
  $NewPath = ($Parts + $BinDir) -join ";"
  [Environment]::SetEnvironmentVariable("Path", $NewPath, $Scope)
  Write-Host "Added $BinDir to $Scope PATH."
}

$StartMenu = if ($System) {
  Join-Path $env:ProgramData "Microsoft\Windows\Start Menu\Programs"
} else {
  Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs"
}
$ShortcutPath = Join-Path $StartMenu "Cinderboot.lnk"
$Shell = New-Object -ComObject WScript.Shell
$Shortcut = $Shell.CreateShortcut($ShortcutPath)
$Shortcut.TargetPath = $DestExe
$Shortcut.WorkingDirectory = $Prefix
$Shortcut.Description = "Fast native bootable USB creator written in H"
$Shortcut.Save()

Write-Host "Installed Cinderboot to $DestExe"
Write-Host "Start Menu shortcut created at $ShortcutPath"
