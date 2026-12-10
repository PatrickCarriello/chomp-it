# Chomp It! — Plano de execução

> Documento vivo. Registra as decisões de design e o plano técnico e de publicação.
> Última revisão: 2026-12-10 (ordem dos mundos mantida; passos da v1.1 descritos).

## 1. Conceito

Puzzle por turnos jogado no terminal. O personagem anda por um tabuleiro de casas.
**Cada casa só pode ser atravessada uma vez**: ao sair dela, ela vira pedra.

- **Vitória:** passar por **todas** as casas jogáveis da fase. A casa inicial já conta como visitada.
- **Derrota:** ficar sem movimento possível enquanto ainda houver casa não visitada.
- **Por turnos:** nada acontece sem uma tecla. O jogador pensa o tempo que quiser.
- **Sem inimigos.** O desafio é só o tabuleiro.
- **Fases fixas,** com curva de dificuldade. Nada de geração aleatória no jogo. As fases são escolhidas
  e ajustadas à mão, a partir de rascunhos que podem vir da ferramenta `tools/levelgen` (ver §9).
- Não há itens obrigatórios a comer. Os itens que existem são **poderes** que dão uma ação especial
  (ver §4).

## 2. Regras de pontuação, desfazer e tempo

### Desfazer
- **Um uso por tentativa.** Desfaz o último movimento.
- O uso fica **registrado no resultado** da fase. Completar sem desfazer vale mais pontos.
- Quando o jogador fica preso e ainda tem o desfazer, o jogo oferece *Desfazer* ou *Reiniciar*.
  Sem desfazer disponível, oferece só *Reiniciar*.
- Reiniciar (`R`) começa uma tentativa nova, com o desfazer disponível de novo.

### Tempo (duas contagens)
| Contagem | Como funciona | Muda? |
|---|---|---|
| **Tempo da primeira conclusão** | Soma o tempo de **todas** as tentativas, desde a primeira vez que a fase foi aberta até a primeira vitória | Nunca, fica gravado |
| **Melhor tempo** | Tempo de uma **única** tentativa vitoriosa (reiniciar zera o relógio) | Sim, sempre que o jogador bater o recorde |

- O relógio só corre enquanto a tentativa está valendo. Ele para na pausa (`Esc`), quando o jogador
  fica preso e na tela de resultado.
- **Na pausa, o tabuleiro fica escondido.** Com o relógio parado, a pausa não pode servir para
  planejar o caminho de graça.
- Sair no meio de uma tentativa (pelo menu de pausa ou fechando o jogo) soma o tempo dela ao tempo da
  primeira conclusão, se a fase ainda não tiver sido concluída.
- Os dois tempos aparecem no mapa de fases e na tela de vitória.

### Pontuação ✅
Todas as vitórias têm o mesmo número de movimentos (um por casa), então movimentos não servem para
pontuar. A fórmula:

```
pontos = base + bônus_sem_desfazer + bônus_tempo
  base               = nº de casas da fase × 10
  bônus_sem_desfazer = 50% da base, se o desfazer não foi usado
  bônus_tempo        = até 50% da base, decrescendo linearmente do 0 s até o "tempo-alvo" da fase
```

- Os pesos de 50% e 50% foram mantidos depois do playtest.
- O **tempo-alvo** vem da dificuldade da fase, medida pelo solver ao longo de uma solução:
  ```
  tempo_alvo = 1 s por movimento + 2,5 s por decisão, arredondado para cima em 5 s (mínimo 10 s)
  ```
  Um *movimento* é uma tecla: um deslize no gelo conta 1, uma casa dupla conta 2. Uma *decisão* é um
  passo em que alguma outra jogada perderia a fase: o momento em que é preciso pensar. A fórmula foi
  calibrada pelo playtest dos mundos 1 a 3 (os 2 s por casa ficavam folgados nas fases fáceis e bons
  nas difíceis): a 1-10 continua com 80 s, as fáceis ficam mais justas e as dos mundos 8 e 9 ganham
  tempo.
- O valor fica no arquivo da fase (`target_time`). Um teste exige que ele seja o da fórmula, e
  `levelcheck -fix-targets` o reescreve.
