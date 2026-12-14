$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '../..')
try {
    $version = [regex]::Match((Get-Content cmd/relay/main.go -Raw), 'const version = "([0-9.]+)"').Groups[1].Value
    if (-not $version) { throw 'Cannot determine the release version' }
    $output = Join-Path (Get-Location) 'build/windows'
    dotnet publish desktop/windows/AI-Relay.csproj -c Release -r win-x64 --self-contained -p:Version=$version -o $output
    if ($LASTEXITCODE -ne 0) { throw 'Windows desktop build failed' }
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    go build -trimpath -o (Join-Path $output 'relay.exe') ./cmd/relay
    if ($LASTEXITCODE -ne 0) { throw 'Windows Relay build failed' }
    $compiler = Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6/ISCC.exe'
    & $compiler "/DAppVersion=$version" 'desktop/windows/setup.iss'
    if ($LASTEXITCODE -ne 0) { throw 'Windows installer build failed' }
} finally {
    Pop-Location
}
