# Inventário — área infra

Ids entre crases são entradas de `forms/infra.js`. Base do código: `services/app/src`.

## 1. Servidores `/servers` (SERVERS_VIEW)
**Pergunta:** que servidores tenho e como estão?
**Mostra**
- Cabeçalho «Servidores»; «Informações» abre painel lateral: Servidores, A sincronizar, Descobertos, Online, Offline, Stacks Geridas, Targets.
- Só os servidores do ambiente atual. Colunas: Servidor (nome, user@ip:porta), Estado (Online/A sincronizar/Offline; estado do agente só em tooltip), Descoberta (N itens / M stacks), Ultimo sync, RAM (barra, âmbar ≥75, vermelho ≥90; «Offline · última leitura», «Leitura desatualizada», «Aguardando leitura»), Docker disk (barra + dockerRoot; «Indisponivel offline», «Sem metricas»), Acoes.
- Vazio «Nenhum servidor encontrado»; paginação 10.
**Permite**
- Procurar por nome, IP, utilizador; filtrar estado; «Novo servidor».
- Linha: Gerir (igual ao clique no nome), Sincronizar, menu Terminal, Instalar MinIO, Editar, Remover. Sem ordenação nem massa.
**Formulários:** `server`, `terminal`, `minio-install-quick`, `server-delete`.
**Custa hoje**
- Não verifica SERVERS_MANAGE: ações de escrita aparecem a todos.
- No novo servidor escolhe-se o modo sem poder voltar; ao editar nada diz que a chave em branco se mantém.
- Textos sem acentos («Ultimo sync», «Acoes»); estado do agente escondido.

## 2. Detalhe do servidor `/servers/:serverId`
**Pergunta:** o que corre neste servidor e o que preciso de fazer nele?
**Mostra**
- «Voltar para Servers», nome, estado, user@ip:porta; «Servidor não encontrado.».
- Separadores: Sumário, Stacks(n), Containers(n), Volumes, Redes, Imagens, Processos, Chaves, Acesso, Cofre (VAULT_VIEW).
- Sumário: Servidor operacional / Sincronização em curso / Servidor indisponível; Última sincronização; cartões Stacks em gestão (N descobertas), Containers, Volumes, Redes Docker, Cobertura de proteção %; «Consumo geral» (CPU e memória ao vivo); «Serviços com maior consumo» (CPU, Memória, Disco, Rede, Volumes; 5 ou 10); Espaço Docker (Total/Ocupado/Livre); Memória RAM (Total/Usada/Disponível).
- Processos: cartões Processos, Em execução, CPU, Memória; colunas PID/Pai, Processo, Utilizador, Estado, CPU, Memória, Tempo ativo.
- Acesso (exige agente v2): «KaxaFirmes neste servidor» (Aprovado/A aguardar/Recusado/Banido), Sessões SSH e logins retidos, «Segundo fator no login SSH» (Desligado/Observação/Obrigatório; 5 passos).
- Chaves: Nome (tipo, «Chave de gestão ou recuperação»), Utilizador (ficheiro), Impressão digital (opções); aviso de lista parcial.
- Cofre: pertence à área do cofre (ver «Fora deste inventário»).
**Permite**
- Terminal, Sync (salta para Stacks), Instalar MinIO, Editar; «Remover servidor» no fundo do Sumário; «Rever proteção» (vai para Stacks).
- Stacks: as ações de Recursos (§5) + «Adicionar à gestão» e «Remover Docker» (inativo se protegida).
- Containers/Volumes/Redes/Imagens: iguais a §5; nos containers há ainda «Configurar/Editar backup» e «Terminal» repetidos.
- Processos: pesquisar PID/utilizador/comando, filtrar estado, ordenar, pausar atualização (10 s), Atualizar; Pausar, Continuar, Terminar, Forçar paragem.
- Acesso (SERVERS_MANAGE): aceitar/recusar/banir/levantar banimento, códigos por email, terminar sessões, configurar e ativar segundo fator.
- Chaves: atualizar, Autorizar, Nomear, Atribuir, Revogar.
**Formulários:** `server`, `server-delete`, `terminal`, `minio-install-quick`, `discovered-stack-adopt`, `discovered-stack-remove`, `process-signal`, `client-decide`, `client-ban`, `client-otp-code`, `otp-emails`, `ssh-held-login`, `ssh-session-kill`, `gate-whatsapp`, `gate-master-key`, `gate-console`, `gate-activate`, `ssh-key`, `ssh-key-revoke`.
**Custa hoje**
- 10 separadores, dois com o mesmo ícone (Chaves, Acesso); só access/keys/vault vêm do URL e a troca não o atualiza.
- «Remover Docker» apaga volumes com uma só confirmação (um volume isolado pede duas, com contagem).
- «Gerar nova chave mestra» invalida a anterior e «Desativar» o segundo fator, ambos sem confirmação.

