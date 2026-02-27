function oo {
    param([Parameter(ValueFromRemainingArguments = $true)] [string[]]$Args)

    $cmd = ($Args -join ' ')
    $output = Invoke-Expression $cmd 2>&1 | Out-String
    $exitCode = if ($LASTEXITCODE -ne $null) { $LASTEXITCODE } else { 0 }

    $output
    $output | oops hook log -shell powershell -cmd $cmd -cwd $PWD.Path -exit $exitCode -out -

    if ($exitCode -ne 0) {
        $global:LASTEXITCODE = $exitCode
    }
}
