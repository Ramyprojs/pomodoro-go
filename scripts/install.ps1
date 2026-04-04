$ErrorActionPreference = "Stop"

$Repo = "Ramyprojs/pomodoro-go"
$BinaryName = "pomo.exe"
$InstallDir = Join-Path $HOME "AppData\Local\Programs\pomo"
$BinaryPath = Join-Path $InstallDir $BinaryName

switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { $Arch = "amd64" }
    default {
        throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)"
    }
}

$DownloadUrl = "https://github.com/$Repo/releases/latest/download/pomo-windows-$Arch.exe"

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Invoke-WebRequest -Uri $DownloadUrl -OutFile $BinaryPath

$CurrentPath = [Environment]::GetEnvironmentVariable("Path", "User")
$Paths = @()
if ($CurrentPath) {
    $Paths = $CurrentPath -split ';' | Where-Object { $_ -ne "" }
}

if ($Paths -notcontains $InstallDir) {
    $NewPath = ($Paths + $InstallDir) -join ';'
    [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
}

Write-Host "pomo installed! Restart your terminal and run: pomo start"
