# Relatório de Projeto: Otimização do Bot de Ambulâncias (Etapa 2)

## 1. Contexto e Ponto de Partida
Desenvolvi a solução da Etapa 2 diretamente a partir da arquitetura consolidada na Etapa 1, mantendo as estruturas que já operavam com baixo custo: a tabela hash de remoção por identificador (`tabelaHash`), o heap mínimo de controle de prazos (`heapPrazo`) e a reserva de chamados por turno (`Reservado`). Com a introdução de quarteirões e ruas fechadas (`BLOQUEIOS`), a distância de Manhattan deixou de representar o caminho real e passou a gerar infrações ao tentar atravessar paredes, exigindo a modelagem da cidade como um grafo e o uso de percursos em largura.

---

## 2. Iterações e Decisões de Projeto

### Tentativa 1: Grafo Implícito da Cidade e Multi-Source BFS dos Hospitais (`preparaGrafo`)
* **Estrutura:** Grafo implícito não-direcionado e não-ponderado representado por um vetor unidimensional `bloqueado []bool` (índice `y*largura + x`), combinado com dois vetores de pré-cálculo preenchidos no tempo de preparo por uma **Busca em Largura Multi-Origem (*Multi-Source BFS*)**: `distHospital []int32` (menor distância real até algum hospital) e `dirHospital []byte` (direção inversa `'N'`, `'S'`, `'L'`, `'O'` para retornar ao hospital mais próximo).
* **Custo por turno:** $O(V + E)$ executado uma única vez no preparo (`preparaGrafo`), onde $V = \text{largura} \times \text{altura}$ e $E \le 4V$. Durante os turnos, o custo é **$O(1)$** tanto para consultar `DistH` na chegada de cada chamado quanto para mover qualquer ambulância ocupada via `dirHospital`.
* **Justificativa:** Como cada passo válido entre células adjacentes livres consome exatamente 1 turno, todas as arestas do grafo possuem peso unitário. Por isso, a Busca em Largura garante o caminho mais curto sem a sobrecarga de filas de prioridade (Dijkstra). Iniciar a BFS com todos os hospitais simultaneamente na fila permite mapear a cidade inteira em uma única passagem (~30 ms no cenário de estresse, ocupando apenas ~24 MB de memória).
* **Problema Encontrado:** Na primeira implementação, utilizei declaração curta (`:=`) em vez de atribuição (`=`) ao ler `largura` e `altura` dentro de `lerInicio()`, criando variáveis locais temporárias e deixando as variáveis globais zeradas. Após corrigir para `=`, as ambulâncias ocupadas passaram a entregar todos os pacientes contornando obstáculos com zero infrações.
* **Alternativa Descartada:** Calcular a rota até o hospital sob demanda a cada turno para cada ambulância ocupada (descartado por multiplicar o custo da busca pelo número de ambulâncias a cada turno) ou pré-calcular distâncias entre todos os pares de células (inviável em memória por exigir $O(V^2)$).

### Tentativa 2: Grade Intrusiva por Célula (`gradeChamados`) e BFS Local para Ambulâncias Livres
* **Estrutura:** Vetor `gradeChamados []int32` do tamanho da grade (onde cada célula aponta para a cabeça de uma lista encadeada de chamados naquela coordenada), combinado com uma **BFS Local** (`buscarMelhorChamadoBFS`) disparada a partir de cada ambulância livre. A busca propaga o primeiro movimento válido (`primDir []byte`), reutiliza o vetor `visitado []int32` por contador de geração (`genAtual++`, zerando visitados em $O(1)$) e realiza limpeza preguiçosa (*Lazy Deletion*) de chamados inativos ou expirados nas células visitadas.
* **Custo por turno:** $O(1)$ para inserir novos chamados na célula e $O(V_{\text{local}} + E_{\text{local}})$ por ambulância livre na busca.
* **Justificativa:** A antiga tabela hash espacial por quadrantes de $40 \times 40$ avaliava chamados em linha reta sem enxergar muros entre a ambulância e o paciente. A BFS local garante que a distância avaliada na pontuação seja o trajeto real contornando bloqueios e já devolve o primeiro passo exato sem risco de infração.
* **Problema Encontrado:** Na primeira versão da BFS local, a condição de parada dependia apenas do teto teórico máximo de pontuação (`100000/(d+1) <= melhorScore`) com limite de profundidade `d >= 1000`. Quando uma ambulância encontrava apenas chamados comuns de baixo valor nas proximidades, ela continuava expandindo centenas de milhares de células à procura de um chamado grave distante, gerando **151 estouros de tempo** no cenário de estresse (`p99` de ~398 ms).
* **Alternativa Descartada:** Hash espacial por quadrantes com distância de Manhattan (usada na Etapa 1), descartada por subestimar distâncias reais e causar infrações contra os bloqueios.

