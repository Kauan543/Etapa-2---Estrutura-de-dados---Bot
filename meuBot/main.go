// Utilizado mesmo codigo do bot ingenuo de referencia
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Chamado struct {
	ID        int
	X, Y      int
	Valor     int
	Prazo     int
	Ativo     bool //para saber se recolhido ou expirado
	DistH     int  // distância ao hospital mais próximo
	Reservado int  // último turno em que alguma ambulância o escolheu
}

type Ambulancia struct {
	ID    int
	X, Y  int
	Livre bool
}

type Hospital struct {
	X, Y int
}

// estrutura tabela hash
// utilizado para remoção por ID
// ---------------------------------
const TAM_HASH = 100003

type tabelaHash struct {
	posicoes [TAM_HASH]*no
}

type no struct {
	chamado *Chamado
	proximo *no
}

//---------------------------------------
// estrutura tabela hash
//usado para slice de chamados para proximidade

// ----------------------------------------
const TAM_HASHP = 100003
const TAM_CELULA = 50

type tabelaHashP struct {
	posicoes [TAM_HASHP]*noP
}

type noP struct {
	chamado *Chamado
	proximo *noP
}

// ----------------------------------------------
// Arvore avl para remoção do expirados

// -----------------------------------------------
type noAvl struct {
	chamado *Chamado
	Alt     int
	esq     *noAvl
	dir     *noAvl
}

func altura(a *noAvl) int {
	if a == nil {
		return -1
	}
	return a.Alt
}
func maior(x, y int) int {
	if x > y {
		return x
	}
	return y
}
func atualizaAltura(a *noAvl) {
	a.Alt = 1 + maior(altura(a.esq), altura(a.dir))
}
func insere(no *noAvl, chamado *Chamado) *noAvl {
	if no == nil {
		return &noAvl{
			chamado: chamado,
			Alt:     0,
		}
	}
	if chamado.Prazo < no.chamado.Prazo {
		no.esq = insere(no.esq, chamado)
	} else if chamado.Prazo > no.chamado.Prazo {
		no.dir = insere(no.dir, chamado)
	} else {
		if chamado.ID < no.chamado.ID {
			no.esq = insere(no.esq, chamado)
		} else if chamado.ID > no.chamado.ID {
			no.dir = insere(no.dir, chamado)
		}
	}
	atualizaAltura(no)
	return rebalanceia(no)
}
func Remove(no *noAvl, chamado *Chamado) *noAvl {
	if no == nil {
		return nil
	}

	if chamado.Prazo < no.chamado.Prazo {
		no.esq = Remove(no.esq, chamado)
	} else if chamado.Prazo > no.chamado.Prazo {
		no.dir = Remove(no.dir, chamado)
	} else {
		if chamado.ID < no.chamado.ID {
			no.esq = Remove(no.esq, chamado)
		} else if chamado.ID > no.chamado.ID {
			no.dir = Remove(no.dir, chamado)
		} else {
			if no.esq == nil {
				return no.dir
			}
			if no.dir == nil {
				return no.esq
			}
			antecessor := no.esq
			for antecessor.dir != nil {
				antecessor = antecessor.dir
			}
			no.chamado = antecessor.chamado
			no.esq = Remove(no.esq, antecessor.chamado)
		}
	}

	atualizaAltura(no)
	return rebalanceia(no)
}
func RotacaoDireita(a *noAvl) *noAvl {
	b := a.esq
	a.esq = b.dir
	b.dir = a

	atualizaAltura(a)
	atualizaAltura(b)
	return b
}
func RotacaoEsquerda(a *noAvl) *noAvl {
	b := a.dir
	a.dir = b.esq
	b.esq = a

	atualizaAltura(a)
	atualizaAltura(b)
	return b
}
func fator(a *noAvl) int {
	if a == nil {
		return 0
	}
	return altura(a.esq) - altura(a.dir)
}
func rebalanceia(a *noAvl) *noAvl {
	fb := fator(a)

	if fb > 1 {
		if fator(a.esq) < 0 {
			a.esq = RotacaoEsquerda(a.esq)
		}
		return RotacaoDireita(a)
	}

	if fb < -1 {
		if fator(a.dir) > 0 {
			a.dir = RotacaoDireita(a.dir)
		}
		return RotacaoEsquerda(a)
	}

	return a
}
func Minimo(no *noAvl) *noAvl {
	if no == nil {
		return nil
	}
	atual := no
	for atual.esq != nil {
		atual = atual.esq
	}
	return atual
}

