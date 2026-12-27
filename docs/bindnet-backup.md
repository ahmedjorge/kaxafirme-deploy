# Cópias de segurança do Bindnet

O KaxaFirme (KXF) guarda as cópias de segurança do Bindnet integrado, com a agenda, a retenção e os armazenamentos que já usa
para o resto. O Bindnet cifra cada cópia antes de a entregar: o KXF nunca recebe a frase-passe nem dados legíveis.

## A regra

- É criada uma só vez, quando o Bindnet se emparelha com permissão de cópia ou, até uma hora depois, quando a permissão é dada
  mais tarde. A primeira cópia é pedida logo.
- Diária às 03:30, 14 cópias. Pode ser alterada como qualquer outra; o tipo não muda.
- Usa **um** armazenamento do grupo do servidor: o MinIO mais antigo ou, sem MinIO, o mais antigo. Sem nenhum, a integração
  mostra o que falta e o KXF volta a tentar de hora a hora.
- Apagada pela pessoa, não volta a ser criada. Ao apagar a regra, as cópias ficam no KXF, mas o Bindnet deixa de as listar.
- Remover a integração pausa a regra e mantém as cópias. Voltar a integrar o mesmo Bindnet retoma-a.
- Outro Bindnet (outra CA) no mesmo servidor não usa a regra nem lê as cópias do primeiro: é preciso apagar a regra antiga.

## Cada cópia

1. O KXF pede a cópia (`POST /api/integrations/v1/backup`), sempre por HTTPS e com a CA do Bindnet.
2. Confere o tamanho (até 64 MB), a soma SHA-256 e o cabeçalho de cópia cifrada. Se algo falhar, nada é guardado.
3. Guarda-a e volta a ler o que ficou no armazenamento, para confirmar que está inteira. **Não é um teste de restauro**: só o
   Bindnet, com a frase-passe, abre a cópia.
4. Comunica o resultado. Só com uma cópia guardada o Bindnet suspende as suas automáticas; se o KXF deixar de as fazer, ele volta
   a fazê-las e avisa.

## Restaurar

Só no painel do Bindnet, em **Cópias de segurança → Voltar atrás**. O KXF recusa restaurar um `.bnbk` em qualquer destino.

## API para o Bindnet

| Rota | Resposta |
| --- | --- |
| `GET /api/integrations/bindnet/backups` | `[{id, name, sizeBytes, createdAt}]` |
| `GET /api/integrations/bindnet/backups/{id}/download` | O ficheiro, com `X-Backup-Sha256` |

Só a partir da rede privada e com `Authorization: Bearer <chave>`. A chave é entregue ao Bindnet no emparelhamento, muda a cada
emparelhamento e o KXF guarda só o seu hash. Não há rota para apagar ou alterar cópias.

## Voltar a uma versão anterior do KXF

Uma versão que não conhece o tipo `BINDNET` falha ao ler a lista de regras. Elimine a regra do Bindnet antes de voltar atrás.