- Cada fase guarda a **melhor pontuação**. A pontuação total do jogador é a soma das melhores.
- Não há estrelas, só a pontuação.

## 3. Controles

| Ação | Teclas |
|---|---|
| Mover | Setas ou `W A S D` |
| Ação especial (usar poder) | **Configurável:** `Espaço` (padrão), `F` ou `Z` |
| Desfazer (1×) | `U` ou `Backspace` (não usa `Z`, que pode ser a ação) |
| Reiniciar fase | `R` |
| Pausa / menu | `Esc` |

## 4. Elementos de fase (progressão)

Cada elemento novo é apresentado com **cerca de 10 fases**:

1. **2 a 3 fases de introdução**, em que o elemento é óbvio e quase ensina sozinho.
2. **4 a 5 fases de exploração**, que usam o elemento de formas variadas.
3. **2 a 3 fases de combinação** com os elementos anteriores.

### Catálogo
| # | Elemento | Comportamento |
|---|---|---|
| 0 | Casa comum / parede / vazio | Base do jogo |
| 1 | Seta de mão única ✅ | Só pode ser atravessada no sentido da seta: entra e sai seguindo a seta |
| 2 | Casa dupla ✅ | **Precisa** ser atravessada 2 vezes (racha na 1ª, vira pedra na 2ª); conta 2× para vencer. Confirmado no playtest |
| 3 | Teleporte (par) ✅ | Entrar em um leva ao outro, e os dois contam como visitados. Até 4 pares por fase, cada um com sua letra (`A` a `D`) e sua cor |
| 4 | Gelo ✅ | Ao entrar no gelo, o personagem continua deslizando na mesma direção, e cada casa deslizada conta como visitada. Para quando a próxima casa não pode ser atravessada (parede, pedra, seta contrária) ou ao chegar numa casa que não é gelo. O deslize inteiro é um movimento só (e um desfazer só) |
| 5 | Chave e porta ✅ | Atravessar a chave a pega. A porta só pode ser atravessada com uma chave na mão, e **cada porta gasta uma chave** (várias portas pedem várias chaves). A tela mostra as chaves na mão |
| 6 | Botão e grade ✅ | A grade começa fechada (`G`) ou aberta (`g`) e só pode ser atravessada aberta. Pisar num botão (`o`) **inverte todas as grades**: as fechadas abrem e as abertas fecham. O botão é atravessado uma vez, então cada botão inverte as grades uma vez só |
| 7 | Poder: **pular** ✅ | O item (`↷`) dá um pulo. Com a tecla de ação e uma direção, o personagem pula a casa vizinha, seja ela qual for (pedra, parede, grade fechada...), desde que esteja dentro do tabuleiro, e cai na seguinte, que precisa poder ser atravessada normalmente. A casa pulada não é atravessada. O pulo conta como um movimento |
| 8 | Poder: **quebrar pedra** ✅ | O item (`╳`) dá uma quebra. Com a tecla de ação e uma direção, o personagem quebra a pedra vizinha e pisa nela: a casa é atravessada mais uma vez, sem efeito nenhum (uma chave, botão ou item já usado não age de novo, uma seta não manda na saída) e continua pedra. Só pedras (casas já usadas) podem ser quebradas, não paredes. A quebra conta como um movimento |

Os poderes (7 e 8) são **itens recolhidos na própria fase**, o que limita o uso. **Os usos acumulam:**
cada item recolhido dá um uso, e a tela mostra quantos o jogador tem. A ação é ativada pela tecla de
ação seguida de uma direção; `Esc` cancela, e uma direção impossível mantém a mira. Com os dois
poderes na mão, apertar a tecla de ação de novo troca de poder (pular → quebrar → cancela).

### Backlog para versões futuras (ideias)
- Casa que só pode ser a **última** visitada (saída).
- Casas coloridas que precisam ser visitadas **em ordem**.
- Ponte: um cruzamento que pode ser atravessado duas vezes, uma na horizontal e outra na vertical.
- Casa que "empurra" o personagem para uma direção ao entrar.
- Itens de poder novos (por exemplo, mudar de direção no gelo ou atravessar uma parede).

