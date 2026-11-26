# Agente de monitorização por servidor

Cada servidor Docker gerido executa um único container `kaxafirme-server-agent-v1`.
O servidor não precisa de uma instalação do KaxaFirme, Node, Go, Redis ou base de dados.
Os backends KaxaFirme instalam/reutilizam o agente através das credenciais SSH já cadastradas.

## Funcionamento

- O agente recolhe memória e disco do host e estados e estatísticas dos containers.
- Saúde geral é recolhida uma vez por minuto e apenas com clientes conectados.
- Estatísticas detalhadas são recolhidas a cada 5 segundos enquanto há
  subscrições de gráficos ou preparação antecipada ativa. Uma coleta alimenta todos os clientes. As estatísticas
  de CPU usam a diferença entre amostras; a primeira amostra tem CPU zero.
- Cada backend mantém uma conexão SSH com `docker exec ... /agent subscribe`.
  O executável conecta a um socket Unix privado e recebe JSON delimitado por linhas.
- O backend atualiza a monitorização e publica os gráficos através do realtime existente.
- Novos clientes recebem imediatamente a última amostra. Clientes lentos recebem a
  amostra mais recente sem acumular uma fila ilimitada.
- Sem amostra por 150 segundos, os dados deixam de ser considerados atuais. Uma
  conexão silenciosa é fechada após 150 segundos e refeita com intervalo de 15 segundos.
- A remoção de um servidor fecha a subscrição desse backend na reconciliação seguinte.
  O agente continua disponível para os outros KaxaFirme conectados.

## Instalação e compatibilidade

O backend inclui executáveis estáticos para Linux AMD64 e ARM64. O Dockerfile compila
ambos; no desenvolvimento o serviço compila o fonte da pasta `services/server/agent`
com Go e mantém os executáveis ignorados pelo Git em `agent/dist`.

A instalação envia o executável por SSH, verifica SHA-256 e constrói uma imagem
local `FROM scratch`, sem downloads ou acesso à Internet no servidor destino.
O container usa `--restart unless-stopped`, limite de 128 MB e 0.25 CPU, filesystem somente leitura e rede `none`.
Ele consulta o Docker pelo socket e lê métricas do host pelo mount `/:/host:ro`.
Nenhuma porta é publicada e não há token HTTP público: o acesso é autorizado pelo
SSH e pela permissão Docker do utilizador cadastrado.

O nome fixo e o label `io.kaxafirme.agent.protocol=1` permitem reutilização entre
instalações, incluindo instalações simultâneas. Um container desconhecido com esse
nome nunca é substituído. O protocolo v1 é reutilizado sem upgrades automáticos que
possam interromper outros clientes. Os dados e as credenciais das instalações
KaxaFirme não são partilhados pelo agente.

Os servidores cadastrados são ligados no arranque da monitorização. Novos cadastros
iniciam a instalação; o pareamento por curl inicia-a na sincronização inicial.
É necessário que o utilizador SSH já consiga executar Docker sem interação.

`SERVER_AGENT_ENABLED=false` seleciona explicitamente a monitorização SSH anterior.
`MONITORING_ENABLED=false` desativa as verificações periódicas de saúde. Os gráficos
podem continuar a subscrever o agente quando pedidos por um utilizador.

## Limites desta integração

O agente centraliza a monitorização de saúde e os gráficos gerais e individuais dos containers.
Operações administrativas, terminal, listagens de processos e logs individuais, inventário detalhado de
volumes/imagens e backups continuam pelos fluxos existentes. Alertas e respetivos
destinatários continuam configurados por instalação. O agente não é um bloqueio
distribuído de deploys e não suprime alertas de instalações independentes.

## Verificação

Na pasta `services/server/agent`: `GOCACHE=/tmp/kaxa-go-cache go test -race ./...`.
Os testes exercitam métricas do host, respostas Docker, distribuição da mesma
amostra a vários clientes e remoção das subscrições desligadas.

## Política de coleta e preparação antecipada

A saúde geral é recolhida no máximo uma vez por minuto, apenas com clientes
conectados. As estatísticas detalhadas são recolhidas no máximo a cada 5 segundos,
partilhadas entre todas as instalações e visualizadores interessados.

O comportamento de preparação antecipada foi preservado: entrar na aplicação ou
passar pelo menu Recursos pode iniciar a coleta partilhada. As subscrições são
renovadas a cada minuto enquanto a tela está visível, com lease de 5 minutos.
O backend mantém o histórico recente dos gráficos, para abrir a tela já preenchida.
Quando expiram todas as subscrições, fica apenas a coleta de saúde. Sem qualquer
cliente conectado, o agente não consulta o host nem o Docker.

