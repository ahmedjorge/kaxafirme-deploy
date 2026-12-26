# `kxf domains`: publicar os domínios de uma stack local

Publica no Bindnet deste computador os domínios de uma stack Compose, através do KaxaFirme (KXF) local. É o mesmo que
**Domínios → Publicar** na interface: as regras, os conflitos e os certificados são os da API do KXF.

```sh
cd ~/workspace/loja-deploy         # com a stack a correr
kxf domains                        # o que está publicado
kxf domains publish                # as publicações do publish.template
kxf domains publish --auto         # tudo em <nome>.<domínio base>
kxf domains publish api:8080 api.loja.local.com
kxf domains retry api.loja.local.com
kxf domains remove api.loja.local.com
```

## Modos de `publish`

| Modo | O que publica | Domínio |
| --- | --- | --- |
| Template (sem argumentos) | As publicações do `publish.template` do projeto | Pergunta cada um e propõe o sugerido pelo KXF; `--domain <publicação>=<domínio>` evita a pergunta; `--only` escolhe quais |
| `--auto [<domínio base>]` | As do template e os serviços com a etiqueta `kxf.publish.port` | `<nome>.<domínio base>`; sem domínio base, propõe `<stack>.<zona local>` |
| `<serviço>[:<porta>] <domínio>…` | Um serviço ligado à rede `wnet` | O indicado. A porta só é precisa se o serviço expuser várias |

Mostra sempre o que vai publicar e pede confirmação. `--yes` aceita os domínios sugeridos e não pergunta; `--dry-run` só mostra. O que
já está publicado fica como está. Para mudar o domínio de uma publicação, remova-a e publique de novo, ou edite-a na interface.

O comando espera pelo resultado. Termina com 0 se ficou tudo publicado, 1 se algo falhou ou foi cancelado e 2 se o
comando estiver errado.

## Que stack

É a que foi levantada a partir da pasta atual (ou de uma pasta acima, ou de `--dir`), pelo que o Compose regista nos containers. Se a
pasta tiver várias, escolha com `--stack`. Nos modos template e automático, uma stack que o KXF ainda não conheça é acrescentada à sua lista,
depois de confirmar; os containers não são alterados.

## Segurança

- Funciona só com um KXF a correr no Docker deste computador; um contexto Docker remoto é recusado. Com vários KXF, escolha com
  `--kxf <container>`.
- Quem usa o Docker local já administra esta instalação. O comando cria, dentro do backend, um token de 15 minutos em nome do
  primeiro administrador ativo, limitado a servidores e stacks e só às rotas de que precisa. O token nunca sai do container
  e é revogado no fim, também com Ctrl+C. As ações ficam na auditoria.
- Os valores das variáveis da stack ficam no servidor; o comando nunca os recebe.

## Limites

- Não funciona com o KaxaFirme Desk (sem Docker) nem com servidores remotos: use a interface.
- O certificado é o do Bindnet; `--no-ssl` publica só em HTTP. Os dispositivos têm de usar o DNS do Bindnet.

Código: `cli/internal/domains`.
