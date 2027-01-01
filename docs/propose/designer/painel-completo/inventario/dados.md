# Inventário: área «dados» (Targets, Backups, Destinos, Definições, Segurança)

Ids entre `crases` estão em `../forms/dados.js`.

## Comum a Targets, Backups e Destinos

- Cartão «Centro de backups»: seletor «Servidor» (Esta instalação ou servidor remoto; guardado na sessão) e texto de execução (local: depende de a instalação estar ligada; agente: corre com ela desligada).
- Navegação interna: Targets, Backups, Destinos, Volumes (`/resources?tab=volumes`, ver servidores).
- «Esta instalação» e servidor remoto são duas implementações com colunas, filtros e ações diferentes.

## Targets (`/targets`, ver targets)
Pergunta: o que está protegido, quando corre e se o último backup correu bem?

### Local
**Mostra**
- Cabeçalho; resumo ocultável: Targets (N planos), Ativos (N desativados), Com erro, Em execução, Próxima execução.
- «Controlo de backups» (só com tarefas ativas): Target, Estado (pending/running em inglês), Progresso (%, ETA, «aguardando worker», «a calcular», «finalizado»), Tempo, Última mensagem, Controlo; 10 por página.
- Vista «Por plano» (por omissão): cartão por plano (nome, N targets, Ativo/Inativo, descrição, próxima execução colorida: até 15 min, 1 h, 6 h, 24 h); grupo «Sem plano». Colunas Target, Tipo, Cron, Próxima execução («Desativado», «Sem agendamento»), Retenção (N cópias), Ações.
- Vista «Por target»: seleção, Target, Tipo, Estado, Cron (descrição e expressão), Próxima execução, Retenção, Último backup («Nunca», teste de restauro), Ações.

**Permite**
- Ocultar/mostrar resumo; «Novo Target»; procurar; tipo (Volume Docker, Container, Postgres, MySQL, MongoDB, pgBackRest, Backup físico, Bindnet, Snapshot do Servidor); estado (Todos, Ativos, Desativados, Com erro, Em execução). Ordem fixa pela próxima execução.
- Plano: «Executar plano»/«Executar todos» (sem confirmação); «Executar» por target (volume e container abrem o backup instantâneo).
- Target: Executar/Cancelar; menu: Editar, Verificar, Remover (bloqueado em execução); em massa: Limpar, Remover.
- Cancelar tarefa na tabela de controlo.

### Servidor remoto (agente)
**Mostra**
- Resumo: Targets, Ativos, Em execução, Ficheiros (inclui histórico importado).
- Em curso (atualiza a cada 2 s): Target, Estado, Progresso (fase e bytes), Tempo, Última mensagem; sem cancelar.
- Fases: A aguardar capacidade, A ligar ao destino, A capturar e enviar, A executar pgBackRest, A criar snapshot da stack, A verificar o objeto, A registar, A testar o restauro, A aplicar retenção, concluído/falhou/interrompido/cancelado.
- Por plano (plano ou stack; «Sem stack associada»): Target e volume, Estado, Próxima execução, Último backup (N ficheiros, teste), Ações. Por target: volume/stack/destino, último estado ou «Sem execuções no agente»; 10 por página.
- Vazio «Nenhum plano corresponde ao filtro.»; erro com «Tentar novamente».

**Permite**
- Procurar (nome, volume, stack, tipo); tipo (sem Backup físico nem Snapshot); estado (Todos, Ativos, Desativados).
- Executar, Cancelar, Editar, Verificar (só testa leitura/escrita no destino), Detalhes, Ver backups, Ativar/Desativar (imediato), Remover.
- Seleção em massa (só na vista por target): limpar, Remover targets.

**Formulários e janelas**: `target`, `target-agent`, `target-agent-details`, `target-cancel`, `target-remove`, `targets-remove`, `target-agent-remove`, `targets-agent-remove`, `backup-instant`.

**Custa hoje**
- «Verificar» local é falso: espera 1,5 s e diz sempre «Ligação estabelecida».
- A vista por omissão (Por plano, local) não deixa editar, verificar nem remover; o plano não se edita nem apaga aqui.
- Local e agente divergem: filtros, estados, retenção (cópias ou dias) e agendamento desligado por omissão só no agente.

## Backups (`/backups`, ver backups)
Pergunta: que cópias tenho e como recupero uma?

### Local
**Mostra**
- Separadores «Backups avulsos» (N) e «Snapshots» (N); resumo: backups, réplicas, ocupados, Último.
- «Histórico de backups» (N de M): seleção, Ficheiro (checksum, teste de restauro), Target, Réplicas, Tamanho, Criado, menu; 10 por página.
- Estados: «A carregar backups...», erro com «Tentar novamente», «Nenhum backup encontrado».

**Permite**
- «Importar backup», «Restaurar por upload».
- Procurar (ficheiro, checksum, target); filtro target; tamanho (Todos, Apenas 0 MB, Com dados); Limpar.
- Selecionar/desmarcar filtrados, limpar, eliminar selecionados.
- Menu e clique direito: Verificar integridade, Download, Link 1h, Restaurar (não em `.bnbk`, restaura-se no Bindnet), Eliminar.

