# Stacks locais: operar sem converter

Uma stack levantada à mão (`docker compose up`, `make run`) numa pasta do servidor é operada pelo KaxaFirme (KXF) a partir
dessa pasta. O KXF não copia nem altera ficheiros do projeto: a pasta continua a ser a fonte do Compose e das variáveis.

## O que funciona sem conversão

| Ação | O que faz |
| --- | --- |
| Aplicar | Lê os ficheiros da pasta e recria só o que mudou. Não constrói imagens nem substitui as que já existem no servidor; descarrega as que faltam |
| Recriar, Pull e recriar | Recria um container com os ficheiros que o levantaram |
| Down e Iniciar | «Iniciar» volta a levantar a stack a partir da pasta |
| Ver Compose | Mostra os ficheiros da pasta e a configuração resolvida |
| Infraestrutura | Migra serviços para partilhados, e de volta, com os dados ([shared-services.md](shared-services.md)) |

Converter continua disponível, para quem quer editar o Compose e as variáveis no KXF.

## Como encontra os ficheiros

O Compose regista em cada container a pasta, os ficheiros `-f` e os `--env-file`. É frequente os serviços de um projeto terem sido
levantados com ficheiros diferentes (por exemplo, a base de dados com um ficheiro de portas). Cada serviço é aplicado com os seus;
um serviço ainda sem container usa os ficheiros usados por último. O KXF guarda essa informação para depois de um «Down».

Se os ficheiros de um serviço já não existirem, o seu container fica como está. Se não existir nenhum, a ação é recusada com o caminho
em falta.

No servidor Local, os ficheiros são lidos por um contentor auxiliar que monta a pasta só para leitura.

## Limites

- As variáveis do terminal de quem levantou a stack não são conhecidas: só contam os ficheiros de ambiente.
- Com serviços partilhados, um `docker compose up` feito à mão volta a ligar a stack aos seus próprios serviços, com os dados
  antigos. Aplique as mudanças no KXF.
- Construir imagens e atualizar o Git da pasta continuam a fazer-se no projeto.
- Stacks do Portainer e as do próprio KXF ficam de fora.

Código: `services/server/src/modules/stacks/host-deploy.ts`. Teste com Docker: `host-deploy.e2e.docker.spec.ts`.
