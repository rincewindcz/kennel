param([Parameter(Mandatory)][string]$Index,[string]$Root="$env:LOCALAPPDATA\GA36-Saves")
$ErrorActionPreference='Stop'
$names=[Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
foreach($line in [IO.File]::ReadLines((Resolve-Path -LiteralPath $Index).Path)){
 $parts=$line.Split([char]9)
 if($parts.Length -ne 2 -or $parts[1] -notmatch '^[^.][^\\/:*?"<>|]*\.srm$' -or $parts[1] -match '\.sync-conflict-' -or !$names.Add($parts[1])){throw "Invalid or duplicate index entry"}
}
if(!$names.Count){throw 'Empty index'}
$out=Join-Path $Root 'allowed.txt'
$tmp=$out+'.'+[guid]::NewGuid().ToString('N')
[IO.File]::WriteAllLines($tmp,[string[]]$names)
if([IO.File]::Exists($out)){[IO.File]::Replace($tmp,$out,$out+'.'+[guid]::NewGuid().ToString('N')+'.bak')}else{[IO.File]::Move($tmp,$out)}
Write-Host "Allowed save names: $($names.Count)"
