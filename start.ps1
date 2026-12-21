param(
  [int] $Port=9317,
  [string] $Data='var/current',
  [string] $Sources='',
  [string] $Python='python',
  [string] $AllowSourceExport='',
  [switch] $Example,
  [switch] $Build
)
$ErrorActionPreference='Stop'
. "$PSScriptRoot/tools/go-env.ps1"
if ($Build -or !(Test-Path 'web/dist/index.html')) {
  & ./prepare.ps1
  Push-Location web
  try {
    pnpm install --frozen-lockfile
    if ($LASTEXITCODE) {throw 'pnpm install failed'}
    pnpm build
    if ($LASTEXITCODE) {throw 'web build failed'}
  } finally {Pop-Location}
}
$exe=Join-Path $PSScriptRoot ".build/diag-$Port.exe"
go build -o $exe .
if ($LASTEXITCODE) {throw 'go build failed'}
$parameters=@('-port',$Port,'-data',$Data,'-python',$Python)
if ($Example) {$parameters+='-example'}
if ($Sources) {$parameters+=@('-sources',$Sources)}
if ($AllowSourceExport) {$parameters+=@('-allow-source-export',$AllowSourceExport)}
& $exe @parameters
