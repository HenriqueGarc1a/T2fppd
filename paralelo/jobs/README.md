# Jobs da versão paralela

Os scripts cobrem as dez configurações únicas exigidas pelo trabalho. A configuração `1 x 8`, compartilhada pelas três séries, é executada apenas uma vez.

| Série | Scripts |
|---|---|
| Escalabilidade | `paralelo-1x2.job`, `paralelo-1x4.job`, `paralelo-1x6.job`, `paralelo-1x8.job`, `paralelo-2x8.job`, `paralelo-4x8.job` |
| Rede | `paralelo-1x8.job`, `paralelo-2x4.job`, `paralelo-4x2.job` |
| Processos por núcleo | `paralelo-1x8.job`, `paralelo-1x16.job`, `paralelo-1x32.job` |

Compile e submeta a partir do diretório `paralelo`:

```bash
source ~/lad-go-mpi/setup.sh
go build -o paralelo .
sbatch jobs/paralelo-1x2.job
```

Confira a fila com `squeue -u $USER`. A conta aceita no máximo dois jobs submetidos ao mesmo tempo. Os arquivos de saída são criados no diretório de submissão com nomes como `paralelo-1x2.48430.out`.
