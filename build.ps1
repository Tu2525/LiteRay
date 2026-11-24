# Builds dist\literay.exe (portable). Run from the project folder:  .\build.ps1
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User') + ';' + "$env:USERPROFILE\go\bin"

# sing-box features we need: gvisor (mixed/gvisor TUN stack), QUIC (hysteria2/tuic), uTLS (fingerprint/reality)
$tags = 'with_gvisor,with_quic,with_utls,badlinkname,tfogo_checklinkname0'

if (-not (Get-Command rsrc -ErrorAction SilentlyContinue)) { go install github.com/akavel/rsrc@v0.10.2 }
go run ./build/mkicon build/literay.ico
rsrc -manifest build/literay.manifest -ico build/literay.ico -arch amd64 -o rsrc_windows_amd64.syso

go test -tags $tags -ldflags '-checklinkname=0' ./internal/...
if ($LASTEXITCODE -ne 0) { throw 'tests failed' }

New-Item -ItemType Directory -Force dist | Out-Null
go build -trimpath -tags $tags -ldflags '-s -w -H windowsgui -checklinkname=0 -X runtime.godebugDefault=multipathtcp=0,tlssha1=1' -o dist/literay.exe .
if ($LASTEXITCODE -ne 0) { throw 'build failed' }
Get-Item dist/literay.exe | Select-Object Name, @{n='MB';e={[math]::Round($_.Length/1MB,1)}}
