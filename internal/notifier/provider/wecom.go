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

// WeComNotifier sends notifications to WeCom (企业微信) group robot.
type WeComNotifier struct {
	cfg    *config.WeComNotifierConfig
	client *http.Client
}

func NewWeComNotifier(cfg *config.WeComNotifierConfig) *WeComNotifier {
	return &WeComNotifier{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (w *WeComNotifier) Name() string   { return "wecom" }
func (w *WeComNotifier) IsEnabled() bool { return w.cfg.Enabled && w.cfg.WebhookURL != "" }

func (w *WeComNotifier) Send(ctx context.Context, n *Notification) error {
	icon := levelIcon(n.Level)
	content := fmt.Sprintf("%s **[KubeVigil] %s**\n\n%s", icon, n.Title, n.Content)
	if n.Resource != "" {
		content += fmt.Sprintf("\n\n**资源**: %s", n.Resource)
	}
	if n.Suggestion != "" {
		content += fmt.Sprintf("\n\n**建议**: %s", n.Suggestion)
	}

	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": content,
		},
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", w.cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("wecom request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("wecom returned status %d", resp.StatusCode)
	}
	return nil
}

func levelIcon(l Level) string {
	switch l {
	case LevelCritical:
		return "🔴"
	case LevelWarning:
		return "🟡"
	default:
		return "🔵"
	}
}