## 3. `/servers/:serverId/docker`
Só redireciona para o detalhe do servidor. Nada a preservar além do redirecionamento.

## 4. Stack descoberta `/servers/:serverId/projects/:project`
**Pergunta:** o que há nesta stack não gerida?
**Mostra:** «Stack não gerida», x/y em execução, nota de só leitura, ligação se já registada; secções Containers, Volumes, Redes, Imagens.
**Permite:** apenas navegar.
**Formulários:** nenhum.
**Custa hoje:** adotar ou remover só no separador Stacks do servidor.

## 5. Recursos `/resources`
**Pergunta:** que containers, stacks, volumes, redes e imagens existem no ambiente?
**Mostra e permite (comum)**
- Separadores com contagem (?tab=): Containers, Stacks, Volumes, Redes, Imagens. «Só KSYS»; seletor múltiplo de servidores (não fica no URL).
- Pesquisa de vários termos sem acentos; «Filtros» (chips, Limpar tudo); vistas Lista / Por Server / Por Stack (guardada); grupos recolhíveis; «Marcar livres»; ordenação por coluna; paginação 10/25/40/50/100.
**Containers**
- Filtros: Estado, Saúde, Stack, Gestão, Tipo, Serviço Compose, Imagem, Rede, Volume, Portas publicadas, Porta, Protegido.
- Colunas: Container (ícone de classificação, papel KaxaFirme, serviço·imagem; chips redes, volumes, domínios, planos de backup), Servidor, Stack («importada»), Estado, Uso em tempo real, Portas (clicar publica).
- Chip redes: ver, editar aliases, desligar, ligar a outra. Chip volumes: Explorar, Backup, Limpar dados. Chip planos (cor: container/volumes/ambos; cron, desativado): editar.
- Massa: Iniciar, Parar, Reiniciar, «Pull e recriar», «Pull & recriar», Remover, Limpar seleção.
- Menu: Iniciar, Parar, Reiniciar, Pausar, Retomar, Recriar, Pull & recriar (stack); Logs e terminal, Estatísticas, Inspecionar container, Inspecionar imagem; Publicar domínios… (SERVERS_MANAGE), Pull da imagem, Pull da imagem e recriar, Criar imagem…, Gerir redes; Backup instantâneo (BACKUPS_MANAGE), Configurar backup (TARGETS_MANAGE), Descarregar dados…, Restaurar backup…; Classificar container…, Classificar imagem…; Kill, Remover. Protegido desativa muitas.
**Stacks**
- Filtros: Estado, Origem, Gestão, Saúde, Protegida, Com containers parados, Tem volumes, Branch, Repositório, Tamanho mínimo.
- Colunas: Stack, Servidor, Ambiente, Origem (branch), Estado, Containers x/y, Volumes, Espaço, Saúde. Sem vista Por Stack.
- Menu: Abrir detalhes, Migrar de ambiente, Iniciar, Parar, Aplicar (redeploy), Sincronizar, Converter para KaxaFirme (formulários na área stacks). Descobertas: só detalhes.
**Volumes**
- Resumo: Volumes, Em uso, Livres, Dados medidos, Com agendamento.
- Filtros: Classificação, Utilização, Driver, Âmbito, Stack, Tamanho mín./máx., Criado há, Label.
- Colunas: Volume (driver, mountpoint), Servidor, Stack, Utilização (lista de quem usa), Agendamentos (ativo/inativo/sem/por confirmar, último backup), Tamanho («a calcular»/«indisponível»), Criado.
- «Novo volume»; massa Remover (livres); menu Backup instantâneo, Configurar backup, Classificar…, Ficheiros, Restaurar, Recriar / editar, Limpar dados…, Remover.
- Explorador de ficheiros (diálogo): histórico anterior/seguinte, caminho clicável, raiz, Subir, filtrar pasta, ordenar nome/tamanho/data, Atualizar, eliminar ficheiro (VOLUME_FILES_DELETE); aviso de pasta truncada.
**Redes**
- Filtros: Utilização, Driver, Âmbito, Stack, Interna/Externa, Attachable, IPv6, Rede do sistema, idade, Label.
- Colunas: Rede, Servidor, Stack, Subnet/gateway, Tipo, Utilização. «Nova rede», massa Remover, menu Recriar / editar, Remover. bridge/host/none bloqueadas.
**Imagens**
- Filtros: Classificação, Utilização, Dangling, Atualização (disponível/atualizadas/não verificáveis/locais/não verificadas), Repositório, Tag, Stack, Tamanho, Criada há.
- Colunas: Imagem, Servidor, Stacks, Utilização, Tamanho (exclusivo), Atualização, Criada.
- «Verificar atualizações», massa Remover; menu Classificar…, Verificar atualização, Pull, Publicar…, Remover.
**Formulários:** `container-action`, `container-pull-recreate`, `container-networks`, `container-network-disconnect`, `port-publish`, `image-create`, `image-publish`, `image-remove`, `container-restore`, `volume-restore`, `volume`, `volume-recreate`, `volume-remove`, `volume-clear`, `volume-file-delete`, `network`, `network-remove`, `classify`, `classify-kind`, `classify-kind-delete`, `container-domains`, `site-auto`. Logs e terminal (filtro, pausar, seguir, quebra de linha, descarregar .txt, 500 linhas) e Estatísticas (5/10/30 s; Memória, CPU, Rede, Disco) são janelas de leitura.
**Custa hoje**
- Menu do container com cerca de 22 entradas e três variantes quase iguais de «pull e recriar»; duas no menu de massa.
- «Recriar / editar» destrói dados (volume) ou desliga containers (rede, sem confirmação); o nome não o diz.
- Remover uma publicação de porta não pede confirmação; ações de escrita não são escondidas por permissão.

