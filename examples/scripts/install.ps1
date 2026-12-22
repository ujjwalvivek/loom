# Which game: the first argument, or $Binary when piped to iex, which takes no arguments.
$Game = if ($args) { $args[0] } elseif ($Binary) { $Binary } else { "loom-mario-term" }
Remove-Variable Binary -ErrorAction Ignore # or the next install in this window would reuse it
$ErrorActionPreference = "Stop"
$Repo       = "ujjwalvivek/loom"
$InstallDir = "$env:USERPROFILE\.local\bin"
if (-not [Environment]::Is64BitOperatingSystem) {
  Write-Host "ERROR: There is no build for 32-bit Windows." -ForegroundColor Red
  exit 1
}
if (-not (Get-Command tar -ErrorAction SilentlyContinue)) {
  Write-Host "ERROR: tar is needed to unpack the download. It comes with Windows 10 1803 and newer." -ForegroundColor Red
  exit 1
}
$Arch = "amd64"
$Os = "windows"
Write-Host "Fetching latest release..." -ForegroundColor Cyan
$releases = "https://api.github.com/repos/$Repo/releases/latest"
try { $release = Invoke-RestMethod -Uri $releases -Headers @{ "Accept" = "application/vnd.github.v3+json" } }
catch {
  Write-Host "ERROR: Could not find any releases. Has a release been published on GitHub?" -ForegroundColor Red
  exit 1
}
$tag = $release.tag_name
$archive = "${Game}_${Os}_${Arch}.tar.gz"
$url     = "https://github.com/$Repo/releases/download/$tag/$archive"
$tmpDir  = Join-Path $env:TEMP "loom-install-$([guid]::NewGuid())"
$tmp     = Join-Path $tmpDir $archive
New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null
Write-Host "Downloading $url ..." -ForegroundColor Cyan
try {
  Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $tmp
  Invoke-WebRequest -UseBasicParsing -Uri "https://github.com/$Repo/releases/download/$tag/checksums.txt" -OutFile "$tmpDir\checksums.txt"
} catch {
  Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
  Write-Host "ERROR: Failed to download $url" -ForegroundColor Red
  Write-Host "The binary '$Game' may not exist for this platform in release $tag." -ForegroundColor Red
  exit 1
}
$expected = Get-Content "$tmpDir\checksums.txt" | Where-Object { ($_ -split '\s+')[1] -eq $archive } | ForEach-Object { ($_ -split '\s+')[0] }
if (-not $expected -or (Get-FileHash -Path $tmp -Algorithm SHA256).Hash -ne $expected) {
  Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
  Write-Host "ERROR: $archive does not match its checksum. Nothing was installed." -ForegroundColor Red
  exit 1
}
Write-Host "Extracting ..." -ForegroundColor Cyan
tar -xzf $tmp -C $tmpDir
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
$exePath = Join-Path $InstallDir "$Game.exe"
$tmpExe  = Join-Path $tmpDir "$Game.exe"
if (Test-Path $tmpExe) {
  Move-Item -Path $tmpExe -Destination $exePath -Force
}
if (-not (Test-Path $exePath)) {
  Write-Host "ERROR: Binary not found after extraction." -ForegroundColor Red
  exit 1
}
$userPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($userPath -notlike "*$InstallDir*") {
  [Environment]::SetEnvironmentVariable("PATH", "$userPath;$InstallDir", "User")
  Write-Host "Added $InstallDir to your PATH. Restart your terminal for it to take effect." -ForegroundColor Yellow
}
Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
Write-Host ""
Write-Host "$Game $tag installed to:" -ForegroundColor Green
Write-Host "  $exePath" -ForegroundColor Green
Write-Host "" -ForegroundColor Green
Write-Host "Run it now:  $exePath" -ForegroundColor Green
Write-Host "After restart:  $Game" -ForegroundColor Green
