# 构建本仓库所有 Windows 服务二进制到 bin/，不要输出到仓库根目录。
$ErrorActionPreference = 'Stop'

$root = (Resolve-Path "$PSScriptRoot\..").Path
$bin = Join-Path $root 'bin'
New-Item -ItemType Directory -Force $bin | Out-Null

$services = @(
  'base',
  'assets',
  'catalog',
  'gacha',
  'gateway',
  'identity',
  'marketing',
  'ops',
  'task',
  'trade',
  'admin-gateway'
)

Push-Location $root
try {
  foreach ($service in $services) {
    $pkg = Join-Path $root "apps\$service"
    if (-not (Test-Path $pkg)) {
      Write-Host "skip $service (not found)"
      continue
    }
    Write-Host "building $service -> bin\$service.exe"
    go build -o (Join-Path $bin "$service.exe") "./apps/$service"
    if ($LASTEXITCODE -ne 0) {
      throw "build $service failed"
    }
  }
} finally {
  Pop-Location
}

Write-Host "done: $bin"
