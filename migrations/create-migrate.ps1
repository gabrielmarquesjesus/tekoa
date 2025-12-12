$dir = "migrations"

# pega o último número
$last = (Get-ChildItem $dir -Name | 
    Select-String -Pattern "^[0-9]+" | 
    Sort-Object | 
    Select-Object -Last 1).ToString().Split("_")[0]

$next = "{0:D4}" -f ([int]$last + 1)

$name = $args[0]

$newUp = "$dir/$next" + "_$name.up.sql"
$newDown = "$dir/$next" + "_$name.down.sql"

New-Item -ItemType File -Path $newUp | Out-Null
New-Item -ItemType File -Path $newDown | Out-Null

Write-Host "Criado:"
Write-Host "  $newUp"
Write-Host "  $newDown"
