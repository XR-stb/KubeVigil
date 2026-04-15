package provider

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/XR-stb/kubevigil/internal/config"
)

// FeishuNotifier sends notifications to Feishu (飞书) group robot.
type FeishuNotifier struct {
	cfg    *config.FeishuNotifierConfig
	client *http.Client
}

func NewFeishuNotifier(cfg *config.FeishuNotifierConfig) *FeishuNotifier {
	return &FeishuNotifier{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (f *FeishuNotifier) Name() string   { return "feishu" }
func (f *FeishuNotifier) IsEnabled() bool { return f.cfg.Enabled && f.cfg.WebhookURL != "" }

func (f *FeishuNotifier) Send(ctx context.Context, n *Notification) error {
	icon := levelIcon(n.Level)
	title := fmt.Sprintf("%s [KubeVigil] %s", icon, n.Title)
	content := n.Content
	if n.Resource != "" {
		content += fmt.Sprintf("\n资源: %s", n.Resource)
	}
	if n.Suggestion != "" {
		content += fmt.Sprintf("\n建议: %s", n.Suggestion)
	}

	payload := map[string]interface{}{
		"msg_type": "interactive",
		"card": map[string]interface{}{
			"header": map[string]interface{}{
				"title": map[string]string{
					"tag":     "plain_text",
					"content": title,
				},
				"template": feishuColorTemplate(n.Level),
			},
			"elements": []map[string]interface{}{
				{
					"tag": "markdown",
					"content": content,
				},
			},
		},
	}

	// Add signature if secret is configured
	if f.cfg.Secret != "" {
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		sign, err := f.genSign(timestamp)
		if err != nil {
			return fmt.Errorf("generate feishu sign: %w", err)
		}
		payload["timestamp"] = timestamp
		payload["sign"] = sign
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", f.cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := f.client.Do(req)
	if err != nil {
		return fmt.Errorf("feishu request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("feishu returned status %d", resp.StatusCode)
	}
	return nil
}

func (f *FeishuNotifier) genSign(timestamp string) (string, error) {
	stringToSign := timestamp + "\n" + f.cfg.Secret
	h := hmac.New(sha256.New, []byte(stringToSign))
	_, err := h.Write([]byte{})
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

func feishuColorTemplate(l Level) string {
	switch l {
	case LevelCritical:
		return "red"
	case LevelWarning:
		return "orange"
	default:
		return "blue"
	}
}