## 6. Detalhe de recurso `/servers/:serverId/{containers|volumes|networks|images}/…`
**Pergunta:** como está este recurso e a que está ligado?
**Mostra**
- Tipo, nome, ligações ao servidor e à stack, estado. Separadores: Visão geral, Estatísticas (container em execução), Inspeção.
- Factos: container (Estado, Criado, Reinício, ID); volume (Driver, Âmbito, Tamanho, Mountpoint); rede (Driver, Âmbito, Sub-rede, Gateway); imagem (ID, Tamanho, Criada, Arquitetura). Relações: imagem, redes, volumes e montagens, usado por.
- Inspeção: Visão geral (cartões: portas, montagens, variáveis com segredos ocultos, labels) ou Árvore; pesquisa, copiar valor, revelar segredo, camadas da imagem.
**Permite**
- Container: Iniciar, Parar, Reiniciar, Pausar, Retomar, Recriar, Logs e terminal; Mais: Pull, Pull & recriar, Pull & recriar (stack), Gerir redes, Criar imagem…, Backup instantâneo, Configurar backup, Descarregar dados…, Verificar e recuperar base (postgres/mongodb/redis), Restaurar backup…, Classificar container/imagem, Kill, Remover; chips de portas (publicar).
- Volume: Explorar ficheiros, Restaurar, Classificar, Recriar / editar, Limpar dados…, Remover. Imagem: Verificar atualização, Pull, Classificar, Publicar, Remover. Rede: Recriar / editar, Remover.
**Formulários:** os de §5 + `database-download`, `database-recovery`.
**Custa hoje**
- Ações diferentes das da lista (sem publicar domínios; a recuperação só existe aqui).

