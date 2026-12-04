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
	Ativo     bool  //para saber se recolhido ou expirado
	DistH     int   // distância ao hospital mais próximo
	Reservado int   // último turno em que alguma ambulância o escolheu
	prox      int32 // próximo chamado da mesma célula (índice no pool, -1 = fim)
	proxHash  int32 // próximo chamado do mesmo balde da hash por ID (índice no pool,
}

var pool = make([]Chamado, 0, 1<<21)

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
	posicoes [TAM_HASH]int32
}

// ----------------------------------------------
// Heap mínimo por prazo
// usado para descartar os chamados expirados
// o chamado de menor prazo fica sempre na posição 0
// -----------------------------------------------
type heapPrazoT struct {
	v []int32 // índices no pool
}

var heapPrazo = heapPrazoT{v: make([]int32, 0, 1<<20)}

func (h *heapPrazoT) insere(c int32) {
	h.v = append(h.v, c)
	i := len(h.v) - 1
	for i > 0 {
		pai := (i - 1) / 2
		if pool[h.v[pai]].Prazo <= pool[h.v[i]].Prazo {
			break
		}
		h.v[pai], h.v[i] = h.v[i], h.v[pai]
		i = pai
	}
}

func (h *heapPrazoT) retiraTopo() {
	ultimo := len(h.v) - 1
	h.v[0] = h.v[ultimo]
	h.v = h.v[:ultimo]
	i := 0
	for {
		esq, dir, menor := 2*i+1, 2*i+2, i
		if esq < ultimo && pool[h.v[esq]].Prazo < pool[h.v[menor]].Prazo {
			menor = esq
		}
		if dir < ultimo && pool[h.v[dir]].Prazo < pool[h.v[menor]].Prazo {
			menor = dir
		}
		if menor == i {
			break
		}
		h.v[i], h.v[menor] = h.v[menor], h.v[i]
		i = menor
	}
}

func (th *tabelaHash) hash(id int) int {
	a := id % TAM_HASH
	if a < 0 {
		a += TAM_HASH
	}
	return a
}
func (th *tabelaHash) busca(id int) (int32, bool) {
	for i := th.posicoes[th.hash(id)]; i != -1; i = pool[i].proxHash {
		if pool[i].ID == id {
			return i, true
		}
	}
	return -1, false
}
func (th *tabelaHash) adiciona(i int32) {
	n := th.hash(pool[i].ID)
	pool[i].proxHash = th.posicoes[n]
	th.posicoes[n] = i
}

// retorna true se removeu e falso caso nao encotrado
func (th *tabelaHash) removePorID(id int) bool {
	n := th.hash(id)
	var anterior int32 = -1
	for i := th.posicoes[n]; i != -1; i = pool[i].proxHash {
		if pool[i].ID == id {
			if anterior == -1 {
				th.posicoes[n] = pool[i].proxHash
			} else {
				pool[anterior].proxHash = pool[i].proxHash
			}
			return true
		}
		anterior = i
	}
	return false
}

