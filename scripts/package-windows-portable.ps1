# Packages the Windows portable build as a zip with portable mode enabled.
$ErrorActionPreference = "Stop"
$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$bin = Join-Path $root "build\windows-amd64"
$exe = Join-Path $bin "Plume Launcher.exe"
if (-not (Test-Path -LiteralPath $exe)) {
  throw "missing $exe. Build the Windows app first."
}
$version = (Get-Content (Join-Path $root "mygo.json") -Raw | ConvertFrom-Json).version
$name = "plume-launcher-$version-windows-x86_64-portable"
$stage = Join-Path ([IO.Path]::GetTempPath()) ("$name-" + [Guid]::NewGuid().ToString("N"))
$folder = Join-Path $stage $name
New-Item -ItemType Directory -Force -Path $folder | Out-Null
try {
  Copy-Item -LiteralPath $exe -Destination (Join-Path $folder "Plume Launcher.exe")
  Copy-Item -LiteralPath (Join-Path $bin "icon.png") -Destination (Join-Path $folder "icon.png")
  Copy-Item -LiteralPath (Join-Path $root "LICENSE") -Destination (Join-Path $folder "LICENSE")
  New-Item -ItemType File -Path (Join-Path $folder "portable.txt") | Out-Null
  $out = Join-Path $bin "$name.zip"
  if (Test-Path -LiteralPath $out) { Remove-Item -LiteralPath $out -Force }
  Compress-Archive -Path $folder -DestinationPath $out
}
finally {
  Remove-Item -LiteralPath $stage -Recurse -Force -ErrorAction SilentlyContinue
}
Write-Output "Portable zip: $out"