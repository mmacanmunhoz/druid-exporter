// Package config reads probe settings from environment variables (temporary incident tooling).
package config

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	defaultScrapeIntervalSec     = 30
	defaultHTTPTimeoutSec        = 5
	defaultMetricPatterns        = `query|failed|running|pending|interrupted|jvm|cpu|gc`
	defaultNewRelicHTTPTimeoutSec = 10
	defaultNRChunkSize           = 800
)

// Config holds runtime parameters for the metrics probe.
type Config struct {
	MetricsURL            string
	ScrapeIntervalSec     int
	HTTPTimeoutSec        int
	IncludeAllSamples     bool
	LogRawMetrics         bool
	MetricLineFilter      *regexp.Regexp // nil when IncludeAllSamples
	NewRelicLicenseKey    string
	NewRelicRegion        string
	NewRelicMetricAPIURL  string // optional full override
	NewRelicHTTPTimeoutSec int
	NRChunkSize           int
	ProbeComponent        string // optional attribute probe.component
}

// MetricAPIEndpoint returns the POST URL for the Metric API.
func (c *Config) MetricAPIEndpoint() string {
	if strings.TrimSpace(c.NewRelicMetricAPIURL) != "" {
		return strings.TrimSpace(c.NewRelicMetricAPIURL)
	}
	switch strings.ToLower(strings.TrimSpace(c.NewRelicRegion)) {
	case "eu":
		return "https://metric-api.eu.newrelic.com/metric/v1"
	default:
		return "https://metric-api.newrelic.com/metric/v1"
	}
}

// Load reads configuration from the environment and validates required fields.
func Load() (Config, error) {
	url := strings.TrimSpace(os.Getenv("DRUID_METRICS_URL"))
	if url == "" {
		return Config{}, fmt.Errorf("DRUID_METRICS_URL is required")
	}

	key := strings.TrimSpace(os.Getenv("NEW_RELIC_LICENSE_KEY"))
	if key == "" {
		return Config{}, fmt.Errorf("NEW_RELIC_LICENSE_KEY is required")
	}

	interval, err := intFromEnv("SCRAPE_INTERVAL_SECONDS", defaultScrapeIntervalSec)
	if err != nil {
		return Config{}, fmt.Errorf("SCRAPE_INTERVAL_SECONDS: %w", err)
	}
	if interval < 1 {
		return Config{}, fmt.Errorf("SCRAPE_INTERVAL_SECONDS must be >= 1, got %d", interval)
	}

	timeout, err := intFromEnv("HTTP_TIMEOUT_SECONDS", defaultHTTPTimeoutSec)
	if err != nil {
		return Config{}, fmt.Errorf("HTTP_TIMEOUT_SECONDS: %w", err)
	}
	if timeout < 1 {
		return Config{}, fmt.Errorf("HTTP_TIMEOUT_SECONDS must be >= 1, got %d", timeout)
	}

	nrTimeout, err := intFromEnv("NEW_RELIC_HTTP_TIMEOUT_SECONDS", defaultNewRelicHTTPTimeoutSec)
	if err != nil {
		return Config{}, fmt.Errorf("NEW_RELIC_HTTP_TIMEOUT_SECONDS: %w", err)
	}
	if nrTimeout < 1 {
		return Config{}, fmt.Errorf("NEW_RELIC_HTTP_TIMEOUT_SECONDS must be >= 1, got %d", nrTimeout)
	}

	chunkSize, err := intFromEnv("NEW_RELIC_CHUNK_SIZE", defaultNRChunkSize)
	if err != nil {
		return Config{}, fmt.Errorf("NEW_RELIC_CHUNK_SIZE: %w", err)
	}
	if chunkSize < 1 {
		return Config{}, fmt.Errorf("NEW_RELIC_CHUNK_SIZE must be >= 1, got %d", chunkSize)
	}

	includeAll := boolFromEnv("DRUID_METRICS_INCLUDE_ALL", false)
	logRaw := boolFromEnv("LOG_RAW_METRICS", false)

	var lineRe *regexp.Regexp
	if !includeAll {
		pat := strings.TrimSpace(os.Getenv("METRIC_PATTERNS"))
		if pat == "" {
			pat = defaultMetricPatterns
		}
		lineRe, err = regexp.Compile(pat)
		if err != nil {
			return Config{}, fmt.Errorf("METRIC_PATTERNS: invalid regexp: %w", err)
		}
	}

	region := strings.TrimSpace(os.Getenv("NEW_RELIC_REGION"))
	if region == "" {
		region = "us"
	}
	region = strings.ToLower(region)
	if region != "us" && region != "eu" {
		return Config{}, fmt.Errorf("NEW_RELIC_REGION must be us or eu, got %q", region)
	}

	cfg := Config{
		MetricsURL:             url,
		ScrapeIntervalSec:      interval,
		HTTPTimeoutSec:         timeout,
		IncludeAllSamples:      includeAll,
		LogRawMetrics:          logRaw,
		MetricLineFilter:       lineRe,
		NewRelicLicenseKey:     key,
		NewRelicRegion:         region,
		NewRelicMetricAPIURL:   strings.TrimSpace(os.Getenv("NEW_RELIC_METRIC_API_URL")),
		NewRelicHTTPTimeoutSec: nrTimeout,
		NRChunkSize:            chunkSize,
		ProbeComponent:         strings.TrimSpace(os.Getenv("PROBE_COMPONENT")),
	}
	return cfg, nil
}

func intFromEnv(key string, defaultVal int) (int, error) {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return defaultVal, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q: %w", s, err)
	}
	return v, nil
}

func boolFromEnv(key string, defaultVal bool) bool {
	s := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if s == "" {
		return defaultVal
	}
	switch s {
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return defaultVal
	}
}
