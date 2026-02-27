# Oops auto history hook for PowerShell
# Uses PSReadLine AddToHistoryHandler (correct & stable)
# Compatible with Windows PowerShell 5.1 and PowerShell 7+

# ------------------------------------------------------------
# Resolve oops executable
# ------------------------------------------------------------

$script:OopsCliPath = $null

$oopsCmd = Get-Command oops -ErrorAction SilentlyContinue
if ($oopsCmd) {
    $script:OopsCliPath = $oopsCmd.Source
} else {
    $repoLocalExe = Join-Path $PSScriptRoot "..\..\oops.exe"
    if (Test-Path $repoLocalExe) {
        $script:OopsCliPath = (Resolve-Path $repoLocalExe).Path
    }
}

if (-not $script:OopsCliPath) {
    Write-Verbose "[oops] oops executable not found, history hook disabled"
    return
}

# ------------------------------------------------------------
# Ensure PSReadLine is available
# ------------------------------------------------------------

if (-not (Get-Module -Name PSReadLine -ListAvailable)) {
    Write-Verbose "[oops] PSReadLine not available, history hook disabled"
    return
}

Import-Module PSReadLine -ErrorAction SilentlyContinue

# ------------------------------------------------------------
# Prevent double installation
# ------------------------------------------------------------

if ($script:OopsHistoryHookInstalled) {
    return
}
$script:OopsHistoryHookInstalled = $true

# ------------------------------------------------------------
# Install history hook
# ------------------------------------------------------------

Set-PSReadLineOption -AddToHistoryHandler {
    param([string]$line)

    # Ignore empty or whitespace-only commands
    if ([string]::IsNullOrWhiteSpace($line)) {
        return $true
    }

    # Prevent self-trigger (all common forms)
    if ($line -match '^\s*(\.\\)?oops(\.exe)?\s+hook\s+log\b') {
        return $true
    }

    # Determine exit status (best-effort)
    $exitCode = if ($global:LASTEXITCODE -ne $null) {
        $global:LASTEXITCODE
    } elseif ($?) {
        0
    } else {
        1
    }

    # Current working directory (provider-safe)
    $cwd = (Get-Location).ProviderPath

    try {
        & $script:OopsCliPath hook log `
            -shell powershell `
            -cmd $line `
            -cwd $cwd `
            -exit $exitCode `
            | Out-Null
    } catch {
        # Never break the shell
    }

    # Returning $true means "allow this command into history"
    return $true
}

# Optional: user-visible confirmation (safe to remove)
Write-Verbose "[oops] PowerShell history hook installed"