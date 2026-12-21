$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
foreach ($lib in @('model-canvas','studio-vue')) {
  $root = Join-Path $PSScriptRoot "../SDK/vue/packages/$lib"
  $dest = Join-Path $PSScriptRoot ".deps/$lib"
  if (!(Test-Path "$root/dist/index.js")) { throw "Missing SDK distribution $lib" }
  New-Item -ItemType Directory -Force -Path "$dest/dist" | Out-Null
  Copy-Item "$root/dist/*" "$dest/dist" -Recurse -Force
  foreach ($f in 'package.json','theme.css','THIRD_PARTY_LICENSES.txt','LICENSE') {
    if (Test-Path "$root/$f") {Copy-Item "$root/$f" $dest -Force}
  }
}
