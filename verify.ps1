param([string]$Examples='')
$ErrorActionPreference='Stop'
. "$PSScriptRoot/tools/go-env.ps1"
& ./prepare.ps1
New-Item -ItemType Directory -Force -Path .local/native | Out-Null
$oldExamples=$env:DIAG_BEHAVIOR_FIXTURES
try {
  $env:DIAG_BEHAVIOR_FIXTURES=$Examples
  go vet ./...
  if ($LASTEXITCODE) {throw 'go vet failed'}
  go test -count=1 -race -v ./...
  if ($LASTEXITCODE) {throw 'go tests failed'}
  go build -o .build/diag-test.exe .
  if ($LASTEXITCODE) {throw 'go build failed'}
  python -X utf8 -B tools/check_offline.py
  if ($LASTEXITCODE) {throw 'standalone execution failed'}
} finally {$env:DIAG_BEHAVIOR_FIXTURES=$oldExamples}
Push-Location web
try {
  pnpm install --frozen-lockfile
  if ($LASTEXITCODE) {throw 'pnpm install failed'}
  pnpm build
  if ($LASTEXITCODE) {throw 'frontend tests failed'}
  pnpm exec playwright test
  if ($LASTEXITCODE) {throw 'browser test failed'}
} finally {Pop-Location}
