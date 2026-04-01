# Regras — druid-metrics-probe

## Âmbito do código

Alterações devem concentrar-se em:

- `cmd/druid-metrics-probe/`
- `internal/config/`, `internal/probe/`, `internal/nr/`
- `k8s/`, `Dockerfile`, `README.md`, `CLAUDE.md`

Evitar ficheiros mortos ou refactors amplos não pedidos.

## Comportamento a preservar

- **Loop:** falhas no scrape ao Druid ou no POST à New Relic devem ser **apenas logadas**; o processo não deve terminar por erros transitórios.
- **Config:** `NEW_RELIC_LICENSE_KEY` ausente na subida → exit 1 com mensagem clara.
- **New Relic:** manter **chunking** (`NEW_RELIC_CHUNK_SIZE`) para cargas grandes; não enviar um único POST gigante sem chunking.

## Parser Prometheus

Manter o parser **intencionalmente limitado** (linhas `metric{labels} value` / `metric value`). Não expandir para histogramas/summaries ou casos raros **sem pedido explícito**. Novas limitações: documentar em `README.md`, não só em comentários dispersos.

## Segredos

Nunca commitar `NEW_RELIC_LICENSE_KEY` ou valores reais de Secret. Usar `envFrom` + Secret no YAML; exemplos só com placeholders.

## Dependências

Biblioteca padrão Go apenas, salvo instrução contrária do utilizador.
