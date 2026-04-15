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
	"net/url"
	"strconv"
	"time"

	"github.com/XR-stb/kubevigil/internal/config"
)

// DingTalkNotifier sends notifications to DingTalk (钉钉) group robot.
type DingTalkNotifier struct {
	cfg    *config.DingTalkNotifierConfig
	client *http.Client
}

func NewDingTalkNotifier(cfg *config.DingTalkNotifierConfig) *DingTalkNotifier {
	return &DingTalkNotifier{
		cfg:    cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (d *DingTalkNotifier) Name() string   { return "dingtalk" }
func (d *DingTalkNotifier) IsEnabled() bool { return d.cfg.Enabled && d.cfg.WebhookURL != "" }

func (d *DingTalkNotifier) Send(ctx context.Context, n *Notification) error {
	icon := levelIcon(n.Level)
	title := fmt.Sprintf("%s [KubeVigil] %s", icon, n.Title)
	text := fmt.Sprintf("### %s\n\n%s", title, n.Content)
	if n.Resource != "" {
		text += fmt.Sprintf("\n\n**资源**: %s", n.Resource)
	}
	if n.Suggestion != "" {
		text += fmt.Sprintf("\n\n**建议**: %s", n.Suggestion)
	}

	payload := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": title,
			"text":  text,
		},
	}

	body, _ := json.Marshal(payload)

	webhookURL := d.cfg.WebhookURL
	// Sign the request if secret is configured
	if d.cfg.Secret != "" {
		webhookURL = d.signURL(webhookURL)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("dingtalk request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("dingtalk returned status %d", resp.StatusCode)
	}
	return nil
}

func (d *DingTalkNotifier) signURL(webhookURL string) string {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	stringToSign := timestamp + "\n" + d.cfg.Secret

	h := hmac.New(sha256.New, []byte(d.cfg.Secret))
	h.Write([]byte(stringToSign))
	sign := url.QueryEscape(base64.StdEncoding.EncodeToString(h.Sum(nil)))

	return fmt.Sprintf("%s&timestamp=%s&sign=%s", webhookURL, timestamp, sign)
}