// ------------------------------------------------
func (thP *tabelaHashP) hashP(chave int) int {
	a := chave % TAM_HASHP
	if a < 0 {
		a += TAM_HASHP
	}
	return a
}
func (thP *tabelaHashP) adiciona(chamado *Chamado) {
	chave := thP.chaveTrecho(chamado.X, chamado.Y)
	n := thP.hashP(chave)
	novo := &noP{
		chamado: chamado,
		proximo: thP.posicoes[n],
	}
	thP.posicoes[n] = novo
}
func (thP *tabelaHashP) chaveTrecho(x, y int) int {
	col := x / TAM_CELULA
	lin := y / TAM_CELULA

	return (col * 1000) + lin
}
func (thP *tabelaHashP) remove(id, x, y int) bool {
	chave := thP.chaveTrecho(x, y)
	n := thP.hashP(chave)
	atual := thP.posicoes[n]
	var anterior *noP = nil
	for atual != nil {
		if atual.chamado.ID == id {
			if anterior == nil {
				thP.posicoes[n] = atual.proximo
			} else {
				anterior.proximo = atual.proximo
			}
			return true
		}
		anterior = atual
		atual = atual.proximo
	}
	return false
}

func (th *tabelaHash) hash(id int) int {
	a := id % TAM_HASH
	if a < 0 {
		a += TAM_HASH
	}
	return a
}
func (th *tabelaHash) busca(id int) (*Chamado, bool) {
	n := th.hash(id)
	atual := th.posicoes[n]
	for atual != nil {
		if atual.chamado.ID == id {
			return atual.chamado, true
		}
		atual = atual.proximo
	}
	return nil, false
}
func (th *tabelaHash) adiciona(chamado *Chamado) {
	n := th.hash(chamado.ID)
	novo := &no{
		chamado: chamado,
		proximo: th.posicoes[n],
	}
	th.posicoes[n] = novo
}

// retorna true se removeu e falso caso nao encotrado
func (th *tabelaHash) removePorID(id int) bool {
	n := th.hash(id)
	atual := th.posicoes[n]
	var anterior *no = nil
	for atual != nil {
		if atual.chamado.ID == id {
			if anterior == nil {
				th.posicoes[n] = atual.proximo
			} else {
				anterior.proximo = atual.proximo
			}
			return true
		}
		anterior = atual
		atual = atual.proximo
	}
	return false
}

var (
	leitor   *bufio.Scanner
	escritor *bufio.Writer

	hospitais []Hospital
	raizAvl   *noAvl
	tabela    tabelaHash  //tabela hash
	trecho    tabelaHashP // para achar proximidade, como um quarteirao
)

func lerCampos() []string {
	if !leitor.Scan() {
		return nil
	}
	return strings.Fields(leitor.Text())
}

func inteiro(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic("número inválido na entrada: " + s)
	}
	return v
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func distancia(x1, y1, x2, y2 int) int {
	return abs(x1-x2) + abs(y1-y2)
}

func direcao(x, y, alvoX, alvoY int) string {
	switch {
	case x < alvoX:
		return "L"
	case x > alvoX:
		return "O"
	case y < alvoY:
		return "S"
	case y > alvoY:
		return "N"
	}
	return "P"
}

func lerInicio() {
	lerCampos()
	h := inteiro(lerCampos()[1])
	for i := 0; i < h; i++ {
		c := lerCampos()
		hospitais = append(hospitais, Hospital{inteiro(c[0]), inteiro(c[1])})
	}
	k := inteiro(lerCampos()[1])
	for i := 0; i < k; i++ {
		lerCampos()
	}
	b := inteiro(lerCampos()[1])
	for i := 0; i < b; i++ {
		lerCampos()
	}
	lerCampos()
}

func removerPorID(id int) {
	if c, encontrado := tabela.busca(id); encontrado {
		c.Ativo = false
		raizAvl = Remove(raizAvl, c)
		tabela.removePorID(id)
	}
}

func removerExpirados(turno int) {
	for {
		menor := Minimo(raizAvl)
		if menor == nil {
			break
		}
		if menor.chamado.Prazo >= turno {
			break
		}
		idExpirado := menor.chamado.ID
		menor.chamado.Ativo = false
		raizAvl = Remove(raizAvl, menor.chamado)
		tabela.removePorID(idExpirado)
	}
}
func calcularPontos(ambulancia Ambulancia, chamado *Chamado, turno int) int {
	distanciaA := distancia(ambulancia.X, ambulancia.Y, chamado.X, chamado.Y)
	if turno+distanciaA > chamado.Prazo {
		return 0
	}
	distanciaA = distanciaA * 2

	//feito para evitar q as divisoes deem zero
	valor := chamado.Valor * 1000
	if chamado.Valor >= 60 {
		valor *= 2
	}
	// +1 adicionado paara evitar divisao por zero
	return valor / (distanciaA + chamado.DistH + 1)
}