O aquecimento do inventário e das definições Git também foi preservado.
`ORIGIN_PREWARM_ENABLED=false` permite desativá-lo explicitamente.
O agente tem limites de 128 MB e 0.25 CPU; estes limites não limitam o trabalho
que o daemon Docker realiza ao responder às consultas.

As ligações docker-exec usam stdin como sinal de vida: ao fechar a conexão SSH,
o leitor cancela a subscrição. Como proteção adicional contra leitores órfãos,
a subscrição detalhada expira em 45 segundos e a de saúde em 120 segundos;
clientes ativos renovam a conexão sem reinstalar o agente. Numa quebra abrupta,
o fim da coleta detalhada pode aguardar a expiração dessa subscrição adicional.

A consulta individual de um container usa uma subscrição temporária partilhada,
com 20 segundos de tolerância entre pedidos para evitar reconexões repetidas.
Os painéis individuais consultam a cada 5 segundos por padrão e suspendem pedidos
em abas escondidas.

## Subscrições seletivas e inatividade

A ligação agente/backend distingue saúde e estatísticas. A saúde inicial contém
memória, disco e estados. Os pacotes de gráficos seguintes contêm apenas estatísticas
e as respetivas datas, sem voltar a transmitir toda a saúde a cada 5 segundos.
Uma consulta individual pede apenas o nome daquele container. O agente recolhe a
união dos containers pedidos pelos vários clientes uma só vez e filtra os resultados
antes de enviá-los a cada ligação. Gráficos gerais e preparação de todos os recursos
pedem explicitamente todos os containers dos servidores abrangidos.

Os gráficos e a preparação antecipada expiram após cinco minutos sem renovação;
o verificador de expiração corre a cada dez segundos. A consulta individual mantém
uma subscrição temporária por vinte segundos após o pedido. Uma subscrição perdida
por falha de ligação tem ainda a proteção das leases do transporte descritas acima.

O aquecimento de inventário e origens também passa a depender de pedidos recentes.
Consultar redes não mantém uma coleta periódica de volumes ou imagens. Depois de
cinco minutos sem novos pedidos daquele tipo, as atualizações de fundo param; a cache
continua sujeita à política de validade existente e o próximo pedido volta a atualizá-la.
As próprias atualizações de fundo nunca renovam o prazo de interesse.

A monitorização de saúde permanece uma subscrição explícita e permanente do backend,
independente de alguém estar a olhar para a tela: é necessária para estados e alertas.

### Comparação com o funcionamento anterior ao agente

| Comportamento | Antes | Agora |
| --- | --- | --- |
| Saúde | Cada backend consultava por SSH a cada 60 s | Uma coleta do agente a cada 60 s, distribuída aos backends subscritos |
| Gráficos gerais | Um docker stats por servidor em cada backend | Uma coleta do agente partilhada, a cada 5 s |
| Container individual | Consulta/fluxo próprio por instalação | Subscrição seletiva do container; coleta partilhada |
| Preparação antecipada | Entrar ou passar no menu podia pedir todos os servidores acessíveis | Mantida, com pedidos explícitos e a mesma expiração de cinco minutos |
| Inventário em fundo | Podia preparar tipos de dados sem novos pedidos do utilizador | Só os tipos e servidores consultados nos últimos cinco minutos |
| Envio de gráficos | Fluxo geral de todos os containers do servidor | Apenas os containers pedidos por aquela ligação; saúde não se repete em cada pacote |

## Processos do host

O agente inclui a consulta `/agent processes`, acessível apenas por `docker exec`
e pelo socket Unix privado. Lê os PIDs em `/host/proc` e mantém uma amostra
partilhada durante dez segundos, recolhida apenas quando pedida. O backend
partilha também pedidos simultâneos. A CPU usa diferenças entre amostras e pode
ultrapassar 100% quando um processo ocupa vários núcleos; a primeira amostra tem
CPU zero. A memória usa RSS, pelo que somar processos pode contar páginas
partilhadas mais de uma vez. As ações de sinalização continuam por SSH.

Novas instalações recebem o label `io.kaxafirme.agent.processes=1`. Um agente v1
anterior sem este label continua a servir métricas e usa o fallback `ps` para
processos. Atualizar apenas o backend não substitui contentores partilhados já
instalados: é necessário atualizar/recriar esse agente numa janela acordada entre
as instalações ligadas. Não adicione o label manualmente a um executável antigo.
