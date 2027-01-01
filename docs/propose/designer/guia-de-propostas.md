# Guia de propostas de desenho

Como desenhar um ecrã antes de o programar: o agente apresenta propostas que se abrem e experimentam no
navegador, a pessoa escolhe, e só depois se escreve código. Serve para qualquer projeto. O que muda de um para
outro está em [Adaptar ao projeto](#adaptar-ao-projeto).

Neste guia, «pessoa» é quem decide o desenho, e «agente» quem o faz.

## Resumo para colar no AGENTS.md ou CLAUDE.md

```markdown
## Desenho: primeiro a proposta, depois o código

- Qualquer alteração ao desenho ou à estrutura de um ecrã começa por 1 a 3 propostas em HTML, em
  `docs/propose/designer/<ecrã>/<data>-<hora>-<letra>-<nome>/`, com uma ficha: propósito, base, o que muda e decisão. Não se escreve código real antes de a pessoa escolher.
- Cada proposta funciona: carrega-se, escreve-se, arrasta-se, e vê-se o resultado. Usa só dados inventados.
- As propostas diferem na estrutura, não só na cor. Nenhuma perde uma função que o ecrã já tem.
- Limpas, modernas, elegantes, fáceis de entender e de ler. O mais usado à vista, o raro a um toque.
- Painel lateral só quando há muitos dados escondidos. Uma opção só resolve-se na própria linha.
- Tema claro e escuro, teclado, telemóvel e «menos movimento» fazem parte da proposta.
- As propostas antigas ficam guardadas. Quando a pessoa gosta de partes de várias, faz-se uma nova que as junta.
- Antes de mostrar: abrir no navegador, tirar fotografias, carregar em tudo e corrigir.
- Regra completa: `docs/propose/designer/guia-de-propostas.md`.
```

## 1. O processo

1. **Perceber o ecrã de hoje.** Ler o código e a documentação. Fazer uma lista de tudo o que o ecrã mostra e
   permite: essa lista é o que nenhuma proposta pode perder.
2. **Perceber o problema.** Escrever numa frase o que custa hoje à pessoa («para copiar um ficheiro é preciso abrir
   três ecrãs»). Uma proposta que só muda as cores não resolve nada.
3. **Escolher as tarefas principais.** Três a cinco coisas que se fazem ali todos os dias. Ficam à vista e com o
   menor número de toques.
4. **Desenhar 1 a 3 propostas.** Uma, se o caminho é claro. Três, se há mesmo escolhas de estrutura a fazer.
5. **Verificar** (secção 8), antes de mostrar.
6. **Apresentar**: abrir as propostas no navegador e dizer, em poucas linhas, o que distingue cada uma, qual se
   recomenda e porquê.
7. **Ouvir e juntar.** É normal a pessoa querer «o topo da C com os separadores da A». Faz-se uma proposta nova com
   essa combinação, harmonizada, e mantêm-se as anteriores.
8. **Aprovação explícita.** «Gostei» de uma parte não é aprovação do todo. Regista-se na ficha a escolha e a data.
9. **Implementar** o que foi aprovado (secção 9). O que entrar depois disso é desenho novo, e pede aprovação.

Dá para avançar com as partes aprovadas enquanto as outras esperam, desde que não dependam delas.

## 2. Organização

```text
docs/propose/designer/
  README.md                      índice, feito a partir das fichas
  guia-de-propostas.md           este guia
  new.py                         começa uma proposta a partir de outra
  join.py                        prepara as propostas para se abrirem sozinhas
  shared/<assunto>/              cores, ícones, peças e dados inventados comuns
  <ecrã>/
    README.md                    notas comuns às propostas do ecrã
    index.html                   gerado: todas, com o seletor de letras
    <aaaa-mm-dd>-<hhmm>-<letra>-<nome>/
      ficha.md                   propósito, base, o que muda, estado e decisão
      proposta.html              o que se edita
      index.html                 gerado: cópia completa, que já não muda
```

- **Uma pasta por ecrã e, lá dentro, uma por proposta**, com a data, a hora e a letra. Pelo nome vê-se a ordem e o assunto.
- **Cada proposta leva a sua ficha.** Diz para que serve, de qual parte, o que muda, o que ainda não existe no código, o
  estado (em desenho, à espera de decisão, aprovada, parte usada noutra, substituída, recusada) e o que a pessoa decidiu e quando.
- **A família inteira.** A proposta cobre todos os ecrãs ligados ao assunto, e não só o que foi nomeado. Tudo o que a pessoa pediu
  fica à vista no seletor, nunca escondido como «estado».
- **Diferentes na ideia**, e não só na posição das coisas. Se a pessoa recusar todas, muda-se de ideia em vez de retocar.
- **Um reajuste é uma proposta nova.** Parte-se da anterior com `new.py`, que a copia e regista a base. Nunca se reescreve
  uma proposta já mostrada.
- **A cópia fixa protege o que se mostrou.** As peças comuns continuam a melhorar sem mudar as propostas antigas.
- **Um só ficheiro para mostrar.** O `index.html` do ecrã traz todas, com um seletor ao fundo. Poupa separadores abertos e
  funciona em qualquer computador; `index.html#c` abre logo a C.
- **Sem dependências da internet**: letras do sistema, ícones e imagens embutidos.
- **Peças comuns em `shared/`**: as propostas comparam-se melhor quando só muda o que se está a decidir.
- **«Para onde foi cada coisa».** Num redesenho, uma tabela com cada função de hoje e o sítio dela em cada proposta.
  Prova que nada se perdeu.
- **Marcar o que é novo.** Uma lista do que a proposta mostra e o programa ainda não sabe fazer. Evita aprovar por
  engano semanas de trabalho.
- **Ficheiros curtos**: dados, peças, comportamento e estilos separados; até cerca de 150 linhas cada um.

## 3. Conteúdo

- **Só dados inventados.** Nunca nomes, endereços, máquinas ou fotografias verdadeiras, nem em capturas. Para endereços,
  usar os reservados a exemplos (`192.0.2.0/24`, `example.com`).
- **Dados plausíveis e incómodos**: um nome comprido, uma lista com um só elemento, outra com quarenta, um valor a zero.
- **Todos os estados**, com um botão para os trocar: normal, vazio, a carregar, sem ligação, erro, só leitura, sem
  permissão.
- **Linguagem de pessoas.** «Sem ligação», e não «ECONNREFUSED». Botões com verbos: «Guardar», «Enviar», «Parar».
- **A mesma palavra para a mesma coisa** em todo o produto. Se a pessoa prefere um termo, muda-se em todo o lado.
- **Textos curtos.** Uma linha de apoio só quando acrescenta alguma coisa. Se um ecrã precisa de explicação, falta-lhe
  desenho.

## 4. Estrutura e usabilidade

- **Um assunto de cada vez.** Cada ecrã responde a uma pergunta. O estado geral vê-se em dois segundos.
- **Hierarquia pela frequência**: o de todos os dias à vista; o ocasional a um toque; o raro no menu «…».
- **Escolher o recipiente pelo conteúdo:**

| O que há a mostrar | Onde |
|---|---|
| Uma opção | interruptor na própria linha |
| Duas a cinco opções ligadas | abre por baixo da linha |
| Um formulário curto ou uma confirmação | janela ao centro |
| Muitos dados de apoio | painel lateral |
| Um objeto com vida própria | página própria |

- **Painel lateral é exceção.** Em todo o lado, cansa e esconde.
- **Não repetir uma lista fixa ao lado** quando se pode mostrar primeiro a lista e depois o elemento aberto.
- **Agrupar pelo que a pessoa pensa**, não pelo que o código separa. Em relações entre dois lados, duas colunas: «o que eu
  faço lá» e «o que ele faz aqui».
- **Carregar num objeto abre-o.** As outras ações ficam ao lado ou no menu do botão direito, e também no teclado.
- **Mostrar o resultado logo.** O interruptor muda ao toque; se o pedido falhar, volta atrás e diz porquê.
- **O que se pode desfazer não se pergunta**: faz-se e oferece-se «Anular». O que não se pode desfazer pede confirmação,
  com o nome do que vai acontecer no botão («Apagar 3 ficheiros», e não «OK»).
- **O perigoso não fica junto do comum**, e nunca é a ação sugerida.
- **Nada salta.** Um valor que muda a cada segundo atualiza-se no sítio, sem redesenhar a página, sem perder o foco
  nem o que se estava a escrever ou arrastar.
- **Trabalho demorado vê-se**: progresso, quanto falta, pausa e cancelar, sem prender o resto.
- **Modos de ver** (rápido, compacto, completo) em vez de um ecrã que tenta servir todos. Mudar de modo mantém o assunto
  aberto.

### Funcional, e não só bonito

Num ecrã de trabalho, como ficheiros, tabelas ou listas grandes, a proposta mostra o trabalho a ser feito:

- escolher vários (com Ctrl, Shift e uma caixa), e agir sobre todos;
- procurar e filtrar, com o resultado à medida que se escreve;
- ordenar por qualquer coluna;
- atalhos de teclado e menu do botão direito;
- arrastar de um sítio para outro, com o destino a acender-se;
- conflitos resolvidos no momento («já existe: manter os dois, substituir, saltar»);
- uma fila do que está a decorrer.

## 5. Estética

**Princípios:** limpo, calmo, moderno, elegante. O espaço separa melhor do que as linhas. Uma cor de destaque, usada para dizer
«isto está ativo» ou «carregue aqui», e nunca para enfeitar.

| Elemento | Valor usado | Regra |
|---|---|---|
| Letra | sem serifa do sistema, 14 a 15 px no corpo, entrelinha 1,55 | dois pesos: normal e médio |
| Títulos | 1,4 rem na página, 1 rem na secção | tamanho antes de negrito |
| Texto de apoio | 0,78 rem, cor esbatida | nunca para o que é essencial |
| Números que mudam | algarismos de largura fixa | não tremem ao mudar |
| Espaço | múltiplos de 4 px; 16 a 20 px dentro dos cartões | mais espaço entre grupos do que dentro deles |
| Cantos | 12 px em cartões e botões, 10 px nos pequenos | os de dentro, menores do que os de fora |
| Botões | 40 px de altura, 34 px nos pequenos | um só principal por zona |
| Alvo de toque | 40 px ou mais, também em ícones pequenos | a área pode ser maior do que o desenho |
| Largura de leitura | 620 px numa coluna; 1040 a 1180 px no ecrã largo | linhas curtas leem-se melhor |
| Ícones | um só conjunto, traço de 2 px | com texto ou nome acessível |

**Cor por significado**, definida uma vez em variáveis e com um valor para cada tema:

- fundo, cartão, linha, texto e texto esbatido;
- destaque (ativo, ação principal);
- azul para informação, âmbar para aviso, vermelho para perigo;
- fundo suave da própria cor (cerca de 14 % de opacidade) em marcas e etiquetas, com o texto na cor cheia.

O estado nunca depende só da cor: leva também ícone ou texto.

**A cara do produto.** Se o produto tem um elemento que o identifica, mantém-se igual em todos os ecrãs e modos. Muda de
tamanho, não de forma. Perguntar à pessoa qual é antes de mexer nele.

**A evitar:** degradés e sombras sem função, cartões dentro de cartões, tudo centrado, cinco cores na mesma lista, emojis
em vez de ícones, texto cinzento-claro sobre branco, e caixas de números que ninguém usa.

## 6. Movimento

O movimento explica de onde veio uma coisa e para onde foi.

- Resposta ao toque: 100 a 150 ms. Abrir e fechar: 200 a 250 ms. Entrada da página: até 380 ms, com 50 ms entre blocos.
- Anima-se `transform` e `opacity`; evita-se animar tamanho e posição de muita coisa.
- Um só movimento contínuo por ecrã, lento e discreto, para dizer «está vivo».
- Com `prefers-reduced-motion`, tudo aparece logo.
- A entrada só corre uma vez: atualizar dados não a repete.

## 7. Acessibilidade e adaptação

- Tudo se faz com o teclado, com o foco sempre visível. `Esc` fecha, e o foco volta ao sítio de onde se saiu.
- Elementos certos: `button`, `label`, `table`, `role="switch"`. Botões só com ícone têm nome.
- Contraste de 4,5:1 no texto e 3:1 em ícones e contornos, nos dois temas.
- Num diálogo aberto, o resto da página não recebe foco.
- Funciona a 360 px de largura sem deslizar para o lado, e com o texto aumentado a 200 %.
- O que só aparece ao passar o rato tem de estar também no telemóvel e no teclado.

## 8. Qualidade: antes de mostrar

Abrir no navegador e confirmar cada ponto. Ler o código não chega.

- [ ] Abre sem erros na consola, a partir do ficheiro, sem servidor.
- [ ] Todos os botões fazem alguma coisa, e os que não fazem dizem o que fariam.
- [ ] As tarefas principais fazem-se do princípio ao fim.
- [ ] Todos os estados foram vistos: vazio, erro, sem ligação, só leitura.
- [ ] Claro e escuro, largo e 360 px, em fotografias vistas uma a uma.
- [ ] Nada cortado, sobreposto ou desalinhado; nomes compridos incluídos.
- [ ] Teclado: percorrer, abrir, fechar, e o foco não se perde.
- [ ] Nenhuma função de hoje ficou de fora (conferir pela lista do passo 1).
- [ ] Nenhum dado verdadeiro.
- [ ] O índice, a tabela «para onde foi cada coisa» e a lista do que é novo estão feitos.

**Como apresentar:** poucas linhas, com o que distingue cada proposta, a recomendada e uma pergunta. Abrir só as
propostas, sem outros separadores. Não dizer «implementado» do que é só desenho.

## 9. Da proposta ao código

- **Copiar a intenção, não o HTML.** A proposta é descartável; o código segue as regras e as peças do projeto.
- **Nenhum texto, estado ou função desaparece** em silêncio. Se algo não dá para fazer, diz-se e decide-se com a pessoa.
- **Todas as plataformas acompanham**: se o ecrã existe em mais do que uma, dizer em quais ficou feito.
- **Ensaiar sem riscos**: dados inventados, pasta e sessão próprias, nunca os botões de uma instalação a uso.
- **Ensaiar a navegação real**, e não só cada página aberta do zero: abrir A, voltar, abrir B. Um ensaio que redesenha
  tudo a cada passo esconde erros.
- **Comparar lado a lado** a fotografia do programa com a da proposta.
- **Segurança também é desenho**: o que dá acesso diz a quem e até quando, e retira-se no mesmo sítio. O que vem de fora nunca se abre
  como programa ou página de confiança.
- Documentar o que mudou e o que ficou por provar.

## Adaptar ao projeto

Preencher antes da primeira proposta:

| | Neste projeto |
|---|---|
| Quem usa, e para quê | |
| Três a cinco tarefas diárias | |
| Plataformas e larguras | |
| Cores, letra, ícones e cantos já existentes (ficheiro) | |
| Elemento que identifica o produto e não muda | |
| Palavras a usar e a evitar | |
| O que nunca se pode tocar num ensaio | |
| Quem aprova | |

Se o projeto já tem um sistema de desenho, as cores e medidas dele prevalecem sobre as da secção 5.