// calculada uma única vez, quando o chamado chega
func distanciaHospital(x, y int) int {
	melhor := distancia(x, y, hospitais[0].X, hospitais[0].Y)
	for _, h := range hospitais[1:] {
		if d := distancia(x, y, h.X, h.Y); d < melhor {
			melhor = d
		}
	}
	return melhor
}

func jogarTurno(turno int, ambulancias []Ambulancia) {
	// evita 2 ambulancias no mesmo chamado: o escolhido recebe Reservado = turno
	for _, a := range ambulancias {
		mov := "P"
		if a.Livre {
			var melhor *Chamado
			melhorScore := 0

			colA := a.X / TAM_CELULA
			linA := a.Y / TAM_CELULA
			// primeiro ve os 3x3 em volta da ambulancia
			// se nao achar nenhum chamado, amplia para a visao externa para 5x5.
			for passe := 0; passe < 2 && melhor == nil; passe++ {
				for dx := -2; dx <= 2; dx++ {
					for dy := -2; dy <= 2; dy++ {
						interno := abs(dx) <= 1 && abs(dy) <= 1
						if interno != (passe == 0) {
							continue
						}
						colBusca := colA + dx
						linBusca := linA + dy
						// impede buscar em coordenadas negativas
						if colBusca < 0 || linBusca < 0 || colBusca >= 1000 || linBusca >= 1000 {
							continue
						}
						chave := (colBusca * 1000) + linBusca
						n := trecho.hashP(chave)

						var anterior *noP = nil
						atual := trecho.posicoes[n]
						for atual != nil {
							c := atual.chamado
							// Ativo false = recolhido ou expirado: apaga do trecho
							if c.Ativo {
								if c.Reservado != turno && c.X/TAM_CELULA == colBusca && c.Y/TAM_CELULA == linBusca {
									pontos := calcularPontos(a, c, turno)
									if pontos > melhorScore {
										melhorScore = pontos
										melhor = c
									}
								}
								anterior = atual
								atual = atual.proximo
							} else {
								if anterior == nil {
									trecho.posicoes[n] = atual.proximo
								} else {
									anterior.proximo = atual.proximo
								}
								atual = atual.proximo
							}
						}
					}
				}
			}

			if melhor != nil {
				melhor.Reservado = turno
				mov = direcao(a.X, a.Y, melhor.X, melhor.Y)
			}
		} else {
			melhor := 0
			for i, h := range hospitais {
				if distancia(a.X, a.Y, h.X, h.Y) < distancia(a.X, a.Y, hospitais[melhor].X, hospitais[melhor].Y) {
					melhor = i
				}
			}
			mov = direcao(a.X, a.Y, hospitais[melhor].X, hospitais[melhor].Y)
		}
		fmt.Fprintln(escritor, a.ID, mov)
	}
	fmt.Fprintln(escritor, "FIM")
	escritor.Flush()
}

func main() {
	leitor = bufio.NewScanner(os.Stdin)
	leitor.Buffer(make([]byte, 1<<16), 1<<20)
	escritor = bufio.NewWriter(os.Stdout)

	lerInicio()
	fmt.Fprintln(escritor, "PRONTO")
	escritor.Flush()

	for {
		c := lerCampos()
		if c == nil {
			return
		}
		turno := inteiro(c[1])

		// CHAMADOS n
		n := inteiro(lerCampos()[1])
		for i := 0; i < n; i++ {
			c := lerCampos()
			novo := &Chamado{
				ID:    inteiro(c[0]),
				X:     inteiro(c[1]),
				Y:     inteiro(c[2]),
				Valor: inteiro(c[3]),
				Prazo: inteiro(c[4]),
				Ativo: true,
			}
			novo.DistH = distanciaHospital(novo.X, novo.Y)
			tabela.adiciona(novo) // Adiciona na Hash
			trecho.adiciona(novo)
			raizAvl = insere(raizAvl, novo)
		}

		// RECOLHIDOS r
		r := inteiro(lerCampos()[1])
		for i := 0; i < r; i++ {
			removerPorID(inteiro(lerCampos()[0]))
		}
		removerExpirados(turno)

		// AMBULANCIAS k
		k := inteiro(lerCampos()[1])
		ambulancias := make([]Ambulancia, k)
		for i := 0; i < k; i++ {
			c := lerCampos()
			ambulancias[i] = Ambulancia{inteiro(c[0]), inteiro(c[1]), inteiro(c[2]), c[3] == "LIVRE"}
		}

		// PLACAR e
		e := inteiro(lerCampos()[1])
		for i := 0; i < e; i++ {
			lerCampos()
		}
		lerCampos() // FIM

		jogarTurno(turno, ambulancias)
	}
}