**Próximo passo (v1.1, ainda não iniciado):** escolher os elementos da versão; a sugestão é começar
pela casa de saída, a regra mais simples de explicar e a que mais muda o planejamento. Cada versão pode
ter menos elementos que o previsto (por exemplo, saída e ponte, +20 fases). Cada elemento é um PR, como
na v1.0, com:
1. a regra no motor (`internal/game`), com testes, e o suporte no solver e no `levelcheck`;
2. o caractere no formato de fase, o símbolo e as cores nos 3 temas, e a regra de 16 cores;
3. a legenda, a ajuda e o texto de introdução nos 10 idiomas, e a man page;
4. um mundo de 10 fases com dificuldade crescente, 1 ou 2 delas reaproveitando elementos anteriores,
   com o tempo-alvo gerado pelo `levelcheck -fix-targets`.

## 5. Plano de conteúdo

| Marco | Fases | Elementos |
|---|---|---|
| **Protótipo (v0.x)** | ~20 | 0, 1 e começo do 2 |
| **v1.0 (primeira publicação nas lojas)** | **100** | 0 a 8 |
| **v1.1, v1.2, …** | +~50 por versão | ~4 a 5 elementos novos por versão, do backlog |

Distribuição proposta para a v1.0, em 10 "mundos" de 10 fases:

| Mundo | Fases | Tema |
|---|---|---|
| 1 | 1–10 | Básico: tabuleiros pequenos (~5×5 a 8×8), formas e becos |
| 2 | 11–20 | Setas de mão única |
| 3 | 21–30 | Casa dupla |
| 4 | 31–40 | Teleporte |
| 5 | 41–50 | Gelo |
| 6 | 51–60 | Chave e porta |
| 7 | 61–70 | Botões / alavancas |
| 8 | 71–80 | Poder: pular |
| 9 | 81–90 | Poder: quebrar pedra |
| 10 | 91–100 | Desafios finais combinando tudo (cada fase junta 3 ou mais elementos; 1 a 10 soluções) |

**O mapa de fases é agrupado por mundo**, para não virar uma lista enorme quando o jogo passar de
150 fases.

### Dificuldade medida por mundo (2026-12-09)
Médias por fase, medidas pelo `levelcheck`. *Decisão* é um passo em que outra jogada perderia a fase;
*soluções* é a mediana do número de caminhos que vencem (menos = mais apertado).

| Mundo | Tema | Casas | Movimentos | Decisões | Decisões por movimento | Tempo-alvo | 1ª → 10ª fase | Soluções |
|---|---|---|---|---|---|---|---|---|
| 1 | Básico | 22 | 21 | 5,8 | 0,27 | 38 s | 15 → 80 s | 5,5 |
| 2 | Setas | 31 | 30 | 10,8 | 0,36 | 60 s | 30 → 100 s | 1 |
| 3 | Casa dupla | 26 | 27 | 7,0 | 0,26 | 47 s | 20 → 90 s | 19 |
| 4 | Teleporte | 32 | 30 | 9,1 | 0,31 | 55 s | 25 → 95 s | 4,5 |
| 5 | Gelo | 32 | 28 | 9,6 | 0,34 | 54 s | 20 → 75 s | 3 |
| 6 | Chave e porta | 30 | 29 | 9,1 | 0,32 | 54 s | 30 → 90 s | 2,5 |
| 7 | Botão e grade | 33 | 31 | 10,3 | 0,33 | 60 s | 25 → 95 s | 3,5 |
| 8 | Pular | 30 | 28 | 14,4 | 0,51 | 67 s | 25 → 105 s | 16 |
| 9 | Quebrar | 30 | 31 | 14,9 | 0,48 | 71 s | 35 → 90 s | 12 |
| 10 | Final | 40 | 38 | 15,0 | 0,40 | 78 s | 60 → 90 s | 2 |

- **Mundo 2 acima do 3:** as fases de setas quase sempre têm uma solução só e são mais longas. A casa
  dupla, que vem depois, é a mais folgada de todas. O playtest dos mundos 1 a 3 aprovou essa
  progressão.
- **Mundos 4 a 7 no mesmo patamar** (54 a 60 s): nenhum é claramente mais difícil que outro.
- **Degrau nos poderes (8 e 9):** quase o dobro de decisões por movimento. É o salto de dificuldade
  esperado no fim do jogo.
