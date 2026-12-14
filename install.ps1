# SIAAS CLI bootstrap. PowerShell 5.1+; no administrator privileges or product install.
# Recognize this file's own invocation, not the caller of Invoke-Expression.
$siaasCliFileInvocation = ($MyInvocation.MyCommand -is [System.Management.Automation.ExternalScriptInfo] -and $MyInvocation.InvocationName -ne '.' -and $MyInvocation.MyCommand.ScriptBlock.Ast.EndBlock.Statements[0].Extent.Text.StartsWith('$siaasCliFileInvocation ='))
& {
$InstallDir = ''
$PathMode = ''
$DefaultDestination = $false
$FromDir = ''
$Help = $false
$ErrorActionPreference = 'Stop'
$siaasInstallState = @{Code = 1}
$stage = $null
$lockStream = $null
$lockPath = $null
$oldTLS = [Net.ServicePointManager]::SecurityProtocol
function Fail([int]$Code, [string]$Message) {
    $siaasInstallState.Code = $Code
    throw [InvalidOperationException]::new($Message)
}
function Test-TrustedReleaseUri([Uri]$Uri) {
    return ($Uri.OriginalString -cmatch '^https://(github\.com|release-assets\.githubusercontent\.com|objects\.githubusercontent\.com)(:443)?/' -and
        $Uri.OriginalString -notmatch '[\s\x00-\x1f\x7f\\#]' -and $Uri.Scheme -eq 'https' -and $Uri.Port -eq 443 -and -not $Uri.UserInfo -and -not $Uri.Fragment -and
        $Uri.Host -in @('github.com', 'release-assets.githubusercontent.com', 'objects.githubusercontent.com'))
}
function Assert-NoReparsePoint([string]$Path) {
    # GetAttributes inspects dangling reparse entries too; Exists follows targets.
    try { $attributes = [IO.File]::GetAttributes($Path) }
    catch [IO.FileNotFoundException] { return }
    catch [IO.DirectoryNotFoundException] { return }
    if (($attributes -band [IO.FileAttributes]::ReparsePoint) -ne 0) { Fail 6 'Reparse-point install paths are refused. Choose a private real directory.' }
}
function Set-InternetZone([string]$Path) {
    # Raw HTTP streams do not automatically attach Mark-of-the-Web. Do not lose
    # the OS's opportunity to assess a new Internet-sourced executable.
    try { Set-Content -LiteralPath $Path -Stream Zone.Identifier -Value "[ZoneTransfer]`r`nZoneId=3" -Encoding ASCII -ErrorAction Stop }
    catch { Fail 6 'Cannot retain Internet-origin security metadata. Use a private local filesystem supporting NTFS alternate streams.' }
}
function Get-Artifact([string]$Name, [string]$Destination, [long]$Limit, [string]$URL) {
    if ($FromDir) {
        $source = [IO.Path]::Combine($FromDir, $Name)
        if (-not [IO.File]::Exists($source)) { Fail 7 'Required local release artifact is missing. Build CLI artifacts first.' }
        if (([IO.File]::GetAttributes($source) -band [IO.FileAttributes]::ReparsePoint) -ne 0) { Fail 6 'Symlink release artifacts are refused.' }
        if (([IO.FileInfo]$source).Length -gt $Limit) { Fail 6 'Release artifact exceeds its permitted size.' }
        [IO.File]::Copy($source, $Destination, $false)
        return
    }
    $uri = [Uri]$URL
    for ($redirect = 0; $redirect -le 5; $redirect++) {
        if (-not (Test-TrustedReleaseUri $uri)) {
            Fail 6 'Untrusted release redirect refused.'
        }
        $request = [Net.HttpWebRequest]::Create($uri)
        $request.AllowAutoRedirect = $false
        $request.Timeout = 30000
        $request.ReadWriteTimeout = 30000
        $request.UserAgent = 'SIAAS-CLI-Bootstrap/1'
        try { $response = $request.GetResponse() }
        catch { Fail 7 'CLI release unavailable or download failed. Check release access/network or use local fixtures; remote installation is not guaranteed before publication.' }
        try {
            if ([int]$response.StatusCode -in @(301,302,303,307,308)) {
                if ($redirect -eq 5) { Fail 7 'Too many release redirects. Existing CLI preserved.' }
                if (-not $response.Headers['Location'] -or $response.Headers['Location'] -match '[\s\x00-\x1f\x7f\\#]') { Fail 6 'Untrusted release redirect refused.' }
                $uri = [Uri]::new($uri, $response.Headers['Location'])
                continue
            }
            if ([int]$response.StatusCode -ne 200) { Fail 7 'Release server returned an unexpected response.' }
            if ($response.ContentLength -gt $Limit) { Fail 6 'Release artifact exceeds its permitted size.' }
            $inputStream = $response.GetResponseStream()
            $outputStream = [IO.File]::Open($Destination, [IO.FileMode]::CreateNew)
            try {
                $buffer = New-Object byte[] 65536
                $total = 0L
                $timer = [Diagnostics.Stopwatch]::StartNew()
                while (($count = $inputStream.Read($buffer, 0, $buffer.Length)) -gt 0) {
                    $total += $count
                    if ($total -gt $Limit) { Fail 6 'Release artifact exceeds its permitted size.' }
                    if ($timer.Elapsed.TotalSeconds -gt 180) { Fail 7 'Download deadline exceeded. Existing CLI preserved; retry later.' }
                    $outputStream.Write($buffer, 0, $count)
                }
            } finally { $outputStream.Dispose(); $inputStream.Dispose() }
            return
        } finally { $response.Dispose() }
    }
    Fail 7 'Too many release redirects. Existing CLI preserved.'
}
# Preserve the raw user PATH, registry type, existing order and variable references.
function Test-PathEntry([string]$Value, [string]$Directory) {
    foreach ($entry in $Value.Split(';')) {
        $expanded = [Environment]::ExpandEnvironmentVariables($entry.Trim().Trim('"')).TrimEnd('\','/')
        if ([string]::Equals($expanded, $Directory, [StringComparison]::OrdinalIgnoreCase)) { return $true }
    }
    return $false
}
function Add-CliUserPath([string]$Directory) {
    if ($Directory -match '[;%]') { Fail 6 'CLI installed; directory cannot safely be added to PATH.' }
    $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment')
    try {
        $raw = $key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
        if ($raw -isnot [string]) { Fail 6 'CLI installed; unexpected user PATH type.' }
        $kind = if ($key.GetValueNames() -contains 'Path') { $key.GetValueKind('Path') } else { [Microsoft.Win32.RegistryValueKind]::String }
        if ($kind -notin @([Microsoft.Win32.RegistryValueKind]::String,[Microsoft.Win32.RegistryValueKind]::ExpandString)) { Fail 6 'CLI installed; unexpected user PATH type.' }
        if (-not (Test-PathEntry $raw $Directory)) {
            $next = if (-not $raw -or $raw.EndsWith(';')) { $raw + $Directory } else { $raw + ';' + $Directory }
            if ($next.Length -gt 32767) { Fail 6 'CLI installed; user PATH is too long.' }
            $key.SetValue('Path', $next, $kind)
        }
    } finally { $key.Dispose() }
    if (-not (Test-PathEntry ([string]$env:Path) $Directory)) {
        $env:Path = if (-not $env:Path -or $env:Path.EndsWith(';')) { $env:Path + $Directory } else { $env:Path + ';' + $Directory }
    }
    Write-Output 'SIAAS CLI directory is on user and current process PATH.'
    try {
        if (-not ('SiaasCli.EnvironmentNotification' -as [type])) {
            Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
namespace SiaasCli {
    public static class EnvironmentNotification {
        [DllImport("user32.dll", CharSet=CharSet.Unicode, SetLastError=true)]
        public static extern IntPtr SendMessageTimeout(IntPtr hWnd, uint msg, UIntPtr wParam, string lParam, uint flags, uint timeout, out UIntPtr result);
    }
}
'@
        }
        $notification = [UIntPtr]::Zero
        $null = [SiaasCli.EnvironmentNotification]::SendMessageTimeout([IntPtr]0xffff, 0x1a, [UIntPtr]::Zero, 'Environment', 2, 1000, [ref]$notification)
    } catch { Write-Output 'User PATH saved; restart the terminal launcher or sign out if needed.' }
    $command = Get-Command siaas -ErrorAction SilentlyContinue
    if ($command -and ($command.CommandType -ne 'Application' -or -not [string]::Equals($command.Source, (Join-Path $Directory 'siaas.exe'), [StringComparison]::OrdinalIgnoreCase))) {
        Write-Output 'Another command named siaas takes precedence. Use the installed executable directly; existing PATH order was preserved.'
    }
}
try {
    # Parse manually so PowerShell's parameter binder cannot echo unknown secret arguments.
    for ($index = 0; $index -lt $args.Count; $index++) {
        switch ($args[$index]) {
            { $_ -in @('-AddToPath','-NoPath') } {
                if ($PathMode) { Fail 2 'Use only one PATH option.' }
                $PathMode = [string]$_
            }
            '-Help' { if ($args.Count -ne 1) { Fail 2 'Use -Help alone.' }; $Help = $true }
            { $_ -in @('-InstallDir','-FromDir') } {
                $option = $args[$index]
                $index++
                if ($index -ge $args.Count -or -not $args[$index]) { Fail 2 'An option value is missing. Use -Help.' }
                if ($option -eq '-InstallDir') { $InstallDir = [string]$args[$index] } else { $FromDir = [string]$args[$index] }
            }
            default { Fail 2 'Unsupported arguments. Use -Help. No product argument is accepted.' }
        }
    }
    if ($Help) {
        Write-Output 'Usage: .\install.ps1 [-InstallDir ABSOLUTE_PATH] [-FromDir LOCAL_RELEASE_DIRECTORY] [-AddToPath | -NoPath]'
        Write-Output 'Installs SIAAS CLI itself; no product version is required. -FromDir explicitly trusts local metadata.'
        $siaasInstallState.Code = 0
    } else {
        if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) { Fail 2 'This bootstrap requires Windows. Use install.sh on Linux or macOS.' }
        $machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
        $arch = switch ($machine) { 'AMD64' { 'amd64' } 'ARM64' { 'arm64' } default { Fail 2 'Supported Windows architectures are x64 and arm64.' } }
        if (-not $InstallDir) { $InstallDir = $env:SIAAS_CLI_INSTALL_DIR }
        if (-not $InstallDir) {
            $DefaultDestination = $true
            if (-not $env:LOCALAPPDATA) { Fail 2 'LOCALAPPDATA is unavailable. Choose an explicit user-owned install directory.' }
            $InstallDir = [IO.Path]::Combine($env:LOCALAPPDATA, 'SIAAS CLI', 'bin')
        }
        if ($InstallDir -notmatch '^[A-Za-z]:[\\/]' -or $InstallDir -match '[\x00-\x1f\x7f]' -or $InstallDir -match '(^|[\\/])\.{1,2}([\\/]|$)') {
            Fail 2 'Use an absolute local-volume directory without control characters or dot components.'
        }
        # Refuse NTFS alternate streams and Windows normalization/device aliases.
        foreach ($component in $InstallDir.Substring(3).Split([char[]]'\/')) {
            if ($component -match '[:<>"|?*]' -or $component -match '[ .]$' -or $component -match '^(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(\.|$)') { Fail 2 'Ambiguous Windows path components are refused. Choose a private real directory.' }
        }
        $InstallDir = [IO.Path]::GetFullPath($InstallDir).TrimEnd('\','/')
        if ($InstallDir.Length -le 3) { Fail 2 'Installing at a volume root is refused.' }
        $cursor = $InstallDir
        while ($cursor) {
            Assert-NoReparsePoint $cursor
            $parent = [IO.Directory]::GetParent($cursor)
            $cursor = if ($parent) { $parent.FullName } else { $null }
        }
        [void][IO.Directory]::CreateDirectory($InstallDir)
        $lockPath = [IO.Path]::Combine($InstallDir, '.siaas-cli-install.lock')
        try { $lockStream = [IO.File]::Open($lockPath, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write, [IO.FileShare]::None) }
        catch { Fail 4 'Installation locked or directory unwritable. Wait for the installer; after interruption confirm it has exited before removing only .siaas-cli-install.lock.' }
        $stage = [IO.Path]::Combine($InstallDir, '.siaas-cli-stage.' + [Guid]::NewGuid().ToString('N'))
        [void][IO.Directory]::CreateDirectory($stage)
        $target = [IO.Path]::Combine($InstallDir, 'siaas.exe')
        if ([IO.Directory]::Exists($target)) { Fail 6 'Existing siaas.exe is a directory. Inspect it without deleting application data.' }
        Assert-NoReparsePoint $target
        [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
        $base = 'https://github.com/siaas-software/siaas-cli/releases'
        $manifest = [IO.Path]::Combine($stage, 'manifest')
        Get-Artifact 'cli-release-v1.txt' $manifest 65536 "$base/latest/download/cli-release-v1.txt"
        $lines = [IO.File]::ReadAllLines($manifest)
        if ($lines.Length -lt 2 -or $lines[0] -cnotmatch '^siaas-cli-release-v1 ((?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))$') { Fail 6 'Invalid release metadata schema/version.' }
        $version = $Matches[1]
        $selected = @()
        $seen = @()
        foreach ($line in $lines[1..($lines.Length-1)]) {
            $fields = $line.Split(' ')
            if ($fields.Length -ne 5 -or ($fields[0]+'/'+$fields[1]) -cnotin @('linux/amd64','linux/arm64','darwin/amd64','darwin/arm64','windows/amd64','windows/arm64')) { Fail 6 'Invalid release platform entry.' }
            $pair = $fields[0]+'/'+$fields[1]
            if ($pair -cin $seen) { Fail 7 'Release contains duplicate platform entries. Existing CLI preserved.' }
            $seen += $pair
            $suffix = if ($fields[0] -eq 'windows') { '.exe' } else { '' }
            if ($fields[2] -cne "siaas-cli_${version}_$($fields[0])_$($fields[1])$suffix" -or $fields[3] -cnotmatch '^[a-f0-9]{64}$' -or $fields[4] -notmatch '^[1-9][0-9]{0,8}$') { Fail 6 'Invalid release artifact metadata.' }
            if ($fields[0] -eq 'windows' -and $fields[1] -eq $arch) { $selected += ,$fields }
        }
        if ($selected.Count -ne 1) { Fail 7 'Release has no unique artifact for this platform. Existing CLI preserved.' }
        $artifact = $selected[0][2]; $expected = $selected[0][3]; $bytes = [long]$selected[0][4]
        if ($bytes -gt 100000000) { Fail 6 'CLI artifact is unexpectedly large.' }
        $candidate = [IO.Path]::Combine($stage, 'candidate.exe')
        Get-Artifact $artifact $candidate $bytes "$base/download/v$version/$artifact"
        if (([IO.FileInfo]$candidate).Length -ne $bytes -or (Get-FileHash -LiteralPath $candidate -Algorithm SHA256).Hash.ToLowerInvariant() -cne $expected) { Fail 6 'Artifact checksum/size verification failed. Existing CLI preserved; obtain a fresh verified release.' }
        if (-not $FromDir) { Set-InternetZone $candidate }
        if ([IO.File]::Exists($target) -and (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash.ToLowerInvariant() -ceq $expected) {
            Write-Output 'SIAAS CLI is already installed with identical verified bytes.'
        } elseif ([IO.File]::Exists($target)) {
            $backup = [IO.Path]::Combine($InstallDir, 'siaas.exe.backup.' + [Guid]::NewGuid().ToString('N'))
            # Never fall back to delete-then-move. Unsupported filesystems fail safely.
            [IO.File]::Replace($candidate, $target, $backup)
            Write-Output "Installed SIAAS CLI $version. Previous executable retained as siaas.exe.backup.*."
        } else {
            [IO.File]::Move($candidate, $target)
            Write-Output "Installed SIAAS CLI $version. No SIAAS product was installed."
        }
        if ($PathMode -eq '-AddToPath' -or (-not $PathMode -and $DefaultDestination -and -not $FromDir)) {
            try { Add-CliUserPath $InstallDir }
            catch { Fail 6 'CLI executable installed; user PATH update failed. Invoke siaas.exe directly or configure PATH manually.' }
        } else {
            Write-Output 'Add the selected directory to your user PATH manually, or invoke its siaas.exe directly.'
        }
        $siaasInstallState.Code = 0
    }
} catch {
    # Only our fixed messages are printable; native exceptions may include secrets/paths.
    $message = if ($_.Exception -is [InvalidOperationException] -and $siaasInstallState.Code -ne 1) { $_.Exception.Message } else { 'Installation failed. Existing CLI/backup preserved. Close CLI processes, check permissions/free space and use a private user directory; retry after inspection.' }
    if ($siaasInstallState.Code -eq 1) { $siaasInstallState.Code = 6 }
    [Console]::Error.WriteLine('siaas installer: ' + $message)
} finally {
    [Net.ServicePointManager]::SecurityProtocol = $oldTLS
    if ($stage -and [IO.Directory]::Exists($stage)) { try { [IO.Directory]::Delete($stage, $true) } catch { [Console]::Error.WriteLine('Inspect the remaining .siaas-cli-stage directory after the installer exits.'); if ($siaasInstallState.Code -eq 0) { $siaasInstallState.Code = 6 } } }
    if ($lockStream) {
        $lockStream.Dispose()
        try { [IO.File]::Delete($lockPath) } catch { [Console]::Error.WriteLine('Installer lock remains; inspect it before retrying.'); if ($siaasInstallState.Code -eq 0) { $siaasInstallState.Code = 6 } }
    }
}
$global:LASTEXITCODE = $siaasInstallState.Code
} @args
if ($siaasCliFileInvocation) { exit $global:LASTEXITCODE }
Remove-Variable siaasCliFileInvocation -ErrorAction SilentlyContinue

# MIT License
#
# Copyright (c) 2026 Davide Abbatiello
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in all
# copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.
