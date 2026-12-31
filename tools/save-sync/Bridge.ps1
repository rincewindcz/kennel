param([string]$Root="$env:LOCALAPPDATA\GA36-Saves",[Parameter(Mandatory)][string]$Saves,[switch]$Once)
$ErrorActionPreference='Stop'
$shared=Join-Path $Root 'Shared'
$history=Join-Path $Root 'History'
$state=Join-Path $Root 'Baseline'
$loadedVersion=''
foreach($p in @($shared,$history,$state)){[void][IO.Directory]::CreateDirectory($p)}
function Get-SaveDigest($p){
 if([IO.File]::Exists($p)){return (Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash}
 return ''
}
function Sync-GameFile($name){
 $a=Join-Path $Saves $name
 $b=Join-Path $shared $name
 $s=Join-Path $state $name
 $old=if([IO.File]::Exists($s)){[IO.File]::ReadAllText($s)}else{''}
 $left=Get-SaveDigest $a
 $right=Get-SaveDigest $b
 if($left -eq $right){if($left -and $left -ne $old){[IO.File]::WriteAllText($s,$left)};return}
 if($old -and (!$left -or !$right)){return "Missing after prior sync: $name"}
 if($left -and $right -and (Get-Item -LiteralPath $a).Length -ne (Get-Item -LiteralPath $b).Length){return "Different formats: $name"}
 if($left -eq $old){$from=$b;$to=$a;$new=$right}
 elseif($right -eq $old){$from=$a;$to=$b;$new=$left}
 else{return "Conflict: $name"}
 if((Get-Item -LiteralPath $from).Length -eq 0){return "Empty: $name"}
 $tmp=$to+'.'+[guid]::NewGuid().ToString('N')+'.tmp'
 try{
  [IO.File]::Copy($from,$tmp)
  if((Get-SaveDigest $tmp) -ne $new -or (Get-SaveDigest $from) -ne $new -or (Get-SaveDigest $to) -ne $old){return "Changed while syncing: $name"}
  if(Get-Process retroarch -ErrorAction SilentlyContinue){return}
  if($old){
   $backup=Join-Path $history ([guid]::NewGuid().ToString('N'))
   [void][IO.Directory]::CreateDirectory($backup)
   $saveCopy=Join-Path $backup $name
   [IO.File]::Copy($to,$saveCopy)
   if((Get-SaveDigest $saveCopy) -ne $old){return "Changed before backup: $name"}
   [IO.File]::Replace($tmp,$to,($to+'.'+[guid]::NewGuid().ToString('N')+'.bak'))
  }else{[IO.File]::Move($tmp,$to)}
  [IO.File]::WriteAllText($s,$new)
  Add-Content -LiteralPath "$Root\sync.log" -Value "$(Get-Date -Format s) $from -> $to"
 }finally{if([IO.File]::Exists($tmp)){[IO.File]::Delete($tmp)}}
}
do {
 try {
  if((Test-Path -LiteralPath $Saves) -and !(Get-Process retroarch -ErrorAction SilentlyContinue)){
   $index=Join-Path $Root 'allowed.txt'
   $info=Get-Item -LiteralPath $index
   $version="$($info.LastWriteTimeUtc.Ticks)-$($info.Length)"
   if($version -ne $loadedVersion){
    $updated=[Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
    foreach($line in [IO.File]::ReadAllLines($index)){if($line){[void]$updated.Add($line)}}
    if(!$updated.Count){throw 'Empty allowlist'}
    $allowed=$updated
    [IO.File]::WriteAllText((Join-Path $Root 'bridge-status.txt'),"PID=$PID loaded=$($allowed.Count) version=$version")
    $loadedVersion=$version
   }
   $names=Get-ChildItem -LiteralPath $Saves,$shared -Filter *.srm -File | Select-Object -ExpandProperty Name -Unique
   $issues=foreach($name in $names){
    if($name -like '*.sync-conflict-*'){"Syncthing conflict: $name";continue}
    if(!$allowed.Contains($name)){continue}
    if(Get-ChildItem -LiteralPath $shared -Filter '*.sync-conflict-*.srm' -File | Where-Object {$_.Name.StartsWith([IO.Path]::GetFileNameWithoutExtension($name)+'.sync-conflict-',[StringComparison]::OrdinalIgnoreCase)}){"Review conflict: $name";continue}
    Sync-GameFile $name
   }
   [IO.File]::WriteAllLines("$Root\review.txt",[string[]]@($issues | Where-Object {$_}))
  }
 }catch{if($Once){throw};Add-Content -LiteralPath "$Root\sync.log" -Value $_.Exception.Message}
 if(!$Once){Start-Sleep -Seconds 15}
}while(!$Once)
