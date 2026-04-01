// Command druid-metrics-probe is a temporary incident helper: scrape Druid /metrics, optional filter, send to New Relic.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"druid-exporter/internal/config"
	"druid-exporter/internal/nr"
	"druid-exporter/internal/probe"
)

func main() {
	log.SetOutput(os.Stdout)
	log.SetFlags(0)

	cfg, err := config.Load()
	if err != nil {
		log.Printf("[%s] FATAL config: %v", ts(), err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	scrapeTimeout := time.Duration(cfg.HTTPTimeoutSec) * time.Second
	interval := time.Duration(cfg.ScrapeIntervalSec) * time.Second
	nrHTTP := nr.Client(cfg.NewRelicHTTPTimeoutSec)
	apiURL := cfg.MetricAPIEndpoint()

	for {
		if err := sleepCtx(ctx, interval); err != nil {
			return
		}
		runOnce(ctx, cfg, scrapeTimeout, nrHTTP, apiURL)
		if ctx.Err() != nil {
			return
		}
	}
}

func runOnce(ctx context.Context, cfg config.Config, scrapeTimeout time.Duration, nrClient *http.Client, apiURL string) {
	url := cfg.MetricsURL
	log.Printf("[%s] Starting scrape from %s", ts(), url)

	raw, err := probe.Fetch(ctx, url, scrapeTimeout)
	if err != nil {
		log.Printf("[%s] ERROR scraping %s: %v", ts(), url, err)
		return
	}

	lines := probe.SelectSampleLines(raw, cfg.IncludeAllSamples, cfg.MetricLineFilter)
	tsMs := time.Now().UnixMilli()

	var metrics []nr.Metric
	parseSkipped := 0
	for _, line := range lines {
		m, ok := nr.ParseSampleLine(line, url, cfg.ProbeComponent, tsMs)
		if !ok {
			parseSkipped++
			continue
		}
		metrics = append(metrics, m)
	}

	if cfg.LogRawMetrics && len(lines) > 0 {
		log.Printf("[%s] Raw metric lines (%d)", ts(), len(lines))
		for _, line := range lines {
			log.Println(line)
		}
	}

	log.Printf("[%s] scrape summary url=%s selected_lines=%d parsed=%d parse_skipped=%d include_all=%t",
		ts(), url, len(lines), len(metrics), parseSkipped, cfg.IncludeAllSamples)

	if len(metrics) == 0 {
		log.Printf("[%s] No parseable metrics to send to New Relic", ts())
		log.Println("--------------------------------------------------")
		return
	}

	reqs, nerr := nr.SendMetrics(ctx, nrClient, apiURL, cfg.NewRelicLicenseKey, metrics, cfg.NRChunkSize)
	if nerr != nil {
		log.Printf("[%s] ERROR sending to New Relic (after %d successful request(s)): %v", ts(), reqs, nerr)
	} else {
		log.Printf("[%s] New Relic ingest ok http_requests=%d metrics=%d chunk_size=%d", ts(), reqs, len(metrics), cfg.NRChunkSize)
	}
	log.Println("--------------------------------------------------")
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func ts() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}