### Agente
**Mostra**
- Painel de snapshots no topo (ver stacks); resumo: encontrados/carregados, ocupados, Último; selos «Histórico importado»/«Backup do servidor»; estado do restauro.
- «Restauros recentes» recolhível (Em fila, Em curso, Concluído, Falhou, Interrompido; volume).

**Permite**
- Procurar (no servidor, ou só nos carregados), target, tamanho (Todos, Menos de 100 MB, 100 MB ou mais), «Limpar filtros»; `?targetId=` pré-filtra.
- «Selecionar todos», eliminar selecionados; «Carregar mais ficheiros» (100) e paginação de 10.
- Verificar (real), Download, Link 1h, Restaurar (só volume e físico, para volume novo), Eliminar. Sem importar nem upload.

### Snapshots de stacks (separador)
- Linha: nome, stack, servidor, volumes e tamanho, «Com imagens», data, descrição, selos Importado/Plano de backup/Portainer/Git/N variáveis; estados a criar/falhou.
- Pesquisar; «Importar snapshot» (gerir stacks); Restaurar (cria stack nova pelo duplicar, ver stacks), Exportar, Eliminar. Vazio «Nenhum snapshot». Sem paginação.

**Formulários e janelas**: `backup-restore`, `backup-restore-upload`, `backup-import`, `backup-delete`, `backups-delete`, `backup-agent-restore`, `backup-agent-delete`, `snapshot-import`, `snapshot-delete`.

**Custa hoje**
- «Verificar integridade» local é falso: diz sempre «checksum consistente».
- Restauro local sobrescreve dados sem confirmação escrita e mostra «Concluído» 100% quando o pedido só foi aceite.
- Filtro de tamanho, importação, upload e snapshots mudam conforme o servidor escolhido.

## Destinos (`/storage`, ver destinos)
Pergunta: para onde vão os backups e quanto ocupam?

**Mostra**
- Resumo ocultável: Destinos, MinIO, S3, Local.
- Tabela: Destino e endpoint, Tipo, Bucket/Pasta e SSL, Espaço de armazenamento, Ações (ícones).
- Agente: selo «Testado»/«Pendente de teste»; aviso de preparação do MinIO.

**Permite**
- Resumo, «Grupos de storage», «Instalar MinIO externo», «Usar MinIO local» (imediato), «Novo Destino», procurar.
- Testar conexão (só agente), Gerir ficheiros, Editar, Eliminar.
- Gestor de ficheiros: bucket, filtro, navegação por pastas, Atualizar, descarregar, link temporário 1h, remover, eliminar em massa.
- Permissões no agente: gerir storage (e gerir servidores para o MinIO local); grupos conforme a capacidade do agente.

**Formulários e janelas**: `storage`, `storage-delete`, `storage-group`, `storage-group-delete`, `minio-install`, `storage-files`, `storage-files-delete`, `storage-file-remove`.

**Custa hoje**
- O formulário abre em linha no topo, longe da linha que se edita.
- O gestor de ficheiros apaga ficheiros usados por backups sem avisar; não permite ordenar.
- «Local / NAS» exige Access Key e Secret Key.

## Definições (`/settings`, gerir definições)
Pergunta: como está configurada esta instalação e a quem se liga?
Separadores (`?tab=`): Integrações (por omissão), Ambientes, Tokens de API, Assinatura, Alertas, Segurança, Imagens, Sistema.

**Mostra / Permite**
- Integrações: ambiente da instalação; linhas Git, Docker Hub, Portainer, Bindnet com Testar, Editar, Remover; «Adicionar integração»; aviso do Nginx UI descontinuado com ligação a Domínios.
- Ambientes: árvore com arrastar (mover sem confirmação, largar para a raiz), subir/descer, Criar subambiente, Editar, Migrar stacks (ver stacks), Mesclar, Eliminar/Ocultar; selos Partilhado/Recebido de X; «Ambientes partilhados» com Sincronizar, Mesclar, Ocultar, Mostrar.
- Tokens de API: nome, Ativo/Expirado/Revogado, prefixo, Validade, Último uso, permissões; emitir, copiar (uma vez), revogar.
- Assinatura: servidor das chaves, Atualizar, criar autoridade, descarregar raiz (.cer), produtos (emitir token, nova chave, eliminar), tokens (revogar), copiar comandos.
- Alertas: emails gerais; participantes do grupo WhatsApp (adicionar/remover, gravado logo); estado, Mostrar QR, Atualizar ligação, Sincronizar grupo, código de ligação.
- Segurança: apenas «Reporte de erros nos logs» (Automático/Manual).
- Imagens: «Repositórios multi-imagem» com regras por tag: adicionar, editar, remover.
- Sistema: disco Docker usado/total/livre, temporários (reconhecidos, sem classificação), retenção, limpeza, volume do agente, última limpeza; limpar antigos ou inativos.

