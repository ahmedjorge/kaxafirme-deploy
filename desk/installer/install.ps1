#Requires -RunAsAdministrator
<# Instalador nativo do KaxaFirme Desk para Windows (sem Docker).
   Copia o pacote, descarrega as dependências (PostgreSQL 15, Redis 7, Silo/MinIO, Centrifugo 6, Node 22 — sha256 verificado,
   ver installer\deps.json), gera supervisor.json, prepara o estado em %ProgramData%\KaxaFirme e regista a tarefa de arranque.
   Os segredos NÃO são gerados aqui: o launcher gera-os no primeiro arranque dos serviços (%ProgramData%\KaxaFirme\secrets.env).
   NÃO validado num Windows real. #>
param([string]$Root = "$env:ProgramFiles\KaxaFirme Desk", [string]$Payload = "$PSScriptRoot\..", [bool]$TrustSigningCert = $true)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$deps = Get-Content "$PSScriptRoot\deps.json" -Raw | ConvertFrom-Json
New-Item -ItemType Directory -Force "$Root\deps","$Root\config" | Out-Null
if ((Resolve-Path $Payload).Path -ne (Resolve-Path $Root).Path) { Copy-Item "$Payload\*" $Root -Recurse -Force }

# Certificado de assinatura próprio (só existe no pacote quando os binários foram assinados com ele em vez de um certificado de CA).
# Importa-se apenas este certificado (folha, EKU codeSigning); não se desativa nem se exclui nada do Defender. -TrustSigningCert:$false salta.
$cer = Join-Path $Root 'config\kaxafirme-codesign.cer'
if ($TrustSigningCert -and (Test-Path $cer)) {
  $c = New-Object Security.Cryptography.X509Certificates.X509Certificate2 $cer
  foreach ($store in 'TrustedPublisher','Root') {
    $st = New-Object Security.Cryptography.X509Certificates.X509Store $store,'LocalMachine'
    $st.Open('ReadWrite'); $st.Add($c); $st.Close()
  }
  Write-Host "Certificado de assinatura confiável: $($c.Subject) ($($c.Thumbprint))"
}

# Dependências nativas
foreach ($d in $deps.PSObject.Properties) {
  $v = $d.Value.'windows-amd64'; $dest = "$Root\deps\$($d.Name)"
  if (Test-Path "$dest\.installed") { continue }
  $tmp = Join-Path $env:TEMP "kfd-$($d.Name)-dl"; Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
  New-Item -ItemType Directory $tmp | Out-Null
  $file = Join-Path $tmp (Split-Path $v.url -Leaf)
  Write-Host "A descarregar $($d.Name) $($v.version)"
  Invoke-WebRequest $v.url -OutFile $file
  if ((Get-FileHash $file -Algorithm SHA256).Hash.ToLower() -ne $v.sha256.ToLower()) { throw "SHA256 inválido: $($d.Name)" }
  Expand-Archive $file "$tmp\x" -Force
  $src = "$tmp\x"
  for ($i = 0; $i -lt [int]$v.strip; $i++) { $src = (Get-ChildItem $src -Directory | Select-Object -First 1).FullName }
  Remove-Item $dest -Recurse -Force -ErrorAction SilentlyContinue
  New-Item -ItemType Directory $dest | Out-Null
  Copy-Item "$src\*" $dest -Recurse -Force
  New-Item "$dest\.installed" -ItemType File | Out-Null
  Remove-Item $tmp -Recurse -Force
}

(Get-Content "$Root\config\supervisor.template.json" -Raw) -replace '\$\{ROOT\}', ($Root -replace '\\','/') | Set-Content "$Root\config\supervisor.json" -Encoding UTF8

# Estado partilhado (setup.env, logs, run) gravável por qualquer utilizador; dados e segredos só SYSTEM/Administradores.
$state = Join-Path $env:ProgramData 'KaxaFirme'
New-Item -ItemType Directory -Force "$state\logs","$state\run","$state\data" | Out-Null
icacls $state /grant "*S-1-5-32-545:(OI)(CI)M" | Out-Null          # BUILTIN\Users: modificar
icacls "$state\data" /inheritance:r /grant:r "*S-1-5-18:(OI)(CI)F" "*S-1-5-32-544:(OI)(CI)F" | Out-Null

# Arranque automático: tarefa agendada como SYSTEM (o supervisor não implementa o protocolo de serviços do SCM).
# `main.exe --services` gera os segredos (1.º arranque), carrega setup.env (assistente do Desktop) e executa o supervisor.
$act = New-ScheduledTaskAction -Execute "$Root\main.exe" -Argument "--services" -WorkingDirectory $Root
$set = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -StartWhenAvailable
Register-ScheduledTask -TaskName KaxaFirme -Action $act -Trigger (New-ScheduledTaskTrigger -AtStartup) -Settings $set -User SYSTEM -RunLevel Highest -Force | Out-Null
Start-ScheduledTask KaxaFirme
Write-Host "KaxaFirme Desk instalado. Abra «KaxaFirme Desk» pelo atalho (main.exe)."
