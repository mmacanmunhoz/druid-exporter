# Multi-stage build for temporary Druid /metrics incident probe (small static binary).
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /probe ./cmd/druid-metrics-probe

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /probe /probe
USER nonroot:nonroot
ENTRYPOINT ["/probe"]
