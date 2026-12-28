# Installs the VergeCloud CLI for the current user. Settings:
#   $env:VERSION      release to install, such as 1.0.0 (default: latest stable)
#   $env:INSTALL_DIR  target directory (default: %LOCALAPPDATA%\Programs\vergecloud)
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    $repo = 'vergecloud/vergecloud-cli'

    # PROCESSOR_ARCHITEW6432 is the real processor when PowerShell itself is 32-bit.
    $cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
    $arch = switch ($cpu) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        'x86' { '386' }
        default { throw "Unsupported processor: $cpu" }
    }

    $version = $env:VERSION
    if (-not $version) { $version = (Invoke-RestMethod "https://api.github.com/repos/$repo/releases/latest").tag_name }
    $version = $version -replace '^v', ''

    $dir = $env:INSTALL_DIR
    if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'Programs\vergecloud' }

    $file = "vergecloud_${version}_windows_${arch}.zip"
    $base = "https://github.com/$repo/releases/download/v$version"
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
    New-Item -ItemType Directory $tmp | Out-Null
    try {
        Write-Host "Downloading VergeCloud CLI $version (windows/$arch)"
        $zip = Join-Path $tmp $file
        $sums = Join-Path $tmp 'sums'
        Invoke-WebRequest -UseBasicParsing "$base/$file" -OutFile $zip
        Invoke-WebRequest -UseBasicParsing "$base/vergecloud_${version}_SHA256SUMS" -OutFile $sums

        $want = Get-Content $sums | ForEach-Object { , ($_ -split '\s+') } | Where-Object { $_[1] -eq $file } | ForEach-Object { $_[0] }
        if (-not $want) { throw "No checksum for $file" }
        if ((Get-FileHash $zip -Algorithm SHA256).Hash -ne $want) { throw "Checksum mismatch for $file" }

        Expand-Archive $zip (Join-Path $tmp 'out')
        New-Item -ItemType Directory -Force $dir | Out-Null
        Copy-Item -Force (Join-Path $tmp 'out/vergecloud.exe') $dir
    }
    finally {
        Remove-Item -Recurse -Force $tmp
    }
    Write-Host "Installed $(Join-Path $dir 'vergecloud.exe')"

    if (($env:Path -split ';') -notcontains $dir) {
        # Read the raw value: the usual API expands %VARIABLES% and would save them expanded.
        $path = (Get-Item 'HKCU:\Environment').GetValue('Path', '', 'DoNotExpandEnvironmentNames')
        if (($path -split ';') -notcontains $dir) {
            $path = (@($path.TrimEnd(';'), $dir) | Where-Object { $_ }) -join ';'
            Set-ItemProperty 'HKCU:\Environment' Path $path -Type ExpandString
            # Any change through this API tells running programs to reload the environment.
            [Environment]::SetEnvironmentVariable('VERGECLOUD_INSTALL_REFRESH', $null, 'User')
        }
        $env:Path += ";$dir"
    }
    Write-Host 'Run: vergecloud login'
}
