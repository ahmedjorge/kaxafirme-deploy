# Revisão de arquitetura: segurança e desempenho

## Recomendação principal

Não é recomendada uma reescrita completa. TypeScript, NestJS e React não são o gargalo observado. As operações lentas são processos externos (`ssh`, `docker`, `du`, dumps e transferências) e continuariam lentas numa API reescrita em Go, Rust ou Java.

## Evolução recomendada

1. Manter o painel e a API em TypeScript.
2. Mover todas as operações demoradas para workers BullMQ, com progresso realtime e limites de concorrência por servidor.
3. Introduzir cache curto para inventários de Docker, disco e métricas. A consulta de disco já segue este modelo: capacidade imediata e inventário detalhado em segundo plano.
4. Quando o número de servidores crescer, criar um agente pequeno por servidor. Go é uma boa opção para esse agente por produzir binário único, consumir pouca memória e integrar bem com Docker. A comunicação deve usar mTLS, identidade individual por servidor e comandos permitidos por lista explícita.
5. Manter SSH como fallback e para instalação inicial do agente, não como transporte permanente de cada operação.

## Segurança

- Separar permissões de visualizar, operar containers, editar scripts e administrar utilizadores.
- Tratar scripts personalizados como código privilegiado: apenas administradores, histórico de alteração, conteúdo ocultado nos logs e confirmação antes da execução.
- Usar credenciais curtas por servidor/storage e rotação periódica; evitar connection strings desencriptadas no frontend numa próxima revisão.
- Registar request ID, utilizador, IP, user-agent, duração, resultado e origem do erro, como implementado no novo modelo de auditoria.
- Definir retenção/arquivo para auditoria e exportação para um sistema append-only quando houver requisitos de conformidade.

## Desempenho

- Evitar iniciar containers auxiliares para consultas simples como `df`.
- Executar inventários independentes em paralelo e nunca bloquear a resposta rápida por cálculos de tamanho.
- Calcular tamanhos de volumes apenas sob pedido e publicar o resultado por realtime.
- Limitar dumps simultâneos por servidor para evitar saturar CPU, disco e rede.
- Para bases grandes, preferir formatos nativos paralelos (`pg_dump -Fd -j`) quando o destino permitir diretórios/arquivos múltiplos; manter o dump SQL para portabilidade.

## Próxima etapa de maior retorno

O maior ganho estrutural virá de um worker/agent por servidor com fila por host, cancelamento real, timeouts e métricas. Uma troca total da API teria custo elevado e pouco efeito sobre os tempos observados.
