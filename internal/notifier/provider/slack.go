package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/XR-stb/kubevigil/internal/config"
)

// SlackNotifier sends notifications to Slack via incoming webhook.
type SlackNotifier struct {
	cfg    *config.SlackNotifierConfig
	client *http.Client
}

func NewSlackNotifier(cfg *config.SlackNotifierConfig) *SlackNotifier {
	return &SlackNotifier{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SlackNotifier) Name() string   { return "slack" }
func (s *SlackNotifier) IsEnabled() bool { return s.cfg.Enabled && s.cfg.WebhookURL != "" }

func (s *SlackNotifier) Send(ctx context.Context, n *Notification) error {
	icon := levelIcon(n.Level)
	color := slackColor(n.Level)

	payload := map[string]interface{}{
		"channel": s.cfg.Channel,
		"attachments": []map[string]interface{}{
			{
				"color":  color,
				"title":  fmt.Sprintf("%s [KubeVigil] %s", icon, n.Title),
				"text":   n.Content,
				"fields": slackFields(n),
				"footer": "KubeVigil",
				"ts":     time.Now().Unix(),
			},
		},
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", s.cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("slack request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}
	return nil
}

func slackColor(l Level) string {
	switch l {
	case LevelCritical:
		return "#FF0000"
	case LevelWarning:
		return "#FFA500"
	default:
		return "#36A2EB"
	}
}

func slackFields(n *Notification) []map[string]interface{} {
	var fields []map[string]interface{}
	if n.Resource != "" {
		fields = append(fields, map[string]interface{}{
			"title": "Resource",
			"value": n.Resource,
			"short": true,
		})
	}
	if n.Source != "" {
		fields = append(fields, map[string]interface{}{
			"title": "Source",
			"value": n.Source,
			"short": true,
		})
	}
	if n.Suggestion != "" {
		fields = append(fields, map[string]interface{}{
			"title": "Suggestion",
			"value": n.Suggestion,
			"short": false,
		})
	}
	return fields
}