var (
	leitor   *bufio.Scanner
	escritor *bufio.Writer

	hospitais []Hospital
	tabela    tabelaHash //tabela hash

	largura       int
	altura        int
	bloqueado     []bool  // true caso celula bloqueada
	distHospital  []int32 // menor distância real (em turnos) até algum hospital
	dirHospital   []byte  // direção ('N', 'S', 'L', 'O', 'P') para ir ao hospital mais próximo
	filaBFS       []int32 // fila circular reutilizável para as buscas em largura
	gradeChamados []int32 // cabeça da lista de chamados por célula (y*largura + x)
	visitado      []int32 // controle de visitados por geração (reseta em O(1))
	distLocal     []int32 // distância real da ambulância atual até cada célula
	primDir       []byte  // primeiro passo ('N', 'S', 'L', 'O') para alcançar cada célula
	genAtual      int32   // contador incremental de buscas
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
	inicio := lerCampos()
	largura = inteiro(inicio[1])
	altura = inteiro(inicio[2])
	total := largura * altura
	bloqueado = make([]bool, total)
	distHospital = make([]int32, total)
	dirHospital = make([]byte, total)
	filaBFS = make([]int32, total)
	gradeChamados = make([]int32, total)
	for i := range gradeChamados {
		gradeChamados[i] = -1
	}
	for i := range tabela.posicoes {
		tabela.posicoes[i] = -1
	}
	visitado = make([]int32, total)
	distLocal = make([]int32, total)
	primDir = make([]byte, total)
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
		c := lerCampos()
		x1, y1 := inteiro(c[0]), inteiro(c[1])
		x2, y2 := inteiro(c[2]), inteiro(c[3])
		if x1 > x2 {
			x1, x2 = x2, x1
		}
		if y1 > y2 {
			y1, y2 = y2, y1
		}
		for y := y1; y <= y2; y++ {
			linhaOffset := y * largura
			for x := x1; x <= x2; x++ {
				bloqueado[linhaOffset+x] = true
			}
		}
	}
	lerCampos()
}
func preparaGrafo() {
	total := largura * altura
	for i := 0; i < total; i++ {
		distHospital[i] = -1
		dirHospital[i] = 'P'
	}

	ini, fim := 0, 0

	//Insere Tods os hospitais na fila simultaneamente com distancia 0
	for _, h := range hospitais {
		idx := h.Y*largura + h.X
		if distHospital[idx] == -1 {
			distHospital[idx] = 0
			dirHospital[idx] = 'P'
			filaBFS[fim] = int32(idx)
			fim++
		}
	}
	//Expande o percurso em largura por todo o grafo
	for ini < fim {
		u := int(filaBFS[ini])
		ini++

		ux := u % largura
		uy := u / largura
		novaDist := distHospital[u] + 1

		if uy > 0 {
			v := u - largura
			if !bloqueado[v] && distHospital[v] == -1 {
				distHospital[v] = novaDist
				dirHospital[v] = 'S'
				filaBFS[fim] = int32(v)
				fim++
			}
		}

		if uy+1 < altura {
			v := u + largura
			if !bloqueado[v] && distHospital[v] == -1 {
				distHospital[v] = novaDist
				dirHospital[v] = 'N'
				filaBFS[fim] = int32(v)
				fim++
			}
		}

		if ux > 0 {
			v := u - 1
			if !bloqueado[v] && distHospital[v] == -1 {
				distHospital[v] = novaDist
				dirHospital[v] = 'L'
				filaBFS[fim] = int32(v)
				fim++
			}
		}
		if ux+1 < largura {
			v := u + 1
			if !bloqueado[v] && distHospital[v] == -1 {
				distHospital[v] = novaDist
				dirHospital[v] = 'O'
				filaBFS[fim] = int32(v)
				fim++
			}
		}
	}
}

func removerPorID(id int) {
	if i, encontrado := tabela.busca(id); encontrado {
		pool[i].Ativo = false
		tabela.removePorID(id)
	}
}

