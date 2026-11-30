# T2: versão paralela

Compilar e executar no cluster, com o ambiente configurado como na aula 19:

```bash
source ~/lad-go-mpi/setup.sh
go build -o paralelo .
mpirun -np 4 ./paralelo            # N = 5000
mpirun -np 4 ./paralelo -n 500     # matrizes menores, só para testes
```

O programa precisa de pelo menos dois processos MPI.

As medições do trabalho usam N = 5000 e são feitas por jobs batch. Os scripts estão no diretório `jobs` e executam 10 repetições de cada configuração:

```bash
sbatch jobs/paralelo-1x2.job
sbatch jobs/paralelo-1x4.job
sbatch jobs/paralelo-1x8.job
```

Os demais scripts seguem o mesmo padrão. Confira a fila com `squeue -u $USER`. Os arquivos de saída são criados no diretório de submissão com nomes como `paralelo-1x2.48462.out`.
