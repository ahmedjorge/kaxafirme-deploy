# Auditoria, erros e bases de dados em containers

## Auditoria

A auditoria regista agora:

- utilizador, nome, e-mail e papel atual;
- página visualizada e instante de entrada;
- tempo permanecido na página quando ocorre navegação;
- ação administrativa semântica, recurso e resultado;
- método, endpoint, IP, user-agent, duração e request ID;
- severidade, categoria, fingerprint e diagnóstico dos erros.

Erros cujo stack começa em `chrome-extension://`, `moz-extension://` ou `safari-web-extension://` são classificados como externos. Eles não contam como falha da aplicação e são deduplicados por sessão/fingerprint.

## Backup de base de dados sem porta exposta

Para PostgreSQL ou MySQL:

1. Crie/edite um target e selecione o servidor.
2. Escolha `Executar dentro do container`.
3. Selecione o container sincronizado.
4. Revise ou edite o script apresentado.
5. Use `Testar origem` para validar o container e a ferramenta de dump.

O backend executa o script usando `docker exec`, recebe o dump por `stdout`, aplica compressão e envia o artefacto aos storages configurados. Nenhuma porta da base de dados precisa ser publicada.

O restore também usa `docker exec -i` com `psql` ou `mariadb/mysql` dentro do mesmo container.

Scripts personalizados são código privilegiado. Apenas administradores podem alterar targets; o conteúdo do script é ocultado nos logs de auditoria e o job regista um fingerprint SHA-256 para identificar exatamente a versão executada.

## Consulta de disco

A capacidade do filesystem é obtida diretamente com `df`, sem iniciar container auxiliar. `docker system df`, que pode demorar em hosts com muitas camadas e volumes, atualiza em segundo plano e fica em cache pelo período definido em `DOCKER_DISK_USAGE_CACHE_SECONDS`.
