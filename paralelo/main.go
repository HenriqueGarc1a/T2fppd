package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	mpi "github.com/mvneves/gompi"
)

// Semente fixa: as duas versões geram as mesmas matrizes.
const semente = 42

const (
	tagB            = 0
	tagBlocoA       = 1
	tagBlocoC       = 2
	tagTempoCalculo = 3
)

func main() {
	n := flag.Int("n", 5000, "dimensão das matrizes")
	flag.Parse()

	mpi.Init()
	defer mpi.Finalize()

	comm := mpi.NewComm(false)
	rank := comm.GetRank()
	size := comm.GetSize()
	if size < 2 {
		if rank == 0 {
			fmt.Println("São necessários pelo menos 2 processos")
		}
		return
	}

	host, _ := os.Hostname()
	fmt.Printf("Paralela: N=%d, host=%s, rank=%d\n", *n, host, rank)

	var A, B, C, blocoA []float64

	if rank == 0 {
		inicioTotal := time.Now()
		A, B = geraMatrizes(*n)
		tempoGeracao := time.Since(inicioTotal)

		quantidadeWorkers := size - 1
		linhasPorWorker := *n / quantidadeWorkers

		inicioDistribuicao := time.Now()

		for destino := 1; destino < size; destino++ {
			worker := destino - 1
			inicioLinha := worker * linhasPorWorker
			fimLinha := inicioLinha + linhasPorWorker
			if destino == size-1 {
				fimLinha = *n
			}

			comm.Send(B, destino, tagB)
			comm.Send(A[inicioLinha*(*n):fimLinha*(*n)], destino, tagBlocoA)
		}
		comm.Barrier()
		tempoDistribuicao := time.Since(inicioDistribuicao)

		inicioCalculo := time.Now()
		comm.Barrier()
		tempoCalculo := time.Since(inicioCalculo)

		inicioColeta := time.Now()
		C = make([]float64, (*n)*(*n))
		temposCalculo := make([]float64, size)

		for origem := 1; origem < size; origem++ {
			worker := origem - 1
			inicioLinha := worker * linhasPorWorker
			fimLinha := inicioLinha + linhasPorWorker
			if origem == size-1 {
				fimLinha = *n
			}

			tempoRecebido := make([]float64, 1)
			comm.Recv(tempoRecebido, origem, tagTempoCalculo)
			temposCalculo[origem] = tempoRecebido[0]

			comm.Recv(C[inicioLinha*(*n):fimLinha*(*n)], origem, tagBlocoC)
		}

		tempoColeta := time.Since(inicioColeta)
		tempoTotal := time.Since(inicioTotal)

		fmt.Printf("Tempo de geração:      %.3f s\n", tempoGeracao.Seconds())
		fmt.Printf("Tempo de distribuição:  %.3f s\n", tempoDistribuicao.Seconds())
		fmt.Printf("Tempo de cálculo:       %.3f s\n", tempoCalculo.Seconds())
		fmt.Printf("Tempo de coleta:        %.3f s\n", tempoColeta.Seconds())
		fmt.Printf("Tempo total:            %.3f s\n", tempoTotal.Seconds())
		fmt.Println("Tempos de cálculo por processo:")
		fmt.Println("  Rank 0: 0.000 s (coordenador)")
		for processo := 1; processo < size; processo++ {
			fmt.Printf("  Rank %d: %.3f s\n", processo, temposCalculo[processo])
		}
		verifica(C, *n)

	} else {
		comm.Recv(&B, 0, tagB)
		comm.Recv(&blocoA, 0, tagBlocoA)
		comm.Barrier()

		inicioCalculo := time.Now()
		blocoC := make([]float64, len(blocoA))
		multiplica(blocoA, B, blocoC, *n)
		tempoCalculo := time.Since(inicioCalculo)
		comm.Barrier()

		comm.Send([]float64{tempoCalculo.Seconds()}, 0, tagTempoCalculo)
		comm.Send(blocoC, 0, tagBlocoC)
	}
}

// geraMatrizes devolve as matrizes A e B, de dimensão n×n, guardadas em
// slices unidimensionais linha a linha: o elemento [i][j] fica na posição i*n + j.
func geraMatrizes(n int) (A, B []float64) {
	rng := rand.New(rand.NewSource(semente))
	A = make([]float64, n*n)
	B = make([]float64, n*n)
	for i := range A {
		A[i] = rng.Float64()
	}
	for i := range B {
		B[i] = rng.Float64()
	}
	return A, B
}

// multiplica calcula C = A × B para um bloco de linhas de A.
// A e C têm o mesmo número de linhas (len(A)/n); B é a matriz n×n inteira.
//
// Os laços estão na ordem i-k-j: o laço interno percorre uma linha de B e
// uma linha de C, posições contíguas na memória, o que aproveita a cache.
func multiplica(A, B, C []float64, n int) {
	linhas := len(A) / n
	for i := 0; i < linhas; i++ {
		ci := C[i*n : (i+1)*n]
		for j := range ci {
			ci[j] = 0
		}
		for k := 0; k < n; k++ {
			a := A[i*n+k]
			bk := B[k*n : (k+1)*n]
			for j := range ci {
				ci[j] += a * bk[j]
			}
		}
	}
}

// verifica imprime os quatro cantos de C e a soma de todos os elementos.
// A saída deve ser idêntica nas versões sequencial e paralela.
func verifica(C []float64, n int) {
	fmt.Println("Verificação:")
	fmt.Printf("  C[0][0]     = %.15f\n", C[0])
	fmt.Printf("  C[0][N-1]   = %.15f\n", C[n-1])
	fmt.Printf("  C[N-1][0]   = %.15f\n", C[(n-1)*n])
	fmt.Printf("  C[N-1][N-1] = %.15f\n", C[(n-1)*n+n-1])
	soma := 0.0
	for _, v := range C {
		soma += v
	}
	fmt.Printf("  Checksum    = %.15f\n", soma)
}
