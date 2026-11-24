# Non-admin UI preview build (can't connect: TUN needs admin). For screenshots/UI work.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User') + ';' + "$env:USERPROFILE\go\bin"
$tags = 'with_gvisor,with_quic,with_utls,badlinkname,tfogo_checklinkname0'
go run ./build/mkicon build/literay.ico
rsrc -manifest build/preview.manifest -ico build/literay.ico -arch amd64 -o rsrc_windows_amd64.syso
New-Item -ItemType Directory -Force dist-preview | Out-Null
try { go build -trimpath -tags $tags -ldflags '-s -w -H windowsgui -checklinkname=0' -o dist-preview/literay.exe . }
finally { Remove-Item rsrc_windows_amd64.syso, build/literay.ico -ErrorAction SilentlyContinue }
if ($LASTEXITCODE -ne 0) { throw 'build failed' }