- **Cada mundo reaproveita os anteriores** em 1 ou 2 fases. Trocar dois mundos de lugar exige refazer
  essas fases.

### Regras de desbloqueio
- As fases concluídas podem ser rejogadas.
- Só a **próxima** fase não concluída fica disponível. As demais ficam bloqueadas.
- **As fases novas sempre entram no fim da lista.** Cada fase tem um **ID estável**, como
  `w02-l05` ou um slug, e não um índice numérico. Assim os saves de versões antigas continuam válidos.

## 6. Tabuleiro e tela

- **Tamanho máximo fixo: 32×20 casas.** Cada casa ocupa 2 colunas no terminal, então o tabuleiro
  cheio usa 64×20, mais a moldura e a barra de informações. Cabe em um terminal de ~80×26.
- O tabuleiro inteiro fica sempre visível. Não há câmera rolando, porque o jogador precisa ver tudo
  para planejar.
- As fases iniciais usam uma área menor, centralizada.
- Se o terminal for menor que o mínimo, o jogo mostra o aviso "Aumente a janela do terminal".
- O 64×64 da ideia original foi descartado: não cabe em terminais comuns.

## 7. Telas

1. **Menu inicial:** Novo jogo (pede confirmação se já houver progresso), Continuar, Mapa de fases,
   Opções e Sair.
2. **Mapa de fases:** mundos e fases, com estado (✓ concluída / ▶ próxima / 🔒 bloqueada),
   melhor pontuação, tempos e uso do desfazer.
3. **Jogo:** tabuleiro, nome e número da fase, casas restantes, relógio, poderes em mãos, desfazer
   disponível e barra de teclas.
4. **Vitória / derrota:** resultado, tempos, pontuação e as opções Próxima, Repetir e Mapa.
5. **Opções** ✅: idioma, tecla de ação (`Espaço` / `F` / `Z`) e cores: fundo escuro (padrão),
   fundo claro ou sem cores. Todo elemento tem um desenho próprio, então o jogo funciona sem cores.
6. **Ajuda** ✅ (no menu inicial e na pausa): legenda dos elementos já desbloqueados, com o desenho
   e o efeito de cada um. Os que o jogador ainda não encontrou ficam escondidos, com o aviso de que
   outros aparecem conforme ele avança.

## 8. Idiomas

Inglês, chinês (simplificado), hindi, espanhol, francês, alemão, bengali, português, russo e japonês ✅.

- Os textos ficam em `internal/i18n/locales/<código>.json` embutidos no binário, com chaves como
  `menu.new_game`. Um teste garante que todo idioma tem exatamente as mesmas chaves do inglês.
- O idioma vem do `$LANG` (ou do idioma de exibição do Windows) e pode ser trocado em Opções.
- Um teste garante que todos os textos, em todos os idiomas, cabem num terminal de 80×26 em todas as
  telas e fases (e nas colunas do mapa).
- Chinês e japonês têm largura dupla, tratada com `go-runewidth`.
- O árabe saiu da lista: os terminais mostram mal a escrita da direita para a esquerda. **Decidido:
  alemão no lugar.**
- Pedir revisão de falantes nativos antes da v1.0.

## 9. Stack técnica

- **Go** gera um binário estático e faz cross-compile para Linux, Windows e macOS.
- **`github.com/gdamore/tcell/v2`** cuida do terminal. Tem poucas dependências, já está empacotado no
  Debian e suporta o console do Windows.
- **Poucas dependências, de propósito:** o Debian exige que cada dependência Go também seja um pacote
  Debian.
- O save fica em JSON em `os.UserConfigDir()/chomp-it/` (`~/.config/chomp-it` no Linux,
  `%AppData%\chomp-it` no Windows). O arquivo tem um campo de versão, para permitir migrações.