**Formulários e janelas**: `integration`, `integration-delete`, `app-environment`, `portainer-legacy`, `environment`, `environment-merge`, `environment-delete`, `environment-shared`, `api-token`, `api-token-issued`, `api-token-revoke`, `signing-server`, `signing-root`, `signing-root-confirm`, `signing-product`, `signing-key-new`, `signing-product-delete`, `signing-token-issued`, `signing-token-revoke`, `alert-email`, `alert-phone`, `alert-whatsapp`, `error-reporting`, `tagged-repo`, `tagged-repo-delete`, `temp-cleanup-old`, `temp-cleanup-idle`.

**Custa hoje**
- Mesclar ambiente elimina a origem sem confirmação escrita; arrastar move sem confirmar.
- «Segurança» é uma opção só deste navegador e confunde-se com a página Segurança.
- Servidor das chaves e remoção de contactos aplicam-se sem confirmação; permissões de token aparecem como identificadores.

## Segurança (`/security`, ver servidores; agir exige gerir servidores)
Pergunta: estou a ser atacado e o que o agente fez ou espera que eu decida?

**Mostra**
- Seletor de servidor (só remotos com agente v2), «Hidratar», «Atualizar»; `?server=` e `?tab=`. Sem agente: aviso `AGENT_V2_ENABLED=true`.
- Indicadores: alertas abertos, críticos ou altos ativos, endereços bloqueados, modo (Monitorizar/Proteger).
- Alertas: seleção, Severidade, Alerta (alvo, domínio, rota, portas), Origem, IP e País, Ocorrências, Última, Estado; ordenação e paginação (25).
- Resolvidos (com contador): mais Primeira ocorrência, Resolvido por/quando, selo de resolução com IA, Nota.
- Regras: modo, cartões por fonte, revisão e autor, erro de documento partilhado.
- Retidos (com contador): container, imagem, comando, estado (Retido, Libertado, Reiniciado, Falhou), padrão, decisão.
- Bloqueios: estado nginx, última aplicação, recusados, limitados, último erro, ficheiros isolados; Endereço, País, Motivo, Criado por/em, Expira («Até ser autorizado»).
- Exceções: Tipo (Endereço/Comando), Exceção, Motivo, Criado por, Expira em.
- Sessões: logins SSH retidos; sessões (utilizador, tty, origem, início, atividade); protegidas «Este KaxaFirme», «Origem não confirmada».
- Estado do agente: memória, ativo desde, clientes SSH protegidos, eventos descartados, alertas por hora (24 h), fontes (Fonte, Estado, Lê de, Leituras, Eventos, Último).

**Permite**
- Alertas: pesquisar; estado (Ativos, Abertos, Reconhecidos, Resolvidos, Todos); severidade (inclui «Crítico e alto»); origem (HTTP, SSH, TCP, Docker, Integridade, Recursos, Firewall, Agente); detalhes, reconhecer, resolver; «Resolver com IA»; «Execuções de IA».
- Resolvidos: pesquisar, reabrir, abrir resolução de IA.
- Regras: editor visual ou JSON, guardar, descartar, recarregar.
- Retidos: libertar (com exceção opcional), reiniciar container.
- Bloqueios: bloquear, autorizar, desbloquear (imediato), libertar temporariamente e reaplicar.
- Exceções: criar, terminar (imediato). Sessões: aprovar, validar código, recusar, terminar.

**Formulários e janelas**: `sec-alert`, `sec-ai`, `sec-ai-runner`, `sec-ai-run`, `sec-ai-followup`, `sec-ai-apply`, `sec-reopen`, `sec-rules`, `sec-hold`, `sec-block`, `sec-authorize`, `sec-release`, `sec-exception`, `sec-ssh-login`, `sec-ssh-end`.

**Custa hoje**
- 8 separadores; uma decisão urgente (retido, login SSH retido) fica escondida e o login SSH nem tem contador.
- Desbloquear, reiniciar container, terminar exceção, resolver e ativar «Proteger» não pedem confirmação; reabrir e aplicar ação de IA usam a janela nativa do navegador.
- «Regras» junta mais de 40 campos numa só página com valores sem unidades de referência.

## Janelas partilhadas, abertas de outras páginas

- Planos e regras (`backup-plan`, `backup-rule`, `backup-instant`, `pgbackrest-prepare`): abrem de servidores, recursos e stacks. Três caminhos criam backups (target, plano, instantâneo) com campos diferentes; o instantâneo no agente cria um target permanente desativado, apesar de dizer que não altera regras.
- Bases de dados (`db-download`, `db-recovery`): abrem de recursos/containers e stacks.
- Erros do agente (`AgentErrorsPanel`, usado em `/errors`, de outra área): seletor «Servidor dos erros» (traz a navegação de backups), origem, severidade, recurso, data, vezes, mensagem; Atualizar, Carregar mais.

## Código sem entrada visível (decidir no redesenho)

- `PortainerSettings` não é importado; com ele fica inacessível «Adotar stacks do Portainer».
- `ResourceGroupsPanel` tem uma variante «Grupos de backup» (nome, cron, retenção, compressão, política ativa, destinos, stacks, targets; eliminar sem confirmação) que nenhuma página mostra.
