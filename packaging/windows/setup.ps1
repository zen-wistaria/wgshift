param([string]$Version = '1.2.0-dev')
$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+([+-][a-zA-Z0-9.-]+)?$') {throw 'Invalid package version'}
Push-Location (Join-Path $PSScriptRoot '../..')
try {
  $tools = Join-Path $PWD 'bin/native-tools'
  $compiler = Join-Path $tools 'inno/ISCC.exe'
  if (!(Test-Path $compiler)) {
    $file = Join-Path $tools 'innosetup-7.1.1-x64.exe'
    Invoke-WebRequest 'https://github.com/jrsoftware/issrc/releases/download/is-7_1_1/innosetup-7.1.1-x64.exe' -OutFile $file
    if ((Get-FileHash $file).Hash -ne '8a5a6711c3766a6e5fb74f280ba0e3551e719ce94538d901fdbd1f8f9920b3f0' -or (Get-AuthenticodeSignature $file).Status -ne 'Valid') {
      throw 'Inno Setup signature or checksum failed'
    }
    $process = Start-Process -FilePath $file -WindowStyle Hidden -ArgumentList '/VERYSILENT','/SUPPRESSMSGBOXES','/CURRENTUSER','/PORTABLE=1','/NOICONS','/NORESTART',('/DIR="' + $tools + '\inno"') -Wait -PassThru
    if ($process.ExitCode) {throw 'Unable to prepare portable Inno Setup'}
  }
  & $compiler /Qp "/DAppVersion=$Version" packaging/windows/wgshift.iss
  if ($LASTEXITCODE) {throw 'Installer compilation failed'}
} finally { Pop-Location }