### Estrutura
```
cmd/chomp-it/main.go
internal/
  game/      regras puras: estado, movimento, elementos, vitória/derrota, desfazer, poderes (sem I/O)
  level/     parser + fases embutidas (go:embed levels/**/*.txt)
  score/     pontuação e tempos
  save/      progresso e configurações
  i18n/      traduções (locales/*.json)
  ui/        telas e renderização (tcell)
levels/      arquivos de fase, um por fase, organizados por mundo
tools/
  levelcheck/ valida as fases, prova que têm solução (ou explica por que não), conta soluções
              e mostra uma solução passo a passo (-show)
docs/
  PLANO.md
  chomp-it.6 man page (exigida pelo Debian)
.goreleaser.yaml
packaging/  atalho .desktop, ícone e script do AppImage
```

### Formato de fase (rascunho)
```
id: w01-l03
name: level.w01_l03
target_time: 45
---
#########
#S......#
#.##.##.#
#.......#
#########
```
`S` = início, `.` = casa, `#` = parede, espaço = fora do tabuleiro. Cada elemento novo ganha um
caractere próprio: `> < ^ v` para as setas, `2` para a casa dupla, `a` a `d` para os teleportes (cada
letra aparece em exatamente 2 casas, que formam o par), `~` para o gelo, `k` para a chave, `D` para
a porta, `o` para o botão, `G`/`g` para a grade fechada/aberta e `j` para o item de pulo.

### Dicas na tela
Uma fase pode ter `hint: hint.<nome>` no cabeçalho. A dica é uma chave de tradução, exibida acima do
tabuleiro. É usada nas fases que apresentam um elemento novo. Um teste garante que toda dica usada
existe nas traduções.

### Ferramentas de produção de fases
Com mais de 100 fases e +50 por versão, as ferramentas viram prioridade:
- O **solver** (`internal/solver`) roda no CI por meio de `levels/levels_test.go`: uma fase sem
  solução quebra o build.
  - Antes de buscar, ele procura motivos óbvios de impossibilidade e os explica: casas isoladas,
    paridade de tabuleiro de xadrez e mais de um beco sem saída.
  - A busca poda estados sem saída (casas restantes desconectadas, mais de um beco). Um teste compara
    com a busca sem podas em centenas de tabuleiros aleatórios. Um 32×20 aberto é resolvido em
    milissegundos.
  - **As podas assumem só casas comuns.** Cada elemento novo (setas, gelo, teleporte…) exige revisar
    as podas no mesmo PR.
- **`go run ./tools/levelcheck [-show] [arquivos ou pastas]`** dá o veredito de cada fase, o número de
  soluções (um indicador de dificuldade) e, com `-show`, uma solução numerada no tabuleiro. Uma fase sem solução, ou com solução trivial demais, quebra o build.
- Um **modo de teste** no próprio jogo: `chomp-it --play arquivo.txt`. O `R` relê o arquivo do disco,
  então dá para editar e testar sem reabrir o jogo. Nada é salvo.
- **`go run ./tools/levelgen -w 7 -h 6 [-arrows N] [-doubles N] [-teleports N]`** gera rascunhos a
  partir de um caminho aleatório que nunca se cruza (só nas casas duplas), então todo rascunho tem
  solução. Nos teleportes, o caminho entra numa casa nova e salta para outra casa nova longe dali.
  O gelo (`-ice N`) só é posto onde o caminho continua valendo com o deslize: onde ele segue reto, ou
  onde ele vira porque a casa à frente é parede ou já foi gasta. Chaves e portas (`-keys N`) são
  postas no caminho numa ordem em que ele sempre chega a cada porta com uma chave na mão. Botões e
  grades (`-buttons N -gates M`): cada grade começa aberta ou fechada conforme o número de botões
  que o caminho pisa antes dela, para que ele sempre a encontre aberta. Com `-jumps N`, o caminho pode
  pular duas casas em linha reta (ao acaso ou quando fica preso), e um item de pulo é posto antes de
  cada pulo; os rascunhos que **só** se resolvem pulando vêm primeiro. As
  setas são postas em trechos retos do caminho, apontando para onde ele segue. Os rascunhos saem
  ordenados do mais difícil para o mais fácil (menos soluções, mais bifurcações). Para as setas, ele
  mostra também quantas soluções haveria sem elas, o que indica o quanto as setas restringem.
  O designer escolhe e ajusta os rascunhos. Um `-fill` menor (0,6 a 0,7) deixa mais paredes internas
  e costuma dar fases mais difíceis; com `-fill` alto, as salas abertas têm centenas de soluções.
