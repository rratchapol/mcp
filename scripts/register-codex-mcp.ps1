param(
    [string]$DatabaseUrl = $env:DATABASE_URL
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($DatabaseUrl)) {
    throw "DATABASE_URL is required"
}

$projectRoot = Split-Path -Parent $PSScriptRoot
$binaryDirectory = Join-Path $projectRoot "bin"
$binaryPath = Join-Path $binaryDirectory "go-notes-mcp.exe"

New-Item -ItemType Directory -Force $binaryDirectory | Out-Null

Push-Location $projectRoot
try {
    go build -o $binaryPath ./cmd/mcp
}
finally {
    Pop-Location
}

# The desktop app can write service_tier = "default", while some CLI builds
# currently accept only fast/flex. This override applies to this command only.
codex -c 'service_tier="fast"' mcp add go-notes `
    --env "DATABASE_URL=$DatabaseUrl" `
    -- $binaryPath

Write-Output "Registered Codex MCP server: go-notes"
Write-Output "Start a new Codex session before using its tools."
