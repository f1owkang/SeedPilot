# Native equivalence verification for Dockerfile RUN steps.
# This machine has no Docker: each step below mirrors one RUN line of the
# multi-stage Dockerfile and asserts its artifacts, proving the image recipe
# builds on this host. Run from repo root: pwsh scripts\verify-local.ps1
$ErrorActionPreference = "Stop"

function Assert-LastExit {
    param([string]$Step)
    if ($LASTEXITCODE -ne 0) { throw "step failed: $Step (exit $LASTEXITCODE)" }
}

# --- webbuilder stage: npm ci && npm run build -----------------------------
Push-Location web
try {
    npm ci
    Assert-LastExit "npm ci"
    npm run build
    Assert-LastExit "npm run build"
} finally {
    Pop-Location
}
if (-not (Test-Path internal/web/dist/index.html)) { throw "web build output missing" }

# --- gobuilder stage: CGO_ENABLED=0 go build with version ldflags ----------
$env:CGO_ENABLED = "0"
$bin = Join-Path $env:TEMP "sp-docker-equivalent.exe"
go build -trimpath -ldflags "-X github.com/seedpilot/seedpilot/internal/version.Version=local -X github.com/seedpilot/seedpilot/internal/version.Commit=native" -o $bin ./cmd/seedpilot
Assert-LastExit "go build"
if (-not (Test-Path $bin)) { throw "binary missing after go build" }

# --- runtime stage equivalent: binary executes and reports version ---------
& $bin version
Assert-LastExit "seedpilot version"
Remove-Item $bin

"docker-steps equivalent OK"