- Um **editor de fases** no terminal, opcional, depois da v0.x.

## 10. Fases de execução

| Fase | Entregas |
|---|---|
| **0. Fundação** ✅ | Licença MIT, `go mod`, CI no GitHub Actions (testes, lint, build Linux/Windows/macOS), checar se o nome `chomp-it` está livre no Debian, Snap e winget |
| **1. Núcleo** ✅ | `internal/game` com testes: movimento, casa vira pedra, vitória/derrota, desfazer 1×; renderização básica de 1 fase |
| **2. Telas e progresso** ✅ | Menu, mapa por mundos, save, opções (tecla de ação, idioma), relógio duplo, pontuação, i18n com pt e en |
| **3. Ferramentas** ✅ | Parser final, solver e lint de fases no CI, modo `--play` |
| **4. Protótipo v0.x** ✅ | 20 fases (mundo 1 + mundo 2 + começo do 3), playtest aprovado |
| **5. Conteúdo v1.0** ✅ | Elementos 3 a 8 implementados, 100 fases, 10 idiomas, ajuda e legenda, man page. Um PR por elemento (com o seu mundo de 10 fases), depois idiomas, ajuda e man page |
| **6. Polimento** ✅ | Fallback para 16 cores, respeito a `NO_COLOR`, temas de cores, `--version`, `--help`, `--reset-progress` |
| **7. Distribuição rápida** | §11.A |
| **8. Repositórios oficiais** | §11.B (adiado até o jogo ter usuários) |
| **9. Assinatura no macOS** | §11.C (quando houver conta de desenvolvedor Apple) |

## 11. Publicação

### A. Canais sem aprovação de terceiros (dias)
Todos a partir do GoReleaser, disparado pela criação de uma tag `vX.Y.Z`:

| Canal | Comando do usuário |
|---|---|
| GitHub Releases ✅ | download de `.tar.gz` (Linux e macOS), `.zip` (Windows), `.deb` e AppImage, para `amd64` e `arm64`; `checksums.txt` assinado com cosign |
| **Snap Store** (loja oficial do Ubuntu) ⚙️ | `sudo snap install chomp-it` |
| PPA no Launchpad | `sudo add-apt-repository ppa:<usuario>/chomp-it && sudo apt install chomp-it`. Precisa de um pacote-fonte Debian (`debian/`), então fica junto da §11.B |
| Homebrew (macOS e Linux) ✅ | `brew install PatrickCarriello/tap/chomp-it` |
| AUR (Arch) ⚙️ | `yay -S chomp-it-bin` |
| **winget** (oficial da Microsoft) ⏳ | `winget install PatrickCarriello.ChompIt` (via PR em `microsoft/winget-pkgs`) |
| Scoop (Windows) ✅ | `scoop install chomp-it`, depois de adicionar o bucket |

✅ = publicado desde a v1.0.1. ⏳ = PR da v1.0.1 em revisão na Microsoft. ⚙️ = configurado no
GoReleaser; publica quando o segredo do canal existir (ver `docs/RELEASING.md`).

No Windows, um `.exe` sem assinatura pode disparar o aviso do SmartScreen. A assinatura de código é
opcional e paga.

### B. Repositórios oficiais: Debian → Ubuntu (2 a 6 meses)
Para `sudo apt install chomp-it` funcionar no Ubuntu **sem PPA**, o caminho é entrar no Debian. O
Ubuntu importa os pacotes do Debian automaticamente para o *universe*.