## 7. Serviços partilhados `/shared-services` (STACKS_VIEW; escrita SERVERS_MANAGE)
**Pergunta:** que serviços de infraestrutura são partilhados e quem os usa?
**Mostra**
- Cartões expansíveis: nome, estado (Em criação/Ativo/Parado/Erro), tipo, imagem, servidor, n.º de stacks, «com dados guardados», MB e CPU, erro.
- Por stack: Stack, Serviço, Utilizador e prefixo, Porta, Utilização (bytes/chaves/documentos/canais), Estado (Em uso/Em migração/Dados guardados).
**Permite:** filtrar por servidor (?server=), Atualizar, Novo serviço, Iniciar, Parar, Reiniciar, Editar, Eliminar (inativo com stacks ativas), Eliminar dados guardados.
**Formulários:** `shared-service`, `shared-power`, `shared-remove`, `shared-tenant-remove`, `stack-infra-migrate` (no detalhe/deploy de stack).
**Custa hoje**
- Não se ligam stacks a partir daqui; o vazio manda ao deploy ou ao separador Infraestrutura.
- Reiniciar/Parar são só ícones; SERVERS_MANAGE governa uma página que pede STACKS_VIEW.

## 8. Limpeza `/cleanup` (SERVERS_VIEW; escrita SERVERS_MANAGE)
**Pergunta:** o que é limpo, quando, e quanto libertou?
**Mostra**
- Seletor de servidor (agente v2; vazio explica porquê); próxima limpeza ou «desligada»; «Ver execução em curso».
- Containers por serviço: nome, tipo (e como foi detetado), estado, imagem, ações ativas (* = ajustada), «ajustado», «excluído», «Cópia de segurança em curso».
- Plano por omissão: autor e data; agendamento, ações por tipo, Docker, diretórios.
- Histórico: Iniciada, Origem (autor), Modo, Estado, Espaço, Ações; total libertado. Execução: Alvo, Ação, Estado, Espaço, Ficheiros, Duração, Detalhe e saída.
**Permite:** Atualizar, Simular limpeza, Limpar agora; por serviço Ajustar, Simular; por container Ajustar/Ver, Simular, Limpar; editar/repor/descartar/guardar plano.
**Formulários:** `cleanup-run`, `cleanup-plan`, `cleanup-volumes-enable`, `cleanup-plan-reset`, `cleanup-override`.
**Custa hoje**
- Plano muito longo com um só Guardar; nada avisa ao trocar de servidor ou separador com alterações.
- «Limpar agora» (tudo) não pede texto nem mostra o que vai apagar; simular é um passo à parte.

