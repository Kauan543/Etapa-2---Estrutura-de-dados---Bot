# Relatório de Projeto: Equipa de Otimização

O código foi desenvolvido 100% em cima da base do bot ingênuo de referência. Abaixo está o histórico evolutivo de todas as tentativas, decisões de projeto, estruturas utilizadas, custos e alternativas descartadas.

---

### 1ª Tentativa: Tabela Hash de IDs para Remoção
* **Estrutura:** Tabela hash indexada por ID (`tabelaHash`).
* **Custo por turno:** $O(1)$ para remoções diretas.
* **Descrição e Decisão:** Criamos uma tabela hash para auxiliar na remoção de chamados por ID. Inicialmente não houve diferença perceptível de desempenho, mas esta estrutura provou ser essencial para dar suporte às etapas seguintes. É acionada sempre que o servidor avisa que um chamado foi recolhido por outra equipe.

### 2ª Tentativa: Introdução da Função de Pontuação (Score)
* **Estrutura:** Cálculo algorítmico baseado em valor e distâncias.
* **Custo por turno:** $O(N)$ sobre os chamados ativos ao varrer a lista.
* **Descrição e Decisão:** Criamos a função `calcularPontos` para substituir a escolha cega por menor distância, priorizando chamados com base em custo-benefício.
  * *Por que a fórmula funciona:* O valor do chamado (que varia de 5 a até 100+ para graves) fica no numerador, puxando a ambulância para ocorrências valiosas. No denominador, somamos a distância da ambulância até o chamado mais a distância do chamado até o hospital (`distanciaA + distanciaH`), garantindo que a ambulância não atenda um chamado perto dela que a deixe isolada de tudo.
  * *Problema encontrado:* Como os chamados graves valiam muito, todas as ambulâncias livres do mapa avistavam o mesmo chamado com score gigante e corriam juntas para o mesmo ponto. Apenas uma atendia e as outras perdiam vários turnos, tornando o desempenho pior que o do bot ingênuo.

### 3ª Tentativa: Controlo de Conflitos com vetor de Reservados
* **Estrutura:** Slice booleano de reservados (`reservados := make([]bool, len(chamados))`).
* **Custo por turno:** $O(1)$ por verificação.
* **Descrição e Decisão:** Criamos um mecanismo de reserva dentro de `jogarTurno` para evitar que múltiplas ambulâncias corressem atrás do mesmo chamado. Houve uma melhora, mas ainda muito tímida, mantendo o bot atrás do ingênuo devido ao gargalo global de varredura.

### 4ª Tentativa: Ajuste de Pesos na Fórmula de Pontuação
* **Estrutura:** Ajuste de ponderação matemática na função de score.
* **Custo por turno:** $O(N)$.
* **Descrição e Decisão:** Tentamos colocar um peso maior na distância da ambulância até o chamado (por ser um objetivo de risco que o adversário pode roubar) em comparação com a distância até o hospital (onde o paciente já está garantido). Houve uma melhora quase insignificante, continuando atrasada em relação ao ingênuo.

### 5ª e 6ª Tentativas: Filtro de Viabilidade e Correção de Lógica
* **Estrutura:** Filtro condicional de prazo na função de pontuação.
* **Custo por turno:** $O(N)$.
* **Descrição e Decisão:**
  * Na 5ª tentativa, criamos um filtro para evitar viagens desperdiçadas: se `turno_atual + distanciaA < chamado.Prazo`, a pontuação deveria ser zero (ambulância não chega a tempo). No entanto, ocorreu uma piora enorme.
  * Na 6ª tentativa, descobrimos o erro: a condição estava invertida (`<` em vez de `>`, sendo o correto `turno_atual + distanciaA > chamado.Prazo`), somada a um erro de nomenclatura de variável. Com o ajuste corrigido, o bot finalmente superou o desempenho do bot ingênuo nos casos pequeno e médio, mas ainda travava no caso de estresse.

### 7ª Tentativa: Tentativa de Ordenação com QuickSort e Busca Binária
* **Estrutura:** Ordenação rápida de slice e Busca Binária unidimensional.
* **Custo por turno:** $O(N \log N)$ para ordenar + $O(\log N)$ para busca.
* **Descrição e Decisão:** Tentamos ordenar o slice global de chamados usando QuickSort e aplicar busca binária pelo eixo X para que a ambulância só olhasse a faixa próxima.
  * *Alternativa descartada:* Um slice é unidimensional. Ordenar pelo eixo X permitia achar a faixa horizontal (ex: $X=500$ a $600$), mas essa faixa cortava o mapa inteiro verticalmente no eixo Y, obrigando a testar milhares de chamados espalhados na vertical. A alternativa foi descartada por ineficiência geométrica.

### 8ª Tentativa: Implementação da Hash Espacial
* **Estrutura:** Tabela Hash Espacial (`tabelaHashP`) dividindo o mapa em células de $50 \times 50$ (quarteirões) com listas encadeadas.
* **Custo por turno:** $O(1)$ amortizado por ambulância (consultando apenas 30 a 100 chamados na vizinhança direta).
* **Descrição e Decisão:** Substituiu a busca binária por uma hash espacial. Enquanto a busca binária forçava testar cerca de 20.000 chamados, a hash espacial restringe a visão da ambulância ao seu quarteirão. Houve um salto expressivo de desempenho, mas o modo estresse ainda sofria com timeout devido à remoção de expirados que varria a lista inteira linearmente.

### 9ª Tentativa: Árvore AVL para Gestão de Prazos
* **Estrutura:** Árvore AVL ordenada primariamente pelo Prazo (com desempate secundário por ID).
* **Custo por turno:** $O(\log N)$ para remoções na AVL.
* **Descrição e Decisão:** Implementamos uma árvore AVL para gerir e expurgar os chamados expirados de forma logarítmica. Contudo, no cenário de estresse extremo com centenas de milhares de nós, a árvore ainda apresentava gargalos de rebalanceamento.
  * *Alternativa descartada:* Varredura linear global em *slice* ($O(N)$), porque causava gargalos insustentáveis e estouro de tempo limite (*Time Limit Exceeded*) em cenários de estresse.

### 10ª Tentativa: Introdução de Atributos Auxiliares e Otimizações Finais
* **Estrutura:** Campos adicionais na struct (`Ativo`, `DistH`, `Reservado`), Hash Espacial expandida ($TAM = 100003$), busca tática em duas passadas ($3 \times 3$ expandindo para $5 \times 5$) e *Lazy Deletion*.
* **Custo por turno:** $O(1)$ amortizado para busca e remoção orgânica.
* **Descrição e Decisão:**
  * Acréscimo de `Ativo`, `DistH` (pré-cálculo da distância ao hospital feito uma única vez na chegada do chamado) e `Reservado` (substituindo buscas custosas por marcação direta de turno).
  * Uso de *Lazy Deletion* (remoção orgânica na lista da hash espacial quando a ambulância encontra um nó inativo) e busca em duas passadas para priorizar a urgência imediata.