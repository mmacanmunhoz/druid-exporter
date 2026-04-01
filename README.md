# druid-metrics-probe

Probe **temporário** para incidente no Apache Druid: faz scrape periódico do `/metrics`, filtra linhas (ou inclui todas as amostras), faz **parse mínimo** Prometheus e envia **gauges** para a **New Relic Metric API**. Os logs no stdout servem para acompanhamento operacional.

Isto **não** substitui observabilidade de produção (Prometheus Operator, OpenTelemetry Collector com scrape maduro, pipelines oficiais New Relic, dashboards formais). Remova o Deployment após a investigação.

## Objetivo

- Confirmar saturação (fila, JVM, CPU, GC, métricas de query, etc.) durante erros como `503` ou overload.
- Enviar um snapshot parseável para a NR a cada intervalo, para NRQL e exploração na UI.

## Variáveis de ambiente

| Variável | Obrigatória | Default | Descrição |
|----------|-------------|---------|-----------|
| `DRUID_METRICS_URL` | Sim | — | URL do `/metrics` (ex.: broker `http://druid-broker:8082/metrics`). |
| `NEW_RELIC_LICENSE_KEY` | Sim | — | **Ingest / License key** com permissão de métricas. Use Secret no Kubernetes. |
| `SCRAPE_INTERVAL_SECONDS` | Não | `30` | Intervalo entre ciclos (espera → scrape → parse → POST). |
| `HTTP_TIMEOUT_SECONDS` | Não | `5` | Timeout do GET ao Druid. |
| `METRIC_PATTERNS` | Não | ver abaixo | **Regexp** Go aplicada a cada linha de amostra (ignorada se `DRUID_METRICS_INCLUDE_ALL=true`). |
| `DRUID_METRICS_INCLUDE_ALL` | Não | `false` | Se `true`, envia **todas** as linhas de amostra (não comentários); ignora `METRIC_PATTERNS`. |
| `LOG_RAW_METRICS` | Não | `false` | Se `true`, imprime no stdout todas as linhas selecionadas (volume alto). |
| `NEW_RELIC_REGION` | Não | `us` | `us` ou `eu` (host da Metric API). |
| `NEW_RELIC_METRIC_API_URL` | Não | — | Se definida, **substitui** o URL da Metric API (proxy/testes). |
| `NEW_RELIC_HTTP_TIMEOUT_SECONDS` | Não | `10` | Timeout por pedido HTTP à New Relic. |
| `NEW_RELIC_CHUNK_SIZE` | Não | `800` | Máximo de pontos por pedido JSON (chunking). |
| `PROBE_COMPONENT` | Não | — | Atributo opcional `probe.component` em todas as métricas. |

Default de `METRIC_PATTERNS`:

`query|failed|running|pending|interrupted|jvm|cpu|gc`

Falhas temporárias no scrape ou na New Relic são **logadas**; o processo **continua**. Erros de configuração na subida terminam com código 1.

## New Relic

- Métricas aparecem com prefixo `druid.probe.` + nome Prometheus sanitizado.
- Labels Prometheus viram atributos com prefixo `prometheus.<label>`.
- Há sempre `scrape.url` (e opcionalmente `probe.component`).
- Valide na UI ou com NRQL (pode haver atraso de alguns minutos).
- Use uma chave de ingestão adequada; **não** commite chaves no repositório.

## Build da imagem

```bash
docker build -t YOUR_REGISTRY/druid-metrics-probe:latest .
docker push YOUR_REGISTRY/druid-metrics-probe:latest
```

Substitua a imagem em [`k8s/druid-metrics-probe.yaml`](k8s/druid-metrics-probe.yaml).

## Build local

```bash
export NEW_RELIC_LICENSE_KEY=...
export DRUID_METRICS_URL=http://localhost:8082/metrics
go run ./cmd/druid-metrics-probe
```

## Kubernetes

1. Criar o Secret (exemplo em [`k8s/newrelic-license-secret.example.yaml`](k8s/newrelic-license-secret.example.yaml)):

   ```bash
   kubectl create secret generic new-relic-probe-credentials \
     --from-literal=NEW_RELIC_LICENSE_KEY='YOUR_KEY' -n default
   ```

2. Ajustar `DRUID_METRICS_URL`, região, `DRUID_METRICS_INCLUDE_ALL`, namespace e imagem.

3. Aplicar:

   ```bash
   kubectl apply -f k8s/druid-metrics-probe.yaml
   ```

## Logs

```bash
kubectl logs -f deployment/druid-metrics-probe -n default
```

Exemplo de resumo:

```text
[2026-04-01T14:10:00Z] scrape summary url=http://druid-broker:8082/metrics selected_lines=120 parsed=118 parse_skipped=2 include_all=false
[2026-04-01T14:10:01Z] New Relic ingest ok http_requests=1 metrics=118 chunk_size=800
```

## Remover

```bash
kubectl delete -f k8s/druid-metrics-probe.yaml
kubectl delete secret new-relic-probe-credentials -n default
```

## Limitações

- **Parser parcial:** só linhas `nome{labels} valor` / `nome valor`; `NaN`/`Inf` e formatos exóticos são ignorados; `}` dentro de labels citados pode quebrar o parse.
- **`DRUID_METRICS_INCLUDE_ALL`:** aumenta cardinalidade, tamanho de payload e uso de memória; respeite limites da conta New Relic e da Metric API (chunking ajuda, mas não elimina o risco).
- **`LOG_RAW_METRICS`:** pode inundar o agregador de logs.
- Um URL por Deployment; body completo em memória a cada ciclo.
- **Não** substitui scrape via OpenTelemetry ou integrações completas New Relic para infraestrutura.