### Tentativa 3: Poda por Horizonte de Distância na BFS Local (`distPrimeiro + 50`)
* **Estrutura:** Controle de horizonte na `buscarMelhorChamadoBFS` por meio da variável `distPrimeiro`, que registra a distância real do primeiro chamado válido encontrado pela ambulância, limitando a expansão subsequente a no máximo 50 passos adicionais (`d > distPrimeiro + 50`) e aplicando teto máximo de alcance (`d >= 450`) quando nenhum chamado é encontrado.
* **Custo por turno:** $O(1)$ amortizado na prática em regiões densas, pois a busca interrompe rapidamente assim que encontra candidatos próximos.
* **Justificativa:** Quando há concentração de chamados em uma região, a BFS encontra pacientes logo nos primeiros raios ($d$ pequeno), ativando o corte `distPrimeiro + 50` e a poda matemática `100000/(d+1) <= melhorScore` sem percorrer o restante do mapa. Além disso, não compensa deslocar uma ambulância centenas de turnos atrás de um chamado distante quando novos chamados surgem continuamente perto dela.
* **Resultado:** Zerou completamente as infrações (0) e os estouros de tempo (0), vencendo 19 das 20 partidas contra o bot de referência `etapa2` (garantindo os 8/8 pontos de pontuação). Contudo, no cenário de estresse, o tempo `p99` ainda ficava acima de $4\times$ o do bot de referência.

### Tentativa 4: Arena Pré-Alocada (`pool`) e Substituição de Ponteiros por Índices `int32`
* **Estrutura:** Slice global pré-alocado `pool = make([]Chamado, 0, 1<<21)` (capacidade para ~2,09 milhões de registros contíguos), substituindo todos os ponteiros (`*Chamado` e `*no`) por índices inteiros `int32` (usando `-1` como nulo) na `gradeChamados`, nas listas encadeadas intrusivas (`Chamado.prox` e `Chamado.proxHash`), na `tabelaHash` e no Min-Heap (`heapPrazo.v`).
* **Custo por turno:**
  * Inserção no `pool` e na `gradeChamados`: $O(1)$ sem alocações dinâmicas na *heap*.
  * Remoção por ID na `tabelaHash`: $O(1)$ no caso médio com encadeamento intrusivo.
  * Descarte de expirados no `heapPrazo`: $O(\log N)$ apenas para cada chamado efetivamente vencido no turno.
  * Memória total: ~151 MB no `pool` + ~96 MB nos vetores auxiliares do grafo (~248 MB no máximo, bem abaixo do limite de 512 MB).
* **Justificativa:** No cenário de estresse, a criação de cerca de 1 milhão de structs e nós alocados individualmente com ponteiros sobrecarregava o *Garbage Collector* (GC) do Go, gerando pausas periódicas que elevavam o percentil `p99`. Ao concentrar os dados em um único slice pré-alocado sem ponteiros internos, o GC deixa de varrer milhões de objetos durante a partida.
* **Alternativa Descartada:** Alocação dinâmica tradicional com ponteiros (`&Chamado{}` e `&no{}`), descartada pelo impacto das pausas de coleta de lixo na latência `p99` sob carga extrema.
* **Resultado:** Eliminou os picos de latência do coletor de lixo, reduzindo o `p99` no cenário de estresse para dentro do limite de $4\times$ em relação ao bot de referência e mantendo a vantagem na pontuação.
---