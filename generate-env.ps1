[CmdletBinding()]
param(
    [string]$Template = (Join-Path $PSScriptRoot ".env.example"),
    [string]$Output = (Join-Path $PSScriptRoot ".env")
)

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

if (-not (Test-Path -LiteralPath $Template -PathType Leaf)) {
    throw "Environment template not found: $Template"
}

$outputPath = [System.IO.Path]::GetFullPath($Output)
$existingValues = @{}
if (Test-Path -LiteralPath $outputPath -PathType Leaf) {
    foreach ($line in Get-Content -LiteralPath $outputPath) {
        if ($line -match '^([A-Z][A-Z0-9_]*)=(.*)$') {
            $existingValues[$matches[1]] = $matches[2]
        }
    }
}

function New-Secret {
    param([int]$Bytes = 32)

    $buffer = New-Object byte[] $Bytes
    $generator = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    try {
        $generator.GetBytes($buffer)
    }
    finally {
        $generator.Dispose()
    }
    return [Convert]::ToBase64String($buffer).
        Replace("+", "-").
        Replace("/", "_").
        TrimEnd("=")
}

$secretKeys = @(
    "POSTGRES_PASSWORD",
    "PGADMIN_DEFAULT_PASSWORD",
    "JWT_SIGNING_KEY",
    "SPENDING_TRACKER_ADMIN_PASSWORD",
    "SPENDING_TRACKER_WRITER_PASSWORD"
)

$lines = foreach ($line in Get-Content -LiteralPath $Template) {
    if ($line -notmatch '^([A-Z][A-Z0-9_]*)=(.*)$') {
        $line
        continue
    }

    $key = $matches[1]
    $templateValue = $matches[2]
    $override = [Environment]::GetEnvironmentVariable($key)

    if (-not [string]::IsNullOrEmpty($override)) {
        "$key=$override"
    }
    elseif ($existingValues.ContainsKey($key) -and
            -not [string]::IsNullOrEmpty($existingValues[$key])) {
        "$key=$($existingValues[$key])"
    }
    elseif ($secretKeys -contains $key) {
        "$key=$(New-Secret)"
    }
    else {
        "$key=$templateValue"
    }
}

$outputDirectory = Split-Path -Parent $outputPath
if (-not (Test-Path -LiteralPath $outputDirectory -PathType Container)) {
    New-Item -ItemType Directory -Path $outputDirectory -Force | Out-Null
}

$temporaryPath = "$outputPath.tmp.$PID"
try {
    [System.IO.File]::WriteAllLines(
        $temporaryPath,
        $lines,
        [System.Text.UTF8Encoding]::new($false)
    )
    Move-Item -LiteralPath $temporaryPath -Destination $outputPath -Force
}
finally {
    if (Test-Path -LiteralPath $temporaryPath) {
        Remove-Item -LiteralPath $temporaryPath -Force
    }
}

Write-Host "Created $outputPath"
