// Package forecast provides time-series forecasting for predictive alerting.
// It uses simple linear regression and anomaly detection for Phase 1,
// with plans to integrate Prophet/ML models in later phases.
package forecast

import (
	"fmt"
	"math"
	"time"

	"github.com/XR-stb/kubevigil/internal/collector"
)

// Prediction represents a forecast result.
type Prediction struct {
	// What is being predicted
	MetricName string `json:"metric_name"`
	Resource   string `json:"resource"`
	Namespace  string `json:"namespace,omitempty"`

	// Current value and trend
	CurrentValue float64 `json:"current_value"`
	TrendPerHour float64 `json:"trend_per_hour"` // rate of change per hour

	// Prediction
	PredictedValue float64   `json:"predicted_value"` // value at prediction time
	PredictedAt    time.Time `json:"predicted_at"`    // when it reaches threshold
	Threshold      float64   `json:"threshold"`
	ThresholdName  string    `json:"threshold_name"` // e.g., "limit", "capacity"

	// How confident we are (R² of linear regression, 0-1)
	Confidence float64 `json:"confidence"`

	// Alert
	Severity    string `json:"severity"` // "critical", "warning", "info"
	Title       string `json:"title"`
	TitleZh     string `json:"title_zh"`
	Description string `json:"description"`
	DescZh      string `json:"description_zh"`
}

// Forecaster performs time-series prediction.
type Forecaster struct{}

// NewForecaster creates a new forecaster.
func NewForecaster() *Forecaster {
	return &Forecaster{}
}

// PredictLinear performs linear regression on a metric series and predicts
// when it will reach a threshold.
func (f *Forecaster) PredictLinear(series collector.MetricSeries, threshold float64, thresholdName string) *Prediction {
	if len(series.Values) < 3 {
		return nil // Not enough data
	}

	// Linear regression: y = a + b*x
	// where x is time (seconds from first point), y is the metric value
	n := float64(len(series.Values))
	baseTime := series.Values[0].Timestamp.Unix()

	var sumX, sumY, sumXY, sumX2 float64
	for _, p := range series.Values {
		x := float64(p.Timestamp.Unix() - baseTime)
		y := p.Value
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	// Slope (b) and intercept (a)
	denominator := n*sumX2 - sumX*sumX
	if denominator == 0 {
		return nil
	}

	b := (n*sumXY - sumX*sumY) / denominator
	a := (sumY - b*sumX) / n

	// R² (coefficient of determination) for confidence
	meanY := sumY / n
	var ssTot, ssRes float64
	for _, p := range series.Values {
		x := float64(p.Timestamp.Unix() - baseTime)
		predicted := a + b*x
		ssTot += (p.Value - meanY) * (p.Value - meanY)
		ssRes += (p.Value - predicted) * (p.Value - predicted)
	}
	rSquared := 0.0
	if ssTot > 0 {
		rSquared = 1 - ssRes/ssTot
	}

	// Current value (latest point)
	latest := series.Values[len(series.Values)-1]
	currentValue := latest.Value

	// Trend per hour
	trendPerHour := b * 3600

	// If trend is not upward toward threshold, no prediction needed
	if b <= 0 && currentValue < threshold {
		return nil
	}

	// Time to reach threshold
	if b == 0 {
		return nil
	}

	xThreshold := (threshold - a) / b
	thresholdTime := time.Unix(baseTime+int64(xThreshold), 0)

	// If threshold time is in the past, skip
	if thresholdTime.Before(time.Now()) {
		return nil
	}

	// Only report if it's within 24 hours
	hoursUntil := thresholdTime.Sub(time.Now()).Hours()
	if hoursUntil > 24 {
		return nil
	}

	pred := &Prediction{
		MetricName:     thresholdName,
		Resource:       series.Pod,
		Namespace:      series.Namespace,
		CurrentValue:   currentValue,
		TrendPerHour:   trendPerHour,
		PredictedValue: threshold,
		PredictedAt:    thresholdTime,
		Threshold:      threshold,
		ThresholdName:  thresholdName,
		Confidence:     math.Max(0, rSquared),
	}

	if series.Node != "" {
		pred.Resource = series.Node
	}

	// Determine severity based on time until threshold
	switch {
	case hoursUntil < 1:
		pred.Severity = "critical"
		pred.Title = fmt.Sprintf("%s will reach %s in <1 hour", pred.Resource, thresholdName)
		pred.TitleZh = fmt.Sprintf("%s 将在 1 小时内达到 %s", pred.Resource, thresholdName)
	case hoursUntil < 6:
		pred.Severity = "warning"
		pred.Title = fmt.Sprintf("%s will reach %s in ~%.0f hours", pred.Resource, thresholdName, hoursUntil)
		pred.TitleZh = fmt.Sprintf("%s 将在约 %.0f 小时后达到 %s", pred.Resource, hoursUntil, thresholdName)
	default:
		pred.Severity = "info"
		pred.Title = fmt.Sprintf("%s trending toward %s (~%.0fh)", pred.Resource, thresholdName, hoursUntil)
		pred.TitleZh = fmt.Sprintf("%s 趋向 %s（约 %.0f 小时后）", pred.Resource, thresholdName, hoursUntil)
	}

	pred.Description = fmt.Sprintf("Current: %.2f, Rate: %.4f/hour, Predicted to reach %.2f at %s (confidence: %.0f%%)",
		currentValue, trendPerHour, threshold, thresholdTime.Format("15:04"), rSquared*100)
	pred.DescZh = fmt.Sprintf("当前值: %.2f，变化率: %.4f/小时，预计在 %s 达到 %.2f（置信度: %.0f%%）",
		currentValue, trendPerHour, thresholdTime.Format("15:04"), threshold, rSquared*100)

	return pred
}

// DetectAnomaly uses 3-sigma rule to detect abnormal values in a series.
func (f *Forecaster) DetectAnomaly(series collector.MetricSeries) *Prediction {
	if len(series.Values) < 10 {
		return nil
	}

	// Calculate mean and standard deviation
	var sum, sumSq float64
	n := float64(len(series.Values))
	for _, p := range series.Values {
		sum += p.Value
		sumSq += p.Value * p.Value
	}
	mean := sum / n
	variance := sumSq/n - mean*mean
	stddev := math.Sqrt(math.Abs(variance))

	if stddev == 0 {
		return nil
	}

	// Check if the latest value is an anomaly (>3 sigma)
	latest := series.Values[len(series.Values)-1]
	zScore := math.Abs(latest.Value-mean) / stddev

	if zScore < 3 {
		return nil
	}

	return &Prediction{
		MetricName:   "anomaly",
		Resource:     series.Pod,
		Namespace:    series.Namespace,
		CurrentValue: latest.Value,
		Confidence:   math.Min(zScore/5, 1), // normalize z-score to 0-1
		Severity:     "warning",
		Title:        fmt.Sprintf("Anomaly detected in %s (%.1fσ)", series.Pod, zScore),
		TitleZh:      fmt.Sprintf("%s 检测到异常值（%.1fσ）", series.Pod, zScore),
		Description:  fmt.Sprintf("Current value %.2f deviates %.1f standard deviations from mean %.2f", latest.Value, zScore, mean),
		DescZh:       fmt.Sprintf("当前值 %.2f 偏离均值 %.2f 达 %.1f 个标准差", latest.Value, mean, zScore),
	}
}
