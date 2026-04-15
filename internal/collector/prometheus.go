package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// PrometheusCollector queries metrics from a Prometheus endpoint.
type PrometheusCollector struct {
	endpoint string
	client   *http.Client
	username string
	password string
}

// MetricSeries represents a time-series of metric values.
type MetricSeries struct {
	Metric    map[string]string `json:"metric"`
	Values    []MetricPoint     `json:"values"`
	Namespace string            `json:"namespace,omitempty"`
	Pod       string            `json:"pod,omitempty"`
	Node      string            `json:"node,omitempty"`
}

// MetricPoint is a single timestamp-value pair.
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
}

// NewPrometheusCollector creates a new Prometheus collector.
func NewPrometheusCollector(endpoint, username, password string) *PrometheusCollector {
	return &PrometheusCollector{
		endpoint: endpoint,
		client:   &http.Client{Timeout: 30 * time.Second},
		username: username,
		password: password,
	}
}

// QueryRange executes a range query against Prometheus.
func (p *PrometheusCollector) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) ([]MetricSeries, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("start", strconv.FormatInt(start.Unix(), 10))
	params.Set("end", strconv.FormatInt(end.Unix(), 10))
	params.Set("step", strconv.FormatInt(int64(step.Seconds()), 10))

	reqURL := fmt.Sprintf("%s/api/v1/query_range?%s", p.endpoint, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	if p.username != "" {
		req.SetBasicAuth(p.username, p.password)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("prometheus query failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var promResp struct {
		Status string `json:"status"`
		Data   struct {
			ResultType string `json:"resultType"`
			Result     []struct {
				Metric map[string]string `json:"metric"`
				Values [][]interface{}   `json:"values"`
			} `json:"result"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &promResp); err != nil {
		return nil, fmt.Errorf("decode prometheus response: %w", err)
	}

	if promResp.Status != "success" {
		return nil, fmt.Errorf("prometheus query returned status: %s", promResp.Status)
	}

	var series []MetricSeries
	for _, result := range promResp.Data.Result {
		s := MetricSeries{
			Metric:    result.Metric,
			Namespace: result.Metric["namespace"],
			Pod:       result.Metric["pod"],
			Node:      result.Metric["node"],
		}

		for _, v := range result.Values {
			if len(v) != 2 {
				continue
			}
			ts, ok := v[0].(float64)
			if !ok {
				continue
			}
			valStr, ok := v[1].(string)
			if !ok {
				continue
			}
			val, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				continue
			}
			s.Values = append(s.Values, MetricPoint{
				Timestamp: time.Unix(int64(ts), 0),
				Value:     val,
			})
		}

		series = append(series, s)
	}

	return series, nil
}

// QueryInstant executes an instant query.
func (p *PrometheusCollector) QueryInstant(ctx context.Context, query string) ([]MetricSeries, error) {
	params := url.Values{}
	params.Set("query", query)

	reqURL := fmt.Sprintf("%s/api/v1/query?%s", p.endpoint, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	if p.username != "" {
		req.SetBasicAuth(p.username, p.password)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("prometheus query failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var promResp struct {
		Status string `json:"status"`
		Data   struct {
			Result []struct {
				Metric map[string]string `json:"metric"`
				Value  []interface{}     `json:"value"`
			} `json:"result"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &promResp); err != nil {
		return nil, err
	}

	var series []MetricSeries
	for _, result := range promResp.Data.Result {
		s := MetricSeries{
			Metric:    result.Metric,
			Namespace: result.Metric["namespace"],
			Pod:       result.Metric["pod"],
			Node:      result.Metric["node"],
		}

		if len(result.Value) == 2 {
			if ts, ok := result.Value[0].(float64); ok {
				if valStr, ok := result.Value[1].(string); ok {
					if val, err := strconv.ParseFloat(valStr, 64); err == nil {
						s.Values = []MetricPoint{{
							Timestamp: time.Unix(int64(ts), 0),
							Value:     val,
						}}
					}
				}
			}
		}

		series = append(series, s)
	}

	return series, nil
}

// Predefined PromQL queries for common K8s metrics.
var PromQueries = map[string]string{
	"cpu_usage_by_pod":     `sum(rate(container_cpu_usage_seconds_total{container!=""}[5m])) by (namespace, pod)`,
	"mem_usage_by_pod":     `sum(container_memory_working_set_bytes{container!=""}) by (namespace, pod)`,
	"cpu_usage_by_node":    `sum(rate(container_cpu_usage_seconds_total{container!=""}[5m])) by (node)`,
	"mem_usage_by_node":    `sum(container_memory_working_set_bytes{container!=""}) by (node)`,
	"disk_usage_by_node":   `1 - (node_filesystem_avail_bytes{mountpoint="/"} / node_filesystem_size_bytes{mountpoint="/"})`,
	"pod_restart_rate":     `sum(increase(kube_pod_container_status_restarts_total[1h])) by (namespace, pod)`,
	"request_latency_p99":  `histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le, namespace))`,
}