func removerExpirados(turno int) {
	for len(heapPrazo.v) > 0 {
		topo := &pool[heapPrazo.v[0]]
		if topo.Prazo >= turno {
			break // o menor prazo ainda vale: os outros também
		}
		topo.Ativo = false
		id := topo.ID
		heapPrazo.retiraTopo()
		tabela.removePorID(id) // false se já tinha sido recolhido: sem problema
	}
}
func pesoValor(valor int) int {
	v := valor * 1000
	if valor >= 60 {
		v *= 2
	}
	return v
}
func calcularPontosDist(distA int, chamado *Chamado, turno int) int {
	if turno+distA > chamado.Prazo {
		return 0
	}
	valor := chamado.Valor * 1000
	if chamado.Valor >= 60 {
		valor *= 2
	}
	return valor / (distA*2 + chamado.DistH + 1)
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

func buscarMelhorChamadoBFS(a Ambulancia, turno int) (int32, byte) {
	genAtual++
	origem := a.Y*largura + a.X

	visitado[origem] = genAtual
	distLocal[origem] = 0
	primDir[origem] = 'P'

	var melhor int32 = -1
	melhorScore := 0
	var melhorDir byte = 'P'
	distPrimeiro := -1

	var ant int32 = -1
	c := gradeChamados[origem]
	for c != -1 {
		ch := &pool[c]
		if !ch.Ativo || ch.Prazo < turno {
			ch.Ativo = false
			if ant == -1 {
				gradeChamados[origem] = ch.prox
			} else {
				pool[ant].prox = ch.prox
			}
			c = ch.prox
			continue
		}
		if ch.Reservado != turno {
			pontos := calcularPontosDist(0, ch, turno)
			if pontos > melhorScore {
				melhorScore = pontos
				melhor = c
				melhorDir = 'P'
				if distPrimeiro == -1 {
					distPrimeiro = 0
				}
			}
		}
		ant = c
		c = ch.prox
	}

	ini, fim := 0, 0

	if a.Y > 0 {
		v := origem - largura
		if !bloqueado[v] {
			visitado[v] = genAtual
			distLocal[v] = 1
			primDir[v] = 'N'
			filaBFS[fim] = int32(v)
			fim++
		}
	}
	if a.Y+1 < altura {
		v := origem + largura
		if !bloqueado[v] {
			visitado[v] = genAtual
			distLocal[v] = 1
			primDir[v] = 'S'
			filaBFS[fim] = int32(v)
			fim++
		}
	}
	if a.X > 0 {
		v := origem - 1
		if !bloqueado[v] {
			visitado[v] = genAtual
			distLocal[v] = 1
			primDir[v] = 'O'
			filaBFS[fim] = int32(v)
			fim++
		}
	}
	if a.X+1 < largura {
		v := origem + 1
		if !bloqueado[v] {
			visitado[v] = genAtual
			distLocal[v] = 1
			primDir[v] = 'L'
			filaBFS[fim] = int32(v)
			fim++
		}
	}

	for ini < fim {
		u := int(filaBFS[ini])
		ini++
		d := int(distLocal[u])

		if melhor != -1 {
			if d > distPrimeiro+50 {
				break
			}
			if 100000/(d+1) <= melhorScore {
				break
			}
		} else if d >= 450 {
			break
		}

		if gradeChamados[u] != -1 {
			var ant int32 = -1
			c := gradeChamados[u]
			for c != -1 {
				ch := &pool[c]
				if !ch.Ativo || ch.Prazo < turno {
					ch.Ativo = false
					if ant == -1 {
						gradeChamados[u] = ch.prox
					} else {
						pool[ant].prox = ch.prox
					}
					c = ch.prox
					continue
				}
				if ch.Reservado != turno {
					pontos := calcularPontosDist(d, ch, turno)
					if pontos > melhorScore {
						melhorScore = pontos
						melhor = c
						melhorDir = primDir[u]
						if distPrimeiro == -1 {
							distPrimeiro = d
						}
					}
				}
				ant = c
				c = ch.prox
			}
		}

		ux := u % largura
		uy := u / largura
		dirAtual := primDir[u]
		novaDist := int32(d + 1)

		if uy > 0 {
			v := u - largura
			if !bloqueado[v] && visitado[v] != genAtual {
				visitado[v] = genAtual
				distLocal[v] = novaDist
				primDir[v] = dirAtual
				filaBFS[fim] = int32(v)
				fim++
			}
		}
		if uy+1 < altura {
			v := u + largura
			if !bloqueado[v] && visitado[v] != genAtual {
				visitado[v] = genAtual
				distLocal[v] = novaDist
				primDir[v] = dirAtual
				filaBFS[fim] = int32(v)
				fim++
			}
		}
		if ux > 0 {
			v := u - 1
			if !bloqueado[v] && visitado[v] != genAtual {
				visitado[v] = genAtual
				distLocal[v] = novaDist
				primDir[v] = dirAtual
				filaBFS[fim] = int32(v)
				fim++
			}
		}
		if ux+1 < largura {
			v := u + 1
			if !bloqueado[v] && visitado[v] != genAtual {
				visitado[v] = genAtual
				distLocal[v] = novaDist
				primDir[v] = dirAtual
				filaBFS[fim] = int32(v)
				fim++
			}
		}
	}

	return melhor, melhorDir
}
func jogarTurno(turno int, ambulancias []Ambulancia) {
	for _, a := range ambulancias {
		mov := "P"
		if a.Livre {
			melhor, dir := buscarMelhorChamadoBFS(a, turno)
			if melhor != -1 {
				pool[melhor].Reservado = turno
				mov = direcaoTexto(dir)
			}
		} else {
			mov = direcaoTexto(dirHospital[a.Y*largura+a.X])
		}
		fmt.Fprintln(escritor, a.ID, mov)
	}
	fmt.Fprintln(escritor, "FIM")
	escritor.Flush()
}
func direcaoTexto(d byte) string {
	switch d {
	case 'N':
		return "N"
	case 'S':
		return "S"
	case 'L':
		return "L"
	case 'O':
		return "O"
	default:
		return "P"
	}
}
func main() {
	leitor = bufio.NewScanner(os.Stdin)
	leitor.Buffer(make([]byte, 1<<16), 1<<20)
	escritor = bufio.NewWriter(os.Stdout)

	lerInicio()
	preparaGrafo()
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
			pool = append(pool, Chamado{
				ID:       inteiro(c[0]),
				X:        inteiro(c[1]),
				Y:        inteiro(c[2]),
				Valor:    inteiro(c[3]),
				Prazo:    inteiro(c[4]),
				Ativo:    true,
				prox:     -1,
				proxHash: -1,
			})
			i := int32(len(pool) - 1)
			novo := &pool[i]
			idx := novo.Y*largura + novo.X
			novo.DistH = int(distHospital[idx])
			novo.prox = gradeChamados[idx]
			gradeChamados[idx] = i

			tabela.adiciona(i)
			heapPrazo.insere(i)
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
		lerCampos()

		jogarTurno(turno, ambulancias)
	}
}
