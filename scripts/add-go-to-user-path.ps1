# Appends c:\go\bin to the current user's PATH if missing (run once).
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (-not $userPath) { $userPath = '' }
if ($userPath -notmatch '(?i)c:\\go\\bin(;|$)') {
    [Environment]::SetEnvironmentVariable(
        'Path',
        ($userPath.TrimEnd(';') + ';c:\go\bin'),
        'User'
    )
    Write-Host 'OK: Added c:\go\bin to User PATH. Restart the terminal (or Cursor) for `where go` to work.'
} else {
    Write-Host 'OK: c:\go\bin is already in User PATH.'
}
