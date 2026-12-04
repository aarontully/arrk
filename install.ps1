$ErrorActionPreference = 'Stop'

$machine = $env:PROCESSOR_ARCHITEW6432
if ([string]::IsNullOrWhiteSpace($machine)) {
    $machine = $env:PROCESSOR_ARCHITECTURE
}

switch ($machine.ToUpperInvariant()) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { throw "Unsupported processor architecture: $machine" }
}

$asset = "arrk_windows_$arch.zip"
$baseUrl = 'https://github.com/aarontully/arrk/releases/latest/download'
$tempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("arrk-install-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tempDir | Out-Null

try {
    $archivePath = Join-Path $tempDir $asset
    $checksumsPath = Join-Path $tempDir 'checksums.txt'
    Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/$asset" -OutFile $archivePath
    Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/checksums.txt" -OutFile $checksumsPath

    $expectedHash = $null
    foreach ($line in Get-Content -LiteralPath $checksumsPath) {
        $parts = $line.Trim() -split '\s+', 2
        if ($parts.Count -eq 2 -and $parts[1].TrimStart('*') -eq $asset) {
            $expectedHash = $parts[0]
            break
        }
    }
    if ([string]::IsNullOrWhiteSpace($expectedHash)) {
        throw "No checksum found for $asset in the release."
    }

    $actualHash = (Get-FileHash -LiteralPath $archivePath -Algorithm SHA256).Hash
    if ($expectedHash -ine $actualHash) {
        throw 'The downloaded arrk archive failed its SHA-256 check.'
    }

    $unpackDir = Join-Path $tempDir 'unpacked'
    Expand-Archive -LiteralPath $archivePath -DestinationPath $unpackDir
    $binaryPath = Join-Path $unpackDir 'arrk.exe'
    if (-not (Test-Path -LiteralPath $binaryPath -PathType Leaf)) {
        throw 'The release archive did not contain arrk.exe.'
    }

    $installDir = $env:INSTALL_DIR
    if ([string]::IsNullOrWhiteSpace($installDir)) {
        $installDir = Join-Path $env:LOCALAPPDATA 'Programs\arrk'
    }
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
    Copy-Item -LiteralPath $binaryPath -Destination (Join-Path $installDir 'arrk.exe') -Force

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $pathEntries = @($userPath -split ';' | Where-Object { -not [string]::IsNullOrWhiteSpace($_) })
    $alreadyOnPath = $false
    foreach ($entry in $pathEntries) {
        if ([string]::Equals($entry.TrimEnd('\'), $installDir.TrimEnd('\'), [StringComparison]::OrdinalIgnoreCase)) {
            $alreadyOnPath = $true
            break
        }
    }
    if (-not $alreadyOnPath) {
        $updatedPath = if ([string]::IsNullOrWhiteSpace($userPath)) { $installDir } else { "$userPath;$installDir" }
        [Environment]::SetEnvironmentVariable('Path', $updatedPath, 'User')
        $env:Path = "$installDir;$env:Path"
        Write-Host "Added $installDir to your user PATH. Open a new terminal to use it there."
    }

    Write-Host "Installed arrk to $(Join-Path $installDir 'arrk.exe')"
}
finally {
    Remove-Item -LiteralPath $tempDir -Recurse -Force -ErrorAction SilentlyContinue
}