## 9. Domínios `/domains` (SERVERS_VIEW; escrita SERVERS_MANAGE)
**Pergunta:** que sites estão publicados, funcionam e estão protegidos?
**Mostra (nginx gerido)**
- Seletor de servidor; «atualizar do agente»; faixa: nginx a correr/parado/em retenção, container e versão, Só leitura, Falta snippets/acme.conf.
- Sem nginx gerido: diagnóstico de instalação/migração (origem, volumes, rede, bloqueios, saída técnica).
- Separadores: Sites, Publicações, Certificados, Configuração nginx, Zonas e firewall, Diagnóstico (?tab=).
- Sites: cartões ou lista com capa, título, Online/Instável/Offline/A verificar/Inativo/Sem verificação, HTTP, ms, certificado, saúde, stacks, aliases.
- Publicações: interruptor ativo, domínio(s), destinos (fixo/não resolve), ficheiro, problema, ligações públicas, certificado e validade, HTTP→HTTPS, DNS, stack/serviço, zonas.
- Certificados: domínio, tipo, emissor, chave, não gerido, erro de renovação, validade, sites que o usam, renovação automática.
- Configuração: explorador de /etc/nginx (caminho, atalhos Raiz/Sites/conf.d/Snippets/Streams, protegidos, tamanho, data).
- Zonas: resumo de zonas por site, zona por omissão, exceções, suspensão; firewall por porta com bloqueios e origens.
- Diagnóstico: sem HTTPS por omissão, upstreams que não resolvem ou fixos, DNS noutro servidor, certificados <15 dias, ligações órfãs.
**Permite**
- Testar configuração, Recarregar, Arrancar, Instalar/Migrar.
- Sites: filtrar (texto, estado), Cards/Lista, Verificar agora, Novo site, editar, abrir.
- Publicações: filtrar (Todos/Ativos/Inativos/Com alertas), ativar/desativar (sem confirmação), Ficheiro em branco, Nova publicação, editar, apagar, zonas rápidas.
- Certificados: filtrar (Válidos/A expirar/Expirados/Não usados), Definições, Renovar os que expiram, Emitir, Importar, Renovar, descarregar .crt/.key/.pem, apagar.
- Diagnóstico: correção automática, Diagnosticar e corrigir, Criar servidor por omissão. Saída do nginx em janela.
**Servidor local (Bindnet)**
- «Gateway local», x/y ativos; separadores Sites e Publicações; pesquisar; filtros de estado; lista/grelha; Publicar domínio (só containers na wnet com TCP), Editar, Remover, Ativar/Desativar, Abrir Nginx UI, Atualizar.
**Formulários:** `site-new`, `site-service`, `site-template`, `site-auto`, `container-domains`, `publication-remove`, `local-site-toggle`, `nginx-setup`, `nginx-file`, `nginx-file-delete`, `nginx-folder`, `nginx-tree-file`, `nginx-entry-delete`, `nginx-repair`, `certificate-issue`, `certificate-settings`, `certificate-delete`, `certificate-key-download`, `site-zones`, `zones`, `zone-exception`, `zone-suspend`, `zone-group`, `zone-group-delete`, `firewall-ports`, `firewall-remove-all`.
**Custa hoje**
- «Sites» e «Publicações» mostram os mesmos ficheiros, e «Novo site»/«Nova publicação» abrem o mesmo diálogo.
- Há vários caminhos de publicação (Aberto, Serviço, Template, Automática, Manual no container), com campos e opções diferentes.
- Fechar o editor nginx ou mudar de ficheiro perde alterações sem aviso; zonas e exceções escondidas num diálogo muito denso.

## Componentes pedidos que vivem noutras páginas
- `RestoreDialog` (Backups): `backup-restore`, sem qualquer confirmação.
- `MinioInstallDialog` (Storage): `minio-prepare`. `ResourceGroupsPanel` (Storage): `storage-group`, `storage-group-remove`, `backup-group` (painel previsto, hoje sem uso).
- `GroupDialog` (Utilizadores): `access-group`. Pode repetir o inventário de definições.
- `DockerResourcesDialog`: o diálogo principal não é usado em lado nenhum; só os formulários de volume/rede e o explorador de ficheiros.

## Fora deste inventário
- Separador «Cofre» (`components/vault/*`): criar cofre, pedir acesso, chave de recuperação, confiar, renovar chaves (window.confirm nativos), itens e membros.
- `TargetDialog` e o fluxo de backup instantâneo (área backups); diálogos de migrar/converter/deploy de stack (área stacks).
