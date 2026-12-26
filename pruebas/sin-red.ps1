# Abre Soplo, lo deja 30 segundos y comprueba con el registro de Windows que
# ni él ni los procesos de su ventana usaron la red. Requiere administrador.
$etl = "$env:TEMP\soplo-red.etl"
logman create trace soplo-red -p Microsoft-Windows-Kernel-Network -o $etl -ets | Out-Null
logman update trace soplo-red -p Microsoft-Windows-DNS-Client -ets | Out-Null
$p = Start-Process .\Soplo.exe -PassThru
$pids = @{ [int]$p.Id = 1 }
$fin = (Get-Date).AddSeconds(30)
while ((Get-Date) -lt $fin) {
    $todos = Get-CimInstance Win32_Process -Property ProcessId, ParentProcessId
    do { $n = $pids.Count; $todos | Where-Object { $pids[[int]$_.ParentProcessId] } | ForEach-Object { $pids[[int]$_.ProcessId] = 1 } } while ($pids.Count -gt $n)
    Start-Sleep -Milliseconds 400
}
$titulo = (Get-Process -Id $p.Id).MainWindowTitle
Stop-Process $p -Force
logman stop soplo-red -ets | Out-Null
$ev = @(Get-WinEvent -Path $etl -Oldest)
$red = @($ev | Where-Object { $_.ProviderName -like '*Kernel-Network*' })
$suyos = @($red | Where-Object { $pids[[int](([xml]$_.ToXml()).Event.EventData.Data | Where-Object Name -eq PID).'#text'] })
$dns = @($ev | Where-Object { $_.ProviderName -like '*DNS-Client*' -and $pids[[int]$_.ProcessId] })
"Procesos vigilados: $($pids.Count). Red de todo el equipo: $($red.Count). De Soplo: $($suyos.Count). DNS de Soplo: $($dns.Count)."
if ($titulo -ne 'Soplo' -or $pids.Count -lt 3) { throw "La ventana no abrió, la medición no vale" }
if ($red.Count -eq 0) { throw "No se registró nada de red, la medición no vale" }
if ($suyos.Count + $dns.Count -gt 0) { throw "Soplo se conectó a la red" }
