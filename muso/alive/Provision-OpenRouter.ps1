param(
  [Parameter(Mandatory=$true)] [string] $EchoHost,
  [Parameter(Mandatory=$true)] [string] $IdentityFile,
  [Parameter(Mandatory=$true)] [string] $KnownHosts
)
# Run interactively. The key is never printed, stored on Windows, or passed in process arguments.
if ($EchoHost -notmatch '^[A-Za-z0-9][A-Za-z0-9.:-]{0,252}$') { throw 'Invalid device host' }
$secure = Read-Host 'Clave dedicada de OpenRouter para Muso' -AsSecureString
$ptr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secure)
try {
  $value = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ptr)
  if ($value -notmatch '^sk-or-v1-[a-zA-Z0-9_-]{30,128}$') { throw 'No parece una clave de OpenRouter' }
  $remote = 'set -eu; umask 077; d=/data/techo5-linux/muso-alive; test -d "$d"; tmp=$(mktemp "$d"/.openrouter.XXXXXXXX); trap "rm -f -- $tmp" EXIT HUP INT TERM; tr -d "\r\n" > "$tmp"; grep -Eq "^sk-or-v1-[a-zA-Z0-9_-]{30,128}$" "$tmp"; chmod 600 "$tmp"; mv -f "$tmp" "$d/openrouter.key"'
  $value | & ssh.exe -T -o BatchMode=yes -o StrictHostKeyChecking=yes "-oUserKnownHostsFile=$KnownHosts" -i $IdentityFile "root@$EchoHost" $remote
  if ($LASTEXITCODE -ne 0) { throw 'No se guardó la clave en el Echo' }
  Write-Host 'Clave guardada en el Echo. No se envió a GitHub.'
} finally {
  [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ptr)
  $value = $null
  $secure.Dispose()
}
