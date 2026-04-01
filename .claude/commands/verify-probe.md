---
description: Verificar probe — go vet, go build e lembrete Docker
---

# Verificar druid-metrics-probe

Executa verificação mínima na **raiz do repositório**:

1. `go vet ./...`
2. `go build -o druid-metrics-probe ./cmd/druid-metrics-probe`

Se alteraste `Dockerfile`, `go.mod` ou imports que afetem a imagem, corre também:

```bash
docker build -t druid-metrics-probe:local .
```

Reporta o output destes comandos e corrige erros antes de concluir a tarefa.
