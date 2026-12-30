# FR-020: only run on disposable GitHub-hosted Windows runners.
$ErrorActionPreference = 'Stop'
$dir = Join-Path $env:ProgramFiles 'wgshift'
$data = Join-Path $env:ProgramData 'wgshift'
$setup = (Resolve-Path 'dist/wgshift-setup-windows-amd64.exe').Path
$exe = Join-Path $dir 'wgshift.exe'
$config = Join-Path $data 'config.json'
function Get-PathEntryCount {
  return @([Environment]::GetEnvironmentVariable('Path','Machine').Split(';') | Where-Object { $_ -eq $dir }).Count
}
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or (Test-Path $dir) -or (Test-Path $data) -or (Get-PathEntryCount) -ne 0) {
  throw 'Installer smoke test requires a clean hosted runner'
}
function Invoke-SetupTest([string]$File) {
  $process = Start-Process -FilePath $File -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/NORESTART' -WindowStyle Hidden -Wait -PassThru
  if ($process.ExitCode) {throw "Setup failed with code $($process.ExitCode)"}
}
function Assert-Installation {
  if ((Get-PathEntryCount) -ne 1 -or (Get-FileHash $exe).Hash -ne (Get-FileHash 'dist/wgshift-windows-amd64.exe').Hash) {
    throw 'Incorrect PATH or installed binary'
  }
}
Invoke-SetupTest $setup
Assert-Installation
& $exe config set --profile default --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --interface demo
if ($LASTEXITCODE) {throw 'Unable to create disposable profile'}
$hash = (Get-FileHash $config).Hash
Invoke-SetupTest $setup
Assert-Installation
if ((Get-FileHash $config).Hash -ne $hash) {throw 'Upgrade changed the profile'}
Invoke-SetupTest (Join-Path $dir 'unins000.exe')
if ((Test-Path $exe) -or (Get-PathEntryCount) -ne 0 -or (Get-FileHash $config).Hash -ne $hash) {
  throw 'Uninstall failed to remove the executable and PATH entry or preserve the profile'
}
