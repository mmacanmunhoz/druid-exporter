# druid-exporter — contexto para agentes

Probe **temporário** em Go para incidentes no Apache Druid: polling do endpoint `/metrics`, filtro opcional por regex (`METRIC_PATTERNS`), modo `DRUID_METRICS_INCLUDE_ALL` para todas as amostras, envio à **New Relic Metric API** (HTTP + JSON, stdlib apenas). Manifesto Kubernetes em `k8s/`.

**Não** é observabilidade de produção. Ver limitações em [README.md](README.md).

## Stack

- Go 1.22+ (`go.mod` na raiz), módulo `druid-exporter`
- `cmd/druid-metrics-probe` — binário
- `internal/config`, `internal/probe`, `internal/nr` — sem dependências externas

## Comandos (validar alterações)

Na raiz do repositório:

```bash
go vet ./...
go build -o druid-metrics-probe ./cmd/druid-metrics-probe
docker build -t druid-metrics-probe:local .
```

## Variáveis de ambiente críticas

| Variável | Nota |
|----------|------|
| `DRUID_METRICS_URL` | Obrigatória — URL do `/metrics` |
| `NEW_RELIC_LICENSE_KEY` | Obrigatória — **nunca** em git; usar Secret no K8s |
| `DRUID_METRICS_INCLUDE_ALL` | `true` = todas as linhas de amostra (ignora filtro regex) |
| `LOG_RAW_METRICS` | `true` = volume alto de stdout |

Tabela completa e exemplos: [README.md](README.md).

## Kubernetes

- Deployment: [k8s/druid-metrics-probe.yaml](k8s/druid-metrics-probe.yaml)
- Secret de exemplo: [k8s/newrelic-license-secret.example.yaml](k8s/newrelic-license-secret.example.yaml)
- Nome esperado do Secret referenciado no Deployment: `new-relic-probe-credentials`

## Instruções para o agente

- Não adicionar bibliotecas externas sem pedido explícito do utilizador.
- Manter o probe enxuto; não evoluir para “produto interno” sem requisito claro.
- Preservar comentários/manifestos que indiquem artefato **temporário** de incidente.
- Regras adicionais: [.claude/rules/druid-probe.md](.claude/rules/druid-probe.md)

## Referência de boas práticas

Estrutura inspirada em [claude-code-best-practice](https://github.com/shanraisshan/claude-code-best-practice) (memória curta, rules por domínio, comandos para workflows repetidos).
