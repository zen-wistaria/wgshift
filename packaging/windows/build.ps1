param(
  [string]$Version = '1.2.0-dev',
  [string]$Author = 'zen-wistaria',
  [switch]$Integration
)
$ErrorActionPreference = 'Stop'
if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+([+-][a-zA-Z0-9.-]+)?$' -or $Author -match "['\x00-\x1f]") { throw 'Invalid build metadata' }
$oldCgo = $env:CGO_ENABLED
$oldBin = $env:GOBIN
Push-Location (Join-Path $PSScriptRoot '../..')
try {
  $tools = Join-Path $PWD 'bin/native-tools'
  New-Item -ItemType Directory -Force -Path $tools,dist | Out-Null
  $zip = Join-Path $tools 'wgnt.zip'
  if (!(Test-Path $zip)) {
    Invoke-WebRequest 'https://download.wireguard.com/wireguard-nt/wireguard-nt-1.1.zip' -OutFile $zip
  }
  if ((Get-FileHash $zip).Hash -ne 'dceb30a9bc4be48cce0f74160fc88a585a2c2627366e8f846fc6658f9038dace') {throw 'WireGuardNT checksum mismatch'}
  Expand-Archive $zip $tools -Force
  Copy-Item "$tools/wireguard-nt/LICENSE.txt" dist/WireGuardNT-LICENSE.txt
  $env:CGO_ENABLED = '0'
  $env:GOBIN = $tools
  if (!(Test-Path "$tools/go-winres.exe")) {
    go install github.com/tc-hib/go-winres@v0.3.3
    if ($LASTEXITCODE) {throw 'Resource compiler failed'}
  }
  if ($Integration) {
    $target = 'bin/runner-integration.exe'
    go test -c '-tags=integration,load_wgnt_from_rsrc' -o $target ./internal/runner
  } else {
    $target = 'dist/wgshift-windows-amd64.exe'
    go build -trimpath -tags=load_wgnt_from_rsrc -ldflags "-s -w -X 'wgshift/internal/cli.Version=$Version' -X 'wgshift/internal/cli.Author=$Author'" -o $target ./cmd/wgshift
  }
  if ($LASTEXITCODE) {throw 'Windows build failed'}
  & "$tools/go-winres.exe" patch --no-backup --in packaging/windows/resources.json $target
  if ($LASTEXITCODE) {throw 'WireGuardNT embedding failed'}
  if ($Integration) {
    & ".\$target" '-test.run' '^TestEmbeddedDriver_FR020$' '-test.v'
    if ($LASTEXITCODE) {throw 'WireGuardNT resource failed verification'}
  } else {
    & ".\$target" version
    if ($LASTEXITCODE) {throw 'Portable startup failed'}
  }
} finally {
  $env:CGO_ENABLED = $oldCgo
  $env:GOBIN = $oldBin
  Pop-Location
}
