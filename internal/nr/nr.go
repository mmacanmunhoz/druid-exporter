// Package nr sends parsed metrics to New Relic Metric API (stdlib only, temporary probe).
package nr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const metricNamePrefix = "druid.probe."

var (
	sampleLineRe = regexp.MustCompile(`^([a-zA-Z_:][a-zA-Z0-9_:]*)(\{[^}]*\})?\s+(\S+)\s*$`)
	labelPairRe  = regexp.MustCompile(`([a-zA-Z_][a-zA-Z0-9_]*)\s*=\s*"((?:[^"\\]|\\.)*)"`)
)

// Metric is one gauge point for the Metric API.
type Metric struct {
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Value      float64           `json:"value"`
	Timestamp  int64             `json:"timestamp"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

type metricPayload struct {
	Metrics []Metric `json:"metrics"`
}

// ParseSampleLine converts one Prometheus exposition line to a NR metric, if parseable.
func ParseSampleLine(line, scrapeURL, component string, tsMs int64) (Metric, bool) {
	m := sampleLineRe.FindStringSubmatch(line)
	if m == nil {
		return Metric{}, false
	}
	rawName := m[1]
	labelBlob := m[2]
	valStr := strings.ToLower(strings.TrimSpace(m[3]))
	switch valStr {
	case "nan", "+nan", "-nan":
		return Metric{}, false
	case "+inf", "inf", "-inf":
		return Metric{}, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(m[3]), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return Metric{}, false
	}
	attrs := map[string]string{"scrape.url": scrapeURL}
	if component != "" {
		attrs["probe.component"] = component
	}
	if labelBlob != "" && len(labelBlob) > 2 {
		inner := labelBlob[1 : len(labelBlob)-1]
		for _, sm := range labelPairRe.FindAllStringSubmatch(inner, -1) {
			k := sm[1]
			attrs["prometheus."+k] = unescapeLabelValue(sm[2])
		}
	}
	return Metric{
		Name:       metricNamePrefix + sanitizeMetricName(rawName),
		Type:       "gauge",
		Value:      v,
		Timestamp:  tsMs,
		Attributes: attrs,
	}, true
}

func unescapeLabelValue(s string) string {
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
}

func sanitizeMetricName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

// SendMetrics POSTs metrics in chunks; returns number of HTTP requests made and first error (continues on per-chunk failure — caller may choose to stop).
func SendMetrics(ctx context.Context, client *http.Client, apiURL, licenseKey string, metrics []Metric, chunkSize int) (requests int, err error) {
	if len(metrics) == 0 {
		return 0, nil
	}
	if chunkSize < 1 {
		chunkSize = 800
	}
	for i := 0; i < len(metrics); i += chunkSize {
		end := i + chunkSize
		if end > len(metrics) {
			end = len(metrics)
		}
		chunk := metrics[i:end]
		body, jerr := json.Marshal([]metricPayload{{Metrics: chunk}})
		if jerr != nil {
			return requests, jerr
		}
		req, rerr := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(body))
		if rerr != nil {
			return requests, rerr
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Api-Key", licenseKey)
		resp, derr := client.Do(req)
		if derr != nil {
			return requests, derr
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		requests++
		if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
			return requests, fmt.Errorf("new relic metric API: %s", resp.Status)
		}
	}
	return requests, nil
}

// Client returns an HTTP client with timeout for NR calls.
func Client(timeoutSec int) *http.Client {
	return &http.Client{Timeout: time.Duration(timeoutSec) * time.Second}
}