> **Situação (2026-12-08): adiado.** O ITP [#1156774](https://bugs.debian.org/1156774) foi
> encerrado no mesmo dia por um desenvolvedor Debian: "é um jogo novo" não justifica um pacote. O
> Debian costuma recusar programas novos e pequenos, sem usuários, empacotados pelo próprio autor.
> **Decisão:** não insistir agora. Os usuários de Linux já têm o `.deb` e o AppImage das releases, o
> Homebrew e, em breve, o Snap. Tentar de novo quando houver sinais de uso (downloads, estrelas, pedidos
> de pacote) ou alguém do Debian interessado, de preferência sondando antes a lista do Debian Games
> Team (`debian-devel-games@lists.debian.org`). A pasta `debian/` continua no repositório e no CI.

**Pré-requisitos** ✅: licença livre, `debian/copyright` exato, man page, build sem acesso à rede e
todas as dependências já empacotadas no Debian. A pasta `debian/` é testada no CI num container Debian
sid, só com as bibliotecas do Debian e sem avisos do `lintian` além do ITP. Os comandos de cada passo
estão em `docs/DEBIAN.md`.

#### Passos para quando retomar
1. **Esperar o gatilho:** sinais de uso (downloads nas releases, estrelas, pedidos de pacote nas
   issues) ou um desenvolvedor Debian interessado no jogo.
2. **Sondar antes de abrir bug:** escrever para `debian-devel-games@lists.debian.org` apresentando o
   jogo (link, quem usa, pacote pronto e testado no CI) e perguntar se o time aceitaria o pacote e se
   alguém patrocinaria o envio. Só seguir se houver interesse.
3. **ITP:** reabrir o #1156774 (mensagem `reopen 1156774` para `control@bugs.debian.org`) ou abrir um
   novo com `reportbug wnpp`. A justificativa precisa dizer **quem usa o jogo**, o que ele traz que os
   jogos de puzzle do Debian não têm, que o mantenedor vai cuidar do pacote e quem é o sponsor, se já
   houver um.
4. **Atualizar `debian/`:** nova entrada em `debian/changelog` para a versão atual (`X.Y.Z-1`) com
   `* Initial release. (Closes: #NNNNNNN)`, e tirar `--suppress-tags initial-upload-closes-no-bugs` do
   job `debian` do CI. Conferir que o job passa: as bibliotecas do sid mudam com o tempo.
5. **Tag** `vX.Y.Z` da versão que o changelog cita (a release normal). O pacote-fonte é essa tag mais
   `debian/`.
6. **Chave OpenPGP:** criar, publicar e cadastrar na conta do mentors.debian.net.
7. **Pacote-fonte assinado:** `git archive` da tag como `.orig.tar.gz`, depois `dpkg-buildpackage -S
   -sa -d`, depois `dput mentors`.
8. **Pedir sponsor:** abrir um bug RFS contra `sponsorship-requests`, com o modelo que o mentors gera.
   O Debian Games Team e o Debian Go Packaging Team são os mais indicados.
9. **Revisão:** atender os pedidos do sponsor, que pode mover `debian/` para o salsa.debian.org.
10. **Caminho no Debian:** fila NEW (de dias a semanas), depois `unstable`, depois `testing`, depois a
    próxima versão estável.
11. **Ubuntu:** o pacote é sincronizado para a próxima versão do Ubuntu cujo *Debian Import Freeze*
    ainda não passou. Versões já lançadas, incluindo as LTS, **não** recebem o pacote; para elas ficam
    o Snap e o PPA.
12. **Atualizações** (+50 fases por versão): nova entrada no changelog e novo upload pelo sponsor, sem
    novo ITP. Depois de alguns envios dá para pedir o status de *Debian Maintainer* e enviar sem
    sponsor.
13. **Fedora (opcional):** *package review* no Bugzilla com sponsor.

### C. Assinatura e notarização no macOS (quando houver conta de desenvolvedor Apple)
Hoje os binários do macOS não são assinados. O macOS bloqueia o arquivo baixado pelo navegador; o
cask do Homebrew remove a marca de quarentena na instalação, e o README ensina o `xattr` para quem
baixa o `.tar.gz`. Com um certificado **Developer ID** e a **notarização** (a Apple analisa o binário
na nuvem e registra que ele foi aprovado), o jogo abre sem aviso e o cask não precisa mais remover a
quarentena.

- **Não é a App Store:** um jogo de terminal não vai para a Mac App Store. A distribuição continua
  pelas releases do GitHub e pelo Homebrew.
- **Não precisa de Mac para assinar:** o GoReleaser assina e notariza no Linux do CI (seção
  `notarize.macos`, com a ferramenta quill). Um Mac só é necessário para testar o resultado.

#### Passos
1. **Conta:** inscrever-se no Apple Developer Program como pessoa física (US$ 99 por ano, Apple ID
   com verificação em duas etapas). A aprovação leva de horas a dias.
2. **Certificado Developer ID Application:**
   - gerar a chave e o pedido de certificado (CSR) no Linux:
     `openssl req -new -newkey rsa:2048 -nodes -keyout devid.key -out devid.csr -subj "/CN=Patrick Carriello Alves/C=BR"`;
   - em *Certificates, Identifiers & Profiles*, criar um certificado **Developer ID Application**
     com o `devid.csr` e baixar o `.cer`;
   - juntar chave e certificado num `.p12` com senha:
     `openssl x509 -inform DER -in developerID_application.cer -out devid.pem` e
     `openssl pkcs12 -export -inkey devid.key -in devid.pem -out devid.p12`.
3. **Chave da API do App Store Connect** (usada para notarizar): em *Users and Access → Integrations →
   App Store Connect API*, criar uma *Team Key* com o papel **Developer**. Anotar o *Issuer ID* e o
   *Key ID* e baixar o `.p8`, que só pode ser baixado uma vez.
4. **Segredos do repositório chomp-it** (Actions):
   - `MACOS_SIGN_P12`: `base64 -w0 devid.p12`;
   - `MACOS_SIGN_PASSWORD`: a senha do `.p12`;
   - `MACOS_NOTARY_ISSUER_ID` e `MACOS_NOTARY_KEY_ID`;
   - `MACOS_NOTARY_KEY`: `base64 -w0` do `.p8`.

   Guardar os originais (`devid.key`, `.p12`, `.p8`) num gerenciador de senhas e apagar as cópias
   soltas.
5. **PR de configuração:**
   - seção `notarize.macos` no `.goreleaser.yaml`, ativa só quando `MACOS_SIGN_P12` existir
     (`enabled: '{{ isEnvSet "MACOS_SIGN_P12" }}'`), com `wait: true` e `timeout: 20m`;
   - os cinco segredos passados como variáveis de ambiente no `release.yml`;
   - a configuração e a verificação documentadas no `docs/RELEASING.md`.
6. **Testar numa release:** num Mac, baixar o `.tar.gz` pelo navegador e conferir:
   - `codesign -dv --verbose=4 chomp-it` mostra `Authority=Developer ID Application: …`;
   - `spctl -a -vvv -t install chomp-it` mostra `source=Notarized Developer ID`;
   - o jogo abre com dois cliques, sem aviso.
7. **Depois do teste, em outro PR:** tirar do cask o passo que remove a quarentena e tirar a dica do
   `xattr` do README e do `docs/RELEASING.md`.

#### Limitações
- **Binário solto não leva o "carimbo" da notarização** (*staple*): na primeira execução, o macOS
  consulta a Apple pela internet. Sem rede, pode mostrar o aviso uma vez.
- **Validade:** o certificado vale 5 anos. Se a assinatura anual não for renovada, os binários já
  notarizados continuam abrindo, mas as versões novas não podem ser notarizadas: remover os segredos
  para que o `enabled` desligue a seção e as releases voltem a sair sem assinatura.
- **Windows é outro processo:** o aviso do SmartScreen exige um certificado de assinatura de código
  próprio, também pago.

## 12. Decisões em aberto

- [x] Fórmula final da pontuação: **pesos de 50% e 50% mantidos**; o tempo-alvo passa a vir da dificuldade
  da fase (1 s por movimento + 2,5 s por decisão).
- [x] Árabe ou outro idioma no lugar: **alemão**.
- [x] Licença: **MIT**.
- [x] Visual: **mantido**, com mais contraste: pedra `▒▒` num cinza mais forte, casa dupla rachada `◆`
  e, no tema Claro, chave e porta em âmbar escuro.
- [x] Ordem dos mundos 2 a 9: **mantida**, com as fases como estão (ver a dificuldade medida na §5).
- [x] Casa dupla: **precisa** ser atravessada 2 vezes (mantido após o playtest).
- [x] Playtest das 20 fases do protótipo: progressão aprovada. O tempo-alvo de ~2 s por casa fica
  folgado nas fases fáceis, mas está bom nas difíceis; **mantido**.
- [x] Poderes: **acumulam** (cada item dá um uso).
