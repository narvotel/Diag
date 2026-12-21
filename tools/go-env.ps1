$homeDir = Split-Path $PSScriptRoot
Set-Location $homeDir
if (!(Get-Command go -ErrorAction SilentlyContinue)) { $env:Path="$homeDir/../SDK/.tools/win/go/bin;"+$env:Path }
$env:GOWORK='off'
$env:GOFLAGS='-mod=readonly'
$env:GOCACHE="$homeDir/.build/gocache"
$env:GOPATH="$homeDir/.build/gopath"
$env:GOTOOLCHAIN='local'
if (!$env:GOPROXY) { $env:GOPROXY='https://proxy.golang.org' }
