# Todo o KaxaFirme

Abrir o [index.html](index.html): a barra em baixo troca de proposta e de ecrã.

| À espera de decisão | Ideia | Uma stack | Criar |
|---|---|---|---|
| **J · Vidro** | Vidro sobre luz, com uma esfera viva ao centro | Interruptores e uma barra de memória | Quatro perguntas; a esfera ganha forma |
| **K · Vitrina** | Cada stack é uma capa com a imagem do site | Capa grande; volta-se atrás escolhendo a imagem do dia | Escolher um modelo e vê-lo mudar |
| **L · Maquete** | Servidores e stacks em 3D, vistos de cima | Aberta em camadas | Pousar camada sobre camada |

São esboços com quatro ecrãs: entrada, início, uma stack e um formulário. Só a escolhida é desenhada por inteiro, com os 171 formulários.

Recusadas: A, B e C, por parecerem um painel qualquer; D, E e F, elegantes mas iguais entre si. A G, a H e a I foram apagadas a pedido:
escrever pedidos lembrava um terminal, e o KaxaFirme existe para não ser preciso nenhum.

## O problema de hoje

Está em [hoje/](hoje/) e no [inventário](inventario/): 213 formulários com 1066 campos, menus longos e o mesmo assunto em vários sítios.
Nas propostas ficam 171 formulários, sem perder nenhum campo: `node verificar.mjs` confirma-o.

## O que ainda não existe no código

- J: mudar o limite de memória com a stack a correr, a partir do painel.
- K: fotografar cada site, também no momento de cada cópia.
- L: nada de novo nos dados; só o desenho em 3D.
- Desfazer depois de agir, e a fila «A decorrer» comum a todas as páginas.
- Guardar o rascunho de um formulário fechado a meio.
- Procurar ou fazer (Ctrl K) em todo o painel.
- As leituras em movimento: as linhas são desenhadas com números inventados; no produto seguem a resposta e o consumo verdadeiros.

## Para reutilizar

`shared/sketch` tem a barra dos esboços; `shared/live` tem o orbe, a linha viva, os anéis e os mosaicos; `shared/forms` tem os formulários; `shared/app` tem as listas, as
janelas e os estados.
